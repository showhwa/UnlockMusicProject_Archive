package qmc

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"git.um-react.app/um/um-conv/app/probe"
	"git.um-react.app/um/um-conv/app/protocol"
	"git.um-react.app/um/um-conv/app/utils/decryptout"
	"golang.org/x/text/unicode/norm"
)

var errMissingSettings = errors.New("QQ 音乐解密缺少配置")

func normalizeUTF8(s string) string {
	return norm.NFC.String(strings.TrimSpace(s))
}

type linePair struct {
	key   string
	value string
}

// parseQmpcMmkvKeys parses line-pair output from qmpc-mmkv-cli, normalizes keys
// to UTF-8 NFC, and indexes full paths by their trailing "/" basename without
// overwriting explicit bare-filename entries.
func parseQmpcMmkvKeys(stdout string) map[string]string {
	var pairs []linePair
	var key string
	isKey := true
	for line := range strings.SplitSeq(stdout, "\n") {
		if isKey {
			key = normalizeUTF8(line)
			isKey = false
			continue
		}
		isKey = true
		if key == "" {
			continue
		}
		pairs = append(pairs, linePair{key: key, value: strings.TrimSpace(line)})
	}

	keys := make(map[string]string, len(pairs))
	for _, p := range pairs {
		if prev, exists := keys[p.key]; exists {
			slog.Warn("qmpc-mmkv duplicate key, overwriting previous value", "key", p.key, "previous", prev)
		}
		keys[p.key] = p.value
	}
	for _, p := range pairs {
		idx := strings.LastIndex(p.key, "/")
		if idx < 0 {
			continue
		}
		base := normalizeUTF8(p.key[idx+1:])
		if base == "" || base == "." || base == ".." {
			continue
		}
		val := keys[p.key]
		if val == "" {
			continue
		}
		if keys[base] == "" {
			keys[base] = val
		}
	}
	return keys
}

// GetMusicExEkeyByMediaFilename looks up a MusicEx ekey with the constructor settings.
func (a *QMPCAlgo) GetMusicExEkeyByMediaFilename(mediaFilename string, retries int) (string, error) {
	return a.musicExEkey(a.settings, mediaFilename, retries)
}

func (a *QMPCAlgo) musicExEkey(settings *protocol.Settings, mediaFilename string, retries int) (string, error) {
	if settings == nil {
		return "", errMissingSettings
	}
	keys, err := a.loadMusicExEkeys(settings, retries)
	if err != nil {
		return "", err
	}
	if ekey := keys[normalizeUTF8(mediaFilename)]; ekey != "" {
		return ekey, nil
	}
	return "", fmt.Errorf("umc_rs: ekey not found for media filename: %s", mediaFilename)
}

func musicExLookupCandidates(mediaFilename, src string) []string {
	candidates := make([]string, 0, 5)
	seen := make(map[string]struct{}, 5)
	add := func(s string) {
		if s == "" {
			return
		}
		normalized := normalizeUTF8(s)
		if normalized == "" {
			return
		}
		if _, ok := seen[normalized]; ok {
			return
		}
		seen[normalized] = struct{}{}
		candidates = append(candidates, normalized)
	}

	add(mediaFilename)
	if src != "" {
		if !filepath.IsAbs(src) && !strings.HasPrefix(src, "/") {
			if abs, err := filepath.Abs(src); err == nil {
				add(abs)
			}
		}
		add(src)
		if clean := filepath.Clean(src); clean != src {
			add(clean)
		}
		base := normalizeUTF8(filepath.Base(src))
		if base != "" && base != "." && base != "/" && base != string(filepath.Separator) {
			add(base)
		}
	}
	return candidates
}

func (a *QMPCAlgo) resolveMusicExEkey(settings *protocol.Settings, mediaFilename, src string, retries int) (ekey string, fallbackErr error, err error) {
	if settings == nil {
		return "", nil, errMissingSettings
	}
	keys, loadErr := a.loadMusicExEkeys(settings, retries)
	if loadErr != nil {
		if ctxErr := a.ctx.Err(); ctxErr != nil {
			return "", nil, ctxErr
		}
		slog.Warn("qmpc-mmkv-cli lookup failed, falling back to keyless MusicEx decrypt", "src", src, "err", loadErr)
		return "", loadErr, nil
	}
	for _, candidate := range musicExLookupCandidates(mediaFilename, src) {
		if ekey := keys[candidate]; ekey != "" {
			return ekey, nil, nil
		}
	}
	slog.Warn("MusicEx ekey not found in qmpc-mmkv-cli, falling back to keyless decrypt", "src", src, "mediaFilename", mediaFilename)
	return "", nil, nil
}

