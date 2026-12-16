package probe

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func testEnv(goos, exe, configDir, path string) searchEnv {
	return searchEnv{
		goos:          goos,
		executable:    func() (string, error) { return exe, nil },
		evalSymlinks:  func(p string) (string, error) { return p, nil },
		userConfigDir: func() (string, error) { return configDir, nil },
		getenv: func(key string) string {
			if key == "PATH" {
				return path
			}
			return ""
		},
	}
}

func joinPath(dirs ...string) string {
	return strings.Join(dirs, string(filepath.ListSeparator))
}

func TestSearchDirsWindows(t *testing.T) {
	exe := filepath.Join(string(filepath.Separator), "C", "Apps", "um-conv", "um-conv.exe")
	appData := filepath.Join(string(filepath.Separator), "C", "Users", "me", "AppData", "Roaming")
	pathDirs := []string{filepath.Join(string(filepath.Separator), "C", "Windows"), filepath.Join(string(filepath.Separator), "C", "Tools")}
	got := testEnv("windows", exe, appData, joinPath(pathDirs[0], "", pathDirs[1])).searchDirs()

	want := SearchDirs{
		Extra: []string{
			filepath.Join(string(filepath.Separator), "C", "Apps", "um-conv", "bin"),
			filepath.Join(appData, "um-conv", "bin"),
		},
		Path: pathDirs,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("searchDirs() = %#v, want %#v", got, want)
	}
}

func TestSearchDirsLinux(t *testing.T) {
	exe := filepath.Join(string(filepath.Separator), "opt", "um-conv", "um-conv")
	config := filepath.Join(string(filepath.Separator), "home", "me", ".config")
	pathDirs := []string{filepath.Join(string(filepath.Separator), "usr", "bin")}
	got := testEnv("linux", exe, config, joinPath(pathDirs...)).searchDirs()

	want := SearchDirs{
		Extra: []string{
			filepath.Join(string(filepath.Separator), "opt", "um-conv", "bin"),
			filepath.Join(config, "um-conv", "bin"),
		},
		Path: pathDirs,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("searchDirs() = %#v, want %#v", got, want)
	}
}

func TestSearchDirsSkipsUnavailableLocations(t *testing.T) {
	env := testEnv("linux", "", "", "")
	env.executable = func() (string, error) { return "", errors.New("no exe") }
	env.userConfigDir = func() (string, error) { return "", errors.New("no config dir") }
	got := env.searchDirs()
	if len(got.Extra) != 0 || len(got.Path) != 0 {
		t.Fatalf("searchDirs() = %#v, want empty", got)
	}
}

func TestSearchDirsDarwinInsideAppBundle(t *testing.T) {
	sep := string(filepath.Separator)
	exe := filepath.Join(sep, "Applications", "音乐解锁.app", "Contents", "MacOS", "um-conv")
	config := filepath.Join(sep, "Users", "me", "Library", "Application Support")
	path := joinPath(filepath.Join(sep, "usr", "bin"), filepath.Join(sep, "bin"))
	got := testEnv("darwin", exe, config, path).searchDirs()

	want := []string{
		filepath.Join(sep, "Applications", "音乐解锁.app", "Contents", "Helpers"),
		filepath.Join(config, "um-conv", "bin"),
		"/opt/homebrew/bin",
		"/usr/local/bin",
		"/opt/local/bin",
	}
	if !reflect.DeepEqual(got.Extra, want) {
		t.Fatalf("Extra = %#v, want %#v", got.Extra, want)
	}
}

func TestSearchDirsDarwinFollowsSymlinkIntoAppBundle(t *testing.T) {
	sep := string(filepath.Separator)
	link := filepath.Join(sep, "usr", "local", "bin", "um-conv")
	real := filepath.Join(sep, "Applications", "um-conv.APP", "Contents", "MacOS", "um-conv")
	env := testEnv("darwin", link, filepath.Join(sep, "cfg"), "")
	env.evalSymlinks = func(p string) (string, error) {
		if p != link {
			t.Errorf("evalSymlinks(%q), want %q", p, link)
		}
		return real, nil
	}
	got := env.searchDirs().Extra
	want := filepath.Join(sep, "Applications", "um-conv.APP", "Contents", "Helpers")
	if len(got) == 0 || got[0] != want {
		t.Fatalf("Extra = %#v, want first %q", got, want)
	}
}

func TestSearchDirsDarwinOutsideAppBundle(t *testing.T) {
	sep := string(filepath.Separator)
	cases := map[string]string{
		"plain binary":      filepath.Join(sep, "Users", "me", "dev", "um-conv", "um-conv"),
		"not a .app parent": filepath.Join(sep, "Users", "me", "tools", "Contents", "MacOS", "um-conv"),
		"missing Contents":  filepath.Join(sep, "Applications", "um.app", "MacOS", "um-conv"),
	}
	for name, exe := range cases {
		t.Run(name, func(t *testing.T) {
			got := testEnv("darwin", exe, filepath.Join(sep, "cfg"), "").searchDirs().Extra
			want := filepath.Join(filepath.Dir(exe), "bin")
			if len(got) == 0 || got[0] != want {
				t.Fatalf("Extra = %#v, want first %q", got, want)
			}
		})
	}
}

func TestSearchDirsDarwinDropsDefaultsAlreadyInPath(t *testing.T) {
	sep := string(filepath.Separator)
	exe := filepath.Join(sep, "Users", "me", "um-conv")
	config := filepath.Join(sep, "cfg")
	path := joinPath("/opt/homebrew/bin/", "/usr/bin", "/usr/local/bin")
	got := testEnv("darwin", exe, config, path).searchDirs()

	want := []string{
		filepath.Join(sep, "Users", "me", "bin"),
		filepath.Join(config, "um-conv", "bin"),
		"/opt/local/bin",
	}
	if !reflect.DeepEqual(got.Extra, want) {
		t.Fatalf("Extra = %#v, want %#v", got.Extra, want)
	}
	// PATH itself stays untouched.
	if !reflect.DeepEqual(got.Path, []string{"/opt/homebrew/bin/", "/usr/bin", "/usr/local/bin"}) {
		t.Fatalf("Path = %#v", got.Path)
	}
}

func TestUniqueDirs(t *testing.T) {
	got := uniqueDirs("linux", []string{"/a/bin", "/a/bin/", "/b", "/A/bin"})
	if want := []string{"/a/bin", "/b", "/A/bin"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("linux uniqueDirs = %#v, want %#v", got, want)
	}
	if got := uniqueDirs("windows", []string{`C:\Bin`, `c:\bin`}); len(got) != 1 {
		t.Fatalf("windows uniqueDirs should be case-insensitive, got %#v", got)
	}
}
