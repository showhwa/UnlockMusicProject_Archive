package qmc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.um-react.app/um/um-conv/app/cmd"
	"git.um-react.app/um/um-conv/app/protocol"
)

func TestGetMusicExEkeyReportsMissingTool(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing-qmpc-mmkv-cli.exe")
	algo := NewQMPCAlgo(t.Context(), &protocol.Settings{
		Binaries: protocol.BinariesSettings{QmpcMmkvCli: missing},
	})

	_, err := algo.GetMusicExEkeyByMediaFilename("media.mflac", 0)
	if err == nil {
		t.Fatal("expected missing qmpc-mmkv-cli error")
	}
	for _, part := range []string{"MusicEx", "qmpc-mmkv-cli"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("error %q does not contain %q", err, part)
		}
	}
}

func TestGetMusicExEkeySerializesConcurrentCalls(t *testing.T) {
	mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
	algo := NewQMPCAlgo(t.Context(), &protocol.Settings{
		Binaries: protocol.BinariesSettings{QmpcMmkvCli: mmkv},
	})

	var inFlight, maxInFlight, runCalls atomic.Int32
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	var firstOnce sync.Once

	algo.run = func(_ context.Context, program string, args []string) (cmd.CallResult, error) {
		if program != mmkv {
			return cmd.CallResult{}, fmt.Errorf("unexpected program %q, want %q", program, mmkv)
		}
		wantArgs := []string{"-o", "-", "-f", "plaintext"}
		if !reflect.DeepEqual(args, wantArgs) {
			return cmd.CallResult{}, fmt.Errorf("args = %q, want %q", args, wantArgs)
		}
		cur := inFlight.Add(1)
		for {
			prev := maxInFlight.Load()
			if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		defer inFlight.Add(-1)

		attempt := runCalls.Add(1)
		if attempt == 1 {
			firstOnce.Do(func() { close(firstEntered) })
			<-releaseFirst
			return cmd.CallResult{ExitCode: 5}, nil
		}
		time.Sleep(10 * time.Millisecond)
		return cmd.CallResult{
			Stdout: "a.mflac\nekey-a.mflac\nb.mflac\nekey-b.mflac\nc.mflac\nekey-c.mflac\n",
		}, nil
	}

	type result struct {
		ekey string
		err  error
	}
	files := []struct {
		name    string
		retries int
	}{
		{name: "a.mflac", retries: 1},
		{name: "b.mflac", retries: 1},
		{name: "c.mflac", retries: 0},
	}
	results := make([]result, len(files))
	var wg sync.WaitGroup

	// Start the first lookup and wait until it holds ekeyMu inside algo.run.
	wg.Add(1)
	go func() {
		defer wg.Done()
		ekey, err := algo.GetMusicExEkeyByMediaFilename(files[0].name, files[0].retries)
		results[0] = result{ekey: ekey, err: err}
	}()

	<-firstEntered

	// Launch additional concurrent lookups while the first lookup is still running.
	for i := 1; i < len(files); i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ekey, err := algo.GetMusicExEkeyByMediaFilename(files[idx].name, files[idx].retries)
			results[idx] = result{ekey: ekey, err: err}
		}(i)
	}

	time.Sleep(20 * time.Millisecond)
	close(releaseFirst)
	wg.Wait()

	if got := maxInFlight.Load(); got != 1 {
		t.Fatalf("max in-flight calls = %d, want 1", got)
	}
	if got := runCalls.Load(); got != 2 {
		t.Fatalf("runCalls = %d, want 2 (initial exit-5 + 1 retry)", got)
	}
	for i, f := range files {
		if results[i].err != nil {
			t.Fatalf("%s error = %v", f.name, results[i].err)
		}
		wantEkey := "ekey-" + f.name
		if results[i].ekey != wantEkey {
			t.Fatalf("%s ekey = %q, want %q", f.name, results[i].ekey, wantEkey)
		}
	}

	if _, err := algo.GetMusicExEkeyByMediaFilename("missing.mflac", 1); err == nil || !strings.Contains(err.Error(), "ekey not found") {
		t.Fatalf("missing.mflac error = %v, want ekey not found", err)
	}
	if got := runCalls.Load(); got != 2 {
		t.Fatalf("runCalls after missing lookup = %d, want 2", got)
	}
}

