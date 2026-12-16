package probe

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func stripSuffixIgnoreCase(s, suffix string) string {
	n := len(s)
	m := len(suffix)
	if m > 0 && m < n && strings.EqualFold(s[n-m:], suffix) {
		return s[:n-m]
	}
	return s
}

func binExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// resolveBinPath finds the given name in the platform search directories, then in $PATH.
func resolveBinPath(name string) (string, error) {
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	name = stripSuffixIgnoreCase(strings.TrimSpace(name), suffix) + suffix
	return findInSearchDirs(CurrentSearchDirs(), name, runtime.GOOS, os.Stat)
}

// findInSearchDirs looks for name in dirs.Extra first, then in dirs.Path.
func findInSearchDirs(dirs SearchDirs, name, goos string, stat func(string) (os.FileInfo, error)) (string, error) {
	for _, dir := range dirs.Extra {
		candidate := filepath.Join(dir, name)
		slog.Debug("resolveBinPath:extra", "candidate", candidate)
		if info, err := stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	for _, dir := range dirs.Path {
		// A relative PATH entry would resolve against the working directory; skip it.
		if !filepath.IsAbs(dir) {
			continue
		}
		candidate := filepath.Join(dir, name)
		info, err := stat(candidate)
		if err != nil || info.IsDir() {
			continue
		}
		// Like exec.LookPath, require an executable bit on Unix.
		if goos != "windows" && info.Mode()&0o111 == 0 {
			continue
		}
		return candidate, nil
	}
	slog.Error("resolveBinPath:notFound", "name", name, "extra", dirs.Extra, "path", dirs.Path)
	return "", fmt.Errorf("查找目录和 PATH 目录中未找到可执行文件 %s", name)
}

// ResolveExecutable resolves a configured binary path (empty/name → search dirs + PATH; absolute → must exist).
func ResolveExecutable(path, defaultName string) (string, error) {
	return resolvePath(path, defaultName)
}

func resolvePath(path, defaultName string) (string, error) {
	path = strings.TrimSpace(path)
	if !strings.ContainsAny(path, "/\\") && filepath.VolumeName(path) == "" {
		name := path
		if name == "" {
			name = defaultName
		}
		return resolveBinPath(name)
	}

	// it needs to be abs path
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("路径不是绝对路径")
	}
	// Now we check if the file exists
	if binExists(path) {
		return path, nil
	}
	return "", fmt.Errorf("路径不存在或无权限")
}