func (a *QMPCAlgo) loadMusicExEkeys(settings *protocol.Settings, retries int) (map[string]string, error) {
	a.ekeyMu.Lock()
	defer a.ekeyMu.Unlock()
	if err := a.ctx.Err(); err != nil {
		return nil, err
	}
	if a.mmkvLoaded {
		return a.mmkvKeys, a.mmkvErr
	}
	mmkvPath, err := probe.ResolveExecutable(settings.Binaries.QmpcMmkvCli, "qmpc-mmkv-cli")
	if err != nil {
		a.mmkvErr = fmt.Errorf("MusicEx 文件未内嵌 ekey，且无法使用 qmpc-mmkv-cli 查询密钥: %w", err)
		a.mmkvLoaded = true
		return nil, a.mmkvErr
	}
	for {
		result, err := a.run(a.ctx, mmkvPath, []string{"-o", "-", "-f", "plaintext"})
		if ctxErr := a.ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if !result.Failed(err) {
			a.mmkvKeys = parseQmpcMmkvKeys(result.Stdout)
			a.mmkvErr = nil
			a.mmkvLoaded = true
			return a.mmkvKeys, nil
		}
		if result.ExitCode == 5 && retries > 0 {
			// CRC read error, read-on-write? retry.
			retries--
			continue
		}
		slog.Error("qmpc-mmkv-cli failed", "exit", result.ExitCode, "stdout", result.Stdout, "stderr", result.Stderr, "err", err)
		a.mmkvErr = result.Error("umc_rs: failed to call qmpc-mmkv-cli", err)
		a.mmkvLoaded = true
		return nil, a.mmkvErr
	}
}

func (a *QMPCAlgo) getEKey(settings *protocol.Settings, src string) (string, error) {
	ekey, _, err := a.resolveEKey(settings, src)
	return ekey, err
}

func (a *QMPCAlgo) resolveEKey(settings *protocol.Settings, src string) (ekey string, fallbackErr error, err error) {
	if settings == nil {
		return "", nil, errMissingSettings
	}
	result, err := a.run(a.ctx, settings.Binaries.UmCliRs, []string{"qmc2", "-I", "--", src})
	if ctxErr := a.ctx.Err(); ctxErr != nil {
		return "", nil, ctxErr
	}
	if result.Failed(err) {
		slog.Error("um_cli_rs qmc2 -I failed", "src", src, "exit", result.ExitCode, "stdout", result.Stdout, "stderr", result.Stderr, "err", err)
		return "", nil, result.Error("um_cli_rs: qmc2 -I failed", err)
	}

	var info QMPCInfoOutput
	if err = json.Unmarshal([]byte(result.Stdout), &info); err != nil {
		slog.Error("um_cli_rs qmc2 -I invalid JSON", "src", src, "stdout", result.Stdout, "stderr", result.Stderr, "err", err)
		return "", nil, fmt.Errorf("umc_rs: failed to parse info JSON: %w\nstdout: %s\nstderr: %s", err, strings.TrimSpace(result.Stdout), strings.TrimSpace(result.Stderr))
	}

	switch info.MetadataType {
	case QMPCMetadataTypePCv1:
		if len(info.EKey) < 100 {
			slog.Error("PCv1 ekey missing or too short", "len", len(info.EKey), "src", src)
			return "", nil, fmt.Errorf("umc_rs: PCv1 ekey missing or too short (len=%d, need >= 100)", len(info.EKey))
		}
		return info.EKey, nil, nil
	case QMPCMetadataTypeMusicEx:
		if info.EKey != "" {
			return info.EKey, nil, nil
		}
		return a.resolveMusicExEkey(settings, info.MusicexMediaFilename, src, 5)
	case QMPCMetadataTypeQTag:
		if info.EKey != "" {
			return info.EKey, nil, nil
		}
		slog.Error("QMC2 file should contain ekey", "metadataType", info.MetadataType, "src", src)
		return "", nil, fmt.Errorf("umc_rs: QMC2 file (type=%s) should contain ekey", info.MetadataType)
	case QMPCMetadataTypeSTag:
		// Batch ADB keys share a single sync.OnceValues cache built from
		// a.settings, so the toggle, adb path, and temp dir all read a.settings
		// (matching kgm.Algo).
		if a.settings == nil || !a.settings.Binaries.AllowAdbKeys {
			return "", nil, fmt.Errorf("QMC2 STag 需要允许使用 adb 从设备获取密钥")
		}
		keys, keyErr := a.adbKeys()
		if keyErr != nil {
			return "", nil, keyErr
		}
		name := filepath.Base(src)
		key, ok := keys[name]
		if !ok || key == "" {
			return "", nil, fmt.Errorf("找不到文件 %s 的 ekey", name)
		}
		return key, nil, nil
	}

	// Unknown type: still accept embedded ekey when present.
	if info.EKey != "" {
		return info.EKey, nil, nil
	}

	slog.Error("unsupported metadata type", "metadataType", info.MetadataType, "src", src)
	return "", nil, fmt.Errorf("umc_rs: unsupported metadata type: %s", info.MetadataType)
}

func (a *QMPCAlgo) decryptFileWithEKey(settings *protocol.Settings, src, dest, ekey string) error {
	if settings == nil {
		return errMissingSettings
	}
	args := []string{"qmc2"}
	if ekey != "" {
		args = append(args, "--ekey", ekey)
	}
	args = append(args, "--output", dest, "--", src)
	result, err := a.run(a.ctx, settings.Binaries.UmCliRs, args)
	if ctxErr := a.ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if result.Failed(err) {
		slog.Error("um_cli_rs decrypt failed", "src", src, "dest", dest, "exit", result.ExitCode, "stdout", result.Stdout, "stderr", result.Stderr, "err", err)
		return result.Error("umc_rs: failed to decrypt", err)
	}
	if err := decryptout.Validate(dest); err != nil {
		slog.Error("um_cli_rs produced invalid output", "src", src, "dest", dest, "err", err)
		return fmt.Errorf("umc_rs: invalid decrypted output: %w", err)
	}
	return nil
}