func TestGetMusicExEkeyCachesFailurePerSession(t *testing.T) {
	mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
	settings := &protocol.Settings{
		Binaries: protocol.BinariesSettings{QmpcMmkvCli: mmkv},
	}

	algo := NewQMPCAlgo(t.Context(), settings)
	var runCalls atomic.Int32
	algo.run = func(_ context.Context, _ string, _ []string) (cmd.CallResult, error) {
		runCalls.Add(1)
		return cmd.CallResult{ExitCode: 5}, nil
	}

	_, err1 := algo.GetMusicExEkeyByMediaFilename("a.mflac", 1)
	if err1 == nil {
		t.Fatal("expected error on first lookup")
	}
	if got := runCalls.Load(); got != 2 {
		t.Fatalf("runCalls after first failure = %d, want 2", got)
	}

	_, err2 := algo.GetMusicExEkeyByMediaFilename("b.mflac", 1)
	if err2 == nil || err2.Error() != err1.Error() {
		t.Fatalf("second lookup error = %v, want cached %v", err2, err1)
	}
	if got := runCalls.Load(); got != 2 {
		t.Fatalf("runCalls after second lookup = %d, want 2 (cached failure)", got)
	}

	// A new QMPCAlgo session should invoke qmpc-mmkv-cli again.
	algo2 := NewQMPCAlgo(t.Context(), settings)
	var runCalls2 atomic.Int32
	algo2.run = func(_ context.Context, _ string, _ []string) (cmd.CallResult, error) {
		runCalls2.Add(1)
		return cmd.CallResult{Stdout: "b.mflac\nekey-b\n"}, nil
	}
	ekey, err := algo2.GetMusicExEkeyByMediaFilename("b.mflac", 1)
	if err != nil || ekey != "ekey-b" {
		t.Fatalf("new session lookup = %q, %v", ekey, err)
	}
	if got := runCalls2.Load(); got != 1 {
		t.Fatalf("runCalls2 = %d, want 1", got)
	}
}

func TestGetMusicExEkeySkipsRunWhenCancelledWhileWaiting(t *testing.T) {
	mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	algo := NewQMPCAlgo(ctx, &protocol.Settings{
		Binaries: protocol.BinariesSettings{QmpcMmkvCli: mmkv},
	})

	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	var runCalls atomic.Int32

	algo.run = func(_ context.Context, _ string, args []string) (cmd.CallResult, error) {
		runCalls.Add(1)
		close(firstEntered)
		<-releaseFirst
		return cmd.CallResult{ExitCode: 1}, context.Canceled
	}

	var wg sync.WaitGroup
	var err1, err2 error

	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err1 = algo.GetMusicExEkeyByMediaFilename("a.mflac", 0)
	}()

	<-firstEntered

	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err2 = algo.GetMusicExEkeyByMediaFilename("b.mflac", 0)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()
	close(releaseFirst)
	wg.Wait()

	if !errors.Is(err1, context.Canceled) {
		t.Fatalf("err1 = %v, want context.Canceled", err1)
	}
	if !errors.Is(err2, context.Canceled) {
		t.Fatalf("err2 = %v, want context.Canceled", err2)
	}
	if got := runCalls.Load(); got != 1 {
		t.Fatalf("runCalls = %d, want 1 (waiting caller must skip run after cancel)", got)
	}
}

func TestParseQmpcMmkvKeys(t *testing.T) {
	stdout := strings.Join([]string{
		"cafe\u0301.mflac\r",
		"ekey-bare-cafe\r",
		"/Music/Album/か\u3099.mflac\r",
		"ekey-ga\r",
		"/a/b/c.mflac",
		"ekey-abc",
		"/x/y/c.mflac",
		"ekey-xyc",
		"/other/cafe\u0301.mflac",
		"ekey-other-cafe",
		"/only/after.mflac",
		"ekey-after-path",
		"after.mflac",
		"ekey-bare-after",
		"/trailing/slash/",
		"ekey-trailing",
		"/",
		"ekey-root",
		"/a/b/.",
		"ekey-dot",
		"/a/b/..",
		"ekey-dotdot",
		"/a/b/  spaced.mflac",
		"ekey-spaced",
		"/a/b/   ",
		"ekey-blank-base",
		"",
		"ekey-empty-key",
		"/empty/val.mflac",
		"",
	}, "\n") + "\n"

	got := parseQmpcMmkvKeys(stdout)
	want := map[string]string{
		"caf\u00e9.mflac":        "ekey-bare-cafe",
		"/Music/Album/が.mflac":   "ekey-ga",
		"が.mflac":                "ekey-ga",
		"/a/b/c.mflac":           "ekey-abc",
		"/x/y/c.mflac":           "ekey-xyc",
		"c.mflac":                "ekey-abc",
		"/other/caf\u00e9.mflac": "ekey-other-cafe",
		"/only/after.mflac":      "ekey-after-path",
		"after.mflac":            "ekey-bare-after",
		"/trailing/slash/":       "ekey-trailing",
		"/":                      "ekey-root",
		"/a/b/.":                 "ekey-dot",
		"/a/b/..":                "ekey-dotdot",
		"/a/b/  spaced.mflac":    "ekey-spaced",
		"spaced.mflac":           "ekey-spaced",
		"/a/b/":                  "ekey-blank-base",
		"/empty/val.mflac":       "",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseQmpcMmkvKeys =\n%#v\nwant\n%#v", got, want)
	}
}

