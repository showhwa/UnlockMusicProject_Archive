package probe

import (
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	appConfigDirName = "um-conv"
	binDirName       = "bin"
)

// macOSDefaultBinDirs are the usual Homebrew (Apple Silicon / Intel) and MacPorts bin directories.
// A GUI app launched from Finder gets a minimal PATH that normally lacks them.
var macOSDefaultBinDirs = []string{"/opt/homebrew/bin", "/usr/local/bin", "/opt/local/bin"}

// SearchDirs describes where external tools are looked up.
type SearchDirs struct {
	// Extra holds the platform-specific directories outside PATH, in lookup order.
	Extra []string `json:"extra"`
	// Path holds the directories split out of the PATH environment variable, in lookup order.
	Path []string `json:"path"`
}

// searchEnv carries the process and OS lookups so each platform can be tested in isolation.
type searchEnv struct {
	goos          string
	executable    func() (string, error)
	evalSymlinks  func(string) (string, error)
	userConfigDir func() (string, error)
	getenv        func(string) string
}

func defaultSearchEnv() searchEnv {
	return searchEnv{
		goos:          runtime.GOOS,
		executable:    os.Executable,
		evalSymlinks:  filepath.EvalSymlinks,
		userConfigDir: os.UserConfigDir,
		getenv:        os.Getenv,
	}
}

// CurrentSearchDirs returns the tool search directories of the running platform.
func CurrentSearchDirs() SearchDirs {
	return defaultSearchEnv().searchDirs()
}

func (e searchEnv) searchDirs() SearchDirs {
	var extra []string
	pathDirs := splitPathEnv(e.getenv("PATH"))

	switch e.goos {
	case "darwin":
		extra = e.darwinExtraDirs(pathDirs)
	default: // windows, linux and other unixes share the same layout
		extra = e.portableExtraDirs()
	}
	return SearchDirs{Extra: uniqueDirs(e.goos, extra), Path: pathDirs}
}

// exeDir returns the directory of the running executable (symlinks kept as-is).
func (e searchEnv) exeDir() (string, bool) {
	exe, err := e.executable()
	if err != nil || exe == "" {
		slog.Warn("searchDirs:executable", "err", err)
		return "", false
	}
	return filepath.Dir(exe), true
}

// userBinDir returns <UserConfigDir>/um-conv/bin without creating it.
func (e searchEnv) userBinDir() (string, bool) {
	dir, err := e.userConfigDir()
	if err != nil || dir == "" {
		slog.Warn("searchDirs:userConfigDir", "err", err)
		return "", false
	}
	return filepath.Join(dir, appConfigDirName, binDirName), true
}

// portableExtraDirs: <exeDir>/bin, then <UserConfigDir>/um-conv/bin (Windows %APPDATA%, Linux XDG config).
func (e searchEnv) portableExtraDirs() []string {
	var dirs []string
	if dir, ok := e.exeDir(); ok {
		dirs = append(dirs, filepath.Join(dir, binDirName))
	}
	if dir, ok := e.userBinDir(); ok {
		dirs = append(dirs, dir)
	}
	return dirs
}

// darwinExtraDirs: bundle Helpers (or <exeDir>/bin outside a bundle), the user's Application
// Support bin, then Homebrew / MacPorts defaults that are not already in PATH.
func (e searchEnv) darwinExtraDirs(pathDirs []string) []string {
	var dirs []string
	if helpers, ok := e.appBundleHelpersDir(); ok {
		dirs = append(dirs, helpers)
	} else if dir, ok := e.exeDir(); ok {
		dirs = append(dirs, filepath.Join(dir, binDirName))
	}
	if dir, ok := e.userBinDir(); ok {
		dirs = append(dirs, dir)
	}
	inPath := make(map[string]bool, len(pathDirs))
	for _, dir := range pathDirs {
		inPath[filepath.Clean(dir)] = true
	}
	for _, dir := range macOSDefaultBinDirs {
		if !inPath[filepath.Clean(dir)] {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// appBundleHelpersDir returns "<Name>.app/Contents/Helpers" when the (symlink-resolved)
// executable lives in "<Name>.app/Contents/MacOS".
func (e searchEnv) appBundleHelpersDir() (string, bool) {
	exe, err := e.executable()
	if err != nil || exe == "" {
		return "", false
	}
	if resolved, err := e.evalSymlinks(exe); err == nil && resolved != "" {
		exe = resolved
	}
	macOSDir := filepath.Dir(exe)
	contents := filepath.Dir(macOSDir)
	bundle := filepath.Dir(contents)
	if filepath.Base(macOSDir) != "MacOS" || filepath.Base(contents) != "Contents" ||
		!strings.HasSuffix(strings.ToLower(filepath.Base(bundle)), ".app") {
		return "", false
	}
	return filepath.Join(contents, "Helpers"), true
}

// splitPathEnv splits a PATH value into directories, dropping empty entries.
func splitPathEnv(value string) []string {
	var dirs []string
	for _, dir := range filepath.SplitList(value) {
		if dir != "" {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// uniqueDirs drops repeated directories while keeping the first occurrence.
func uniqueDirs(goos string, dirs []string) []string {
	seen := make(map[string]bool, len(dirs))
	var out []string
	for _, dir := range dirs {
		key := filepath.Clean(dir)
		if goos == "windows" {
			key = strings.ToLower(key)
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, dir)
	}
	return out
}