func TestParseQmpcMmkvKeysLogsWarningOnDuplicateKey(t *testing.T) {
	var buf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() {
		slog.SetDefault(prevLogger)
	})

	stdout := strings.Join([]string{
		"dup.mflac",
		"ekey-old",
		"dup.mflac",
		"ekey-new",
		"cafe\u0301.mflac",
		"ekey-nfd",
		"caf\u00e9.mflac",
		"ekey-nfc",
		"/a/b/same.mflac",
		"ekey-path-old",
		"/a/b/same.mflac",
		"ekey-path-new",
	}, "\n") + "\n"

	got := parseQmpcMmkvKeys(stdout)
	want := map[string]string{
		"dup.mflac":       "ekey-new",
		"caf\u00e9.mflac": "ekey-nfc",
		"/a/b/same.mflac": "ekey-path-new",
		"same.mflac":      "ekey-path-new",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseQmpcMmkvKeys =\n%#v\nwant\n%#v", got, want)
	}

	logs := buf.String()
	for _, needle := range []string{
		"level=WARN",
		"dup.mflac",
		"ekey-old",
		"caf\u00e9.mflac",
		"ekey-nfd",
		"/a/b/same.mflac",
		"ekey-path-old",
	} {
		if !strings.Contains(logs, needle) {
			t.Fatalf("expected warning logs to contain %q, got:\n%s", needle, logs)
		}
	}
}

func TestGetMusicExEkeyNormalizesAndMatchesBasename(t *testing.T) {
	mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
	algo := NewQMPCAlgo(t.Context(), &protocol.Settings{
		Binaries: protocol.BinariesSettings{QmpcMmkvCli: mmkv},
	})
	algo.run = func(_ context.Context, _ string, _ []string) (cmd.CallResult, error) {
		return cmd.CallResult{
			Stdout: strings.Join([]string{
				"caf\u00e9.mflac",
				"ekey-nfc",
				"/dir/か\u3099.mflac",
				"ekey-nfd-path",
			}, "\n") + "\n",
		}, nil
	}

	if got, err := algo.GetMusicExEkeyByMediaFilename("cafe\u0301.mflac", 0); err != nil || got != "ekey-nfc" {
		t.Fatalf("NFD query against NFC entry = %q, %v", got, err)
	}
	if got, err := algo.GetMusicExEkeyByMediaFilename("  cafe\u0301.mflac\t", 0); err != nil || got != "ekey-nfc" {
		t.Fatalf("whitespace-padded NFD query against NFC entry = %q, %v", got, err)
	}
	if got, err := algo.GetMusicExEkeyByMediaFilename("が.mflac", 0); err != nil || got != "ekey-nfd-path" {
		t.Fatalf("NFC basename query against NFD path entry = %q, %v", got, err)
	}
	if got, err := algo.GetMusicExEkeyByMediaFilename("/dir/が.mflac", 0); err != nil || got != "ekey-nfd-path" {
		t.Fatalf("NFC full path query against NFD path entry = %q, %v", got, err)
	}
}

func TestDecryptMusicExLookupOrderAndFallbacks(t *testing.T) {
	runMusicExDecrypt := func(
		t *testing.T,
		src string,
		info QMPCInfoOutput,
		mmkvPath string,
		mmkvResult cmd.CallResult,
		mmkvErr error,
		decryptFail bool,
	) (protocol.DecryptResult, [][]string, int, error) {
		t.Helper()
		dir := t.TempDir()
		dest := filepath.Join(dir, "out.flac")
		umCli := filepath.Join(dir, "um_cli_rs.exe")
		algo := NewQMPCAlgo(t.Context(), &protocol.Settings{
			Binaries: protocol.BinariesSettings{
				UmCliRs:     umCli,
				QmpcMmkvCli: mmkvPath,
			},
		})
		infoBytes, err := json.Marshal(info)
		if err != nil {
			t.Fatal(err)
		}
		var umCalls [][]string
		mmkvCalls := 0
		algo.run = func(_ context.Context, program string, args []string) (cmd.CallResult, error) {
			switch program {
			case umCli:
				umCalls = append(umCalls, append([]string(nil), args...))
				if len(args) >= 2 && args[1] == "-I" {
					return cmd.CallResult{Stdout: string(infoBytes)}, nil
				}
				if decryptFail {
					return cmd.CallResult{ExitCode: 2, Stderr: "decrypt failed"}, nil
				}
				return cmd.CallResult{}, os.WriteFile(dest, []byte("audio"), 0o600)
			case mmkvPath:
				mmkvCalls++
				return mmkvResult, mmkvErr
			default:
				return cmd.CallResult{}, fmt.Errorf("unexpected program %q", program)
			}
		}
		res, err := algo.Decrypt(src, dest, nil)
		return res, umCalls, mmkvCalls, err
	}

	t.Run("embedded ekey skips mmkv", func(t *testing.T) {
		mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
		src := "/music/song.mflac"
		res, umCalls, mmkvCalls, err := runMusicExDecrypt(
			t,
			src,
			QMPCInfoOutput{
				MetadataType:         QMPCMetadataTypeMusicEx,
				EKey:                 "embedded-ekey",
				MusicexMediaFilename: "media.mflac",
			},
			mmkv,
			cmd.CallResult{},
			nil,
			false,
		)
		if err != nil {
			t.Fatal(err)
		}
		if res.AudioPath == "" || mmkvCalls != 0 {
			t.Fatalf("res=%+v, mmkvCalls=%d, want 0", res, mmkvCalls)
		}
		if len(umCalls) != 2 || !reflect.DeepEqual(umCalls[1][:3], []string{"qmc2", "--ekey", "embedded-ekey"}) {
			t.Fatalf("umCalls = %q", umCalls)
		}
	})

	t.Run("prefers MusicexMediaFilename over full path and basename", func(t *testing.T) {
		mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
		src := "/music/cafe\u0301.mflac"
		_, umCalls, mmkvCalls, err := runMusicExDecrypt(
			t,
			src,
			QMPCInfoOutput{
				MetadataType:         QMPCMetadataTypeMusicEx,
				MusicexMediaFilename: "  が.mflac \n",
			},
			mmkv,
			cmd.CallResult{
				Stdout: strings.Join([]string{
					"か\u3099.mflac",
					"ekey-media-filename",
					"/music/caf\u00e9.mflac",
					"ekey-full-path",
					"caf\u00e9.mflac",
					"ekey-base-name",
				}, "\n") + "\n",
			},
			nil,
			false,
		)
		if err != nil || mmkvCalls != 1 {
			t.Fatalf("err=%v, mmkvCalls=%d", err, mmkvCalls)
		}
		if len(umCalls) != 2 || !reflect.DeepEqual(umCalls[1][:3], []string{"qmc2", "--ekey", "ekey-media-filename"}) {
			t.Fatalf("umCalls = %q", umCalls)
		}
	})

	t.Run("prefers normalized full path over basename when MusicexMediaFilename misses", func(t *testing.T) {
		mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
		dir := t.TempDir()
		src := filepath.Join(dir, "cafe\u0301.mflac")
		nfcSrc := filepath.Join(dir, "caf\u00e9.mflac")
		_, umCalls, _, err := runMusicExDecrypt(
			t,
			src,
			QMPCInfoOutput{
				MetadataType:         QMPCMetadataTypeMusicEx,
				MusicexMediaFilename: "missing-media.mflac",
			},
			mmkv,
			cmd.CallResult{
				Stdout: strings.Join([]string{
					nfcSrc,
					"ekey-full-path",
					"caf\u00e9.mflac",
					"ekey-base-name",
				}, "\n") + "\n",
			},
			nil,
			false,
		)
		if err != nil {
			t.Fatal(err)
		}
		if len(umCalls) != 2 || !reflect.DeepEqual(umCalls[1][:3], []string{"qmc2", "--ekey", "ekey-full-path"}) {
			t.Fatalf("umCalls = %q", umCalls)
		}
	})

	t.Run("falls back to normalized basename derived from another directory path", func(t *testing.T) {
		mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
		src := filepath.Join(t.TempDir(), "caf\u00e9.mflac")
		_, umCalls, _, err := runMusicExDecrypt(
			t,
			src,
			QMPCInfoOutput{
				MetadataType: QMPCMetadataTypeMusicEx,
			},
			mmkv,
			cmd.CallResult{
				Stdout: "/other/dir/cafe\u0301.mflac\nekey-from-other-dir\n",
			},
			nil,
			false,
		)
		if err != nil {
			t.Fatal(err)
		}
		if len(umCalls) != 2 || !reflect.DeepEqual(umCalls[1][:3], []string{"qmc2", "--ekey", "ekey-from-other-dir"}) {
			t.Fatalf("umCalls = %q", umCalls)
		}
	})

	t.Run("falls back to keyless decrypt when no key matches", func(t *testing.T) {
		mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
		src := filepath.Join(t.TempDir(), "song.mflac")
		_, umCalls, mmkvCalls, err := runMusicExDecrypt(
			t,
			src,
			QMPCInfoOutput{
				MetadataType:         QMPCMetadataTypeMusicEx,
				MusicexMediaFilename: "other.mflac",
			},
			mmkv,
			cmd.CallResult{Stdout: "unrelated.mflac\nekey-unrelated\n"},
			nil,
			false,
		)
		if err != nil || mmkvCalls != 1 {
			t.Fatalf("err=%v, mmkvCalls=%d", err, mmkvCalls)
		}
		if len(umCalls) != 2 || len(umCalls[1]) != 5 || umCalls[1][0] != "qmc2" || umCalls[1][1] != "--output" || umCalls[1][3] != "--" || umCalls[1][4] != src {
			t.Fatalf("expected keyless decrypt args, got %q", umCalls)
		}
	})

	t.Run("falls back to keyless decrypt when qmpc-mmkv-cli is missing and succeeds", func(t *testing.T) {
		missingMmkv := filepath.Join(t.TempDir(), "missing-qmpc-mmkv-cli.exe")
		src := filepath.Join(t.TempDir(), "song.mflac")
		_, umCalls, _, err := runMusicExDecrypt(
			t,
			src,
			QMPCInfoOutput{
				MetadataType:         QMPCMetadataTypeMusicEx,
				MusicexMediaFilename: "song.mflac",
			},
			missingMmkv,
			cmd.CallResult{},
			nil,
			false,
		)
		if err != nil {
			t.Fatalf("expected keyless fallback to succeed, got %v", err)
		}
		if len(umCalls) != 2 || len(umCalls[1]) != 5 || umCalls[1][1] != "--output" {
			t.Fatalf("expected keyless decrypt args, got %q", umCalls)
		}
	})

	t.Run("falls back to keyless decrypt when qmpc-mmkv-cli fails and joins errors if decrypt fails", func(t *testing.T) {
		mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
		src := filepath.Join(t.TempDir(), "song.mflac")
		_, umCalls, mmkvCalls, err := runMusicExDecrypt(
			t,
			src,
			QMPCInfoOutput{
				MetadataType:         QMPCMetadataTypeMusicEx,
				MusicexMediaFilename: "song.mflac",
			},
			mmkv,
			cmd.CallResult{ExitCode: 2, Stderr: "mmkv broken"},
			nil,
			true,
		)
		if err == nil {
			t.Fatal("expected error when both mmkv and keyless decrypt fail")
		}
		if mmkvCalls != 1 || len(umCalls) != 2 {
			t.Fatalf("mmkvCalls=%d, umCalls=%q", mmkvCalls, umCalls)
		}
		msg := err.Error()
		for _, part := range []string{"mmkv broken", "decrypt failed"} {
			if !strings.Contains(msg, part) {
				t.Fatalf("error %q missing %q", msg, part)
			}
		}
	})
}

func TestDecryptMusicExCancelDuringMmkvSkipsDecrypt(t *testing.T) {
	mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	umCli := filepath.Join(t.TempDir(), "um_cli_rs.exe")
	algo := NewQMPCAlgo(ctx, &protocol.Settings{
		Binaries: protocol.BinariesSettings{
			UmCliRs:     umCli,
			QmpcMmkvCli: mmkv,
		},
	})

	var calls [][]string
	algo.run = func(_ context.Context, program string, args []string) (cmd.CallResult, error) {
		calls = append(calls, append([]string{program}, args...))
		if program == umCli {
			if len(args) >= 2 && args[1] == "-I" {
				return cmd.CallResult{Stdout: `{"metadataType":"MusicEx","musicexMediaFilename":"song.mflac"}`}, nil
			}
			t.Fatal("cancelled lookup must not invoke um_cli_rs decrypt")
		}
		cancel()
		return cmd.CallResult{ExitCode: 1}, context.Canceled
	}

	_, err := algo.Decrypt("song.mflac", filepath.Join(t.TempDir(), "out.flac"), nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if len(calls) != 2 {
		t.Fatalf("calls = %q, want 2 (inspect + mmkv)", calls)
	}
}
