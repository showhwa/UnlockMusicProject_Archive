package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestResolveTarget(t *testing.T) {
	tests := []struct {
		name     string
		reqOS    string
		reqArch  string
		hostOS   string
		hostArch string
		wantOS   string
		wantArch string
		wantErr  bool
	}{
		{name: "default darwin host", hostOS: "darwin", hostArch: "arm64", wantOS: "darwin", wantArch: "universal"},
		{name: "default windows host", hostOS: "windows", hostArch: "amd64", wantOS: "windows", wantArch: "amd64"},
		{name: "default linux amd64 host", hostOS: "linux", hostArch: "amd64", wantOS: "linux", wantArch: "amd64"},
		{name: "default linux arm64 host", hostOS: "linux", hostArch: "arm64", wantOS: "linux", wantArch: "arm64"},
		{name: "default linux 386 host fallback", hostOS: "linux", hostArch: "386", wantOS: "linux", wantArch: "amd64"},
		{name: "win64 alias", reqOS: "win64", hostOS: "linux", hostArch: "amd64", wantOS: "windows", wantArch: "amd64"},
		{name: "win32 alias", reqOS: "win32", hostOS: "darwin", hostArch: "arm64", wantOS: "windows", wantArch: "amd64"},
		{name: "windows arm64", reqOS: "win", reqArch: "ARM64", hostOS: "linux", hostArch: "amd64", wantOS: "windows", wantArch: "arm64"},
		{name: "windows 386", reqOS: "windows", reqArch: "386", hostOS: "linux", hostArch: "amd64", wantOS: "windows", wantArch: "386"},
		{name: "macos alias universal2", reqOS: "macos", reqArch: "universal2", hostOS: "linux", hostArch: "amd64", wantOS: "darwin", wantArch: "universal"},
		{name: "osx alias arm64", reqOS: "osx", reqArch: "arm64", hostOS: "windows", hostArch: "amd64", wantOS: "darwin", wantArch: "arm64"},
		{name: "darwin amd64", reqOS: "darwin", reqArch: "amd64", hostOS: "linux", hostArch: "amd64", wantOS: "darwin", wantArch: "amd64"},
		{name: "cross linux arm64 from darwin", reqOS: "linux", reqArch: "arm64", hostOS: "darwin", hostArch: "arm64", wantOS: "linux", wantArch: "arm64"},
		{name: "cross linux default from darwin", reqOS: "linux", hostOS: "darwin", hostArch: "arm64", wantOS: "linux", wantArch: "amd64"},
		{name: "unsupported os", reqOS: "freebsd", hostOS: "linux", hostArch: "amd64", wantErr: true},
		{name: "unsupported darwin arch", reqOS: "darwin", reqArch: "386", hostOS: "darwin", hostArch: "arm64", wantErr: true},
		{name: "unsupported windows arch", reqOS: "windows", reqArch: "universal", hostOS: "linux", hostArch: "amd64", wantErr: true},
		{name: "unsupported linux arch", reqOS: "linux", reqArch: "386", hostOS: "linux", hostArch: "amd64", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotOS, gotArch, err := resolveTarget(tc.reqOS, tc.reqArch, tc.hostOS, tc.hostArch)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got (%q, %q)", gotOS, gotArch)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotOS != tc.wantOS || gotArch != tc.wantArch {
				t.Fatalf("got (%q, %q), want (%q, %q)", gotOS, gotArch, tc.wantOS, tc.wantArch)
			}
		})
	}
}

func TestToolEnvAndGoBuildEnv(t *testing.T) {
	base := []string{
		"PATH=/usr/bin",
		"GOOS=windows",
		"GOARCH=386",
		"CGO_ENABLED=1",
		"WAILS_MCP_CHILD=0",
		"WAILS_PUREGO=0",
		"CUSTOM_VAR=keep",
	}

	tEnv := toolEnv(base)
	for _, want := range []string{"PATH=/usr/bin", "CUSTOM_VAR=keep", "CGO_ENABLED=0", "WAILS_MCP_CHILD=1", "WAILS_PUREGO=1"} {
		if !slices.Contains(tEnv, want) {
			t.Fatalf("toolEnv missing %q: %v", want, tEnv)
		}
	}
	for _, entry := range tEnv {
		k, _, _ := strings.Cut(entry, "=")
		if k == "GOOS" || k == "GOARCH" {
			t.Fatalf("toolEnv should strip %q: %v", entry, tEnv)
		}
		if entry == "CGO_ENABLED=1" || entry == "WAILS_MCP_CHILD=0" || entry == "WAILS_PUREGO=0" {
			t.Fatalf("toolEnv kept stale %q: %v", entry, tEnv)
		}
	}

	bEnv := goBuildEnv(base, "linux", "arm64")
	for _, want := range []string{"PATH=/usr/bin", "CUSTOM_VAR=keep", "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0"} {
		if !slices.Contains(bEnv, want) {
			t.Fatalf("goBuildEnv missing %q: %v", want, bEnv)
		}
	}
	for _, entry := range bEnv {
		k, _, _ := strings.Cut(entry, "=")
		switch k {
		case "CGO_CFLAGS", "CGO_LDFLAGS", "MACOSX_DEPLOYMENT_TARGET":
			t.Fatalf("unexpected CGO env var %q in goBuildEnv", entry)
		}
		if entry == "GOOS=windows" || entry == "GOARCH=386" || entry == "CGO_ENABLED=1" {
			t.Fatalf("stale env var %q was not replaced: %v", entry, bEnv)
		}
	}
}

func TestCommandArgs(t *testing.T) {
	winArgs := goBuildArgs("windows", "dist/um-conv.exe", "v1.2.3", "abc1234")
	wantWin := []string{
		"build",
		"-tags", "production",
		"-trimpath",
		"-buildvcs=false",
		"-ldflags=-w -s -H windowsgui -X main.AppVersion=v1.2.3 -X main.AppCommit=abc1234",
		"-o", "dist/um-conv.exe",
		".",
	}
	if !reflect.DeepEqual(winArgs, wantWin) {
		t.Fatalf("windows goBuildArgs = %#v, want %#v", winArgs, wantWin)
	}

	for _, goos := range []string{"darwin", "linux"} {
		got := goBuildArgs(goos, "/tmp/um-conv", "v1.2.3", "abc1234")
		want := []string{
			"build",
			"-tags", "production,purego",
			"-trimpath",
			"-buildvcs=false",
			"-ldflags=-w -s -X main.AppVersion=v1.2.3 -X main.AppCommit=abc1234",
			"-o", "/tmp/um-conv",
			".",
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s goBuildArgs = %#v, want %#v", goos, got, want)
		}
	}

	wantBindings := []string{"generate", "bindings", "-clean=true", "-f", "-tags=purego", "-time-type=Date", "-ts", "./..."}
	if got := bindingsArgs(); !reflect.DeepEqual(got, wantBindings) {
		t.Fatalf("bindingsArgs = %#v, want %#v", got, wantBindings)
	}

	wantSyso := []string{
		"generate", "syso",
		"-arch", "amd64",
		"-icon", "app/assets/icon.ico",
		"-manifest", "build/windows/wails.exe.manifest",
		"-info", "build/windows/info.json",
		"-out", "wails_windows_amd64.syso",
	}
	if got := sysoArgs("amd64", "app/assets/icon.ico", "build/windows/wails.exe.manifest", "build/windows/info.json", "wails_windows_amd64.syso"); !reflect.DeepEqual(got, wantSyso) {
		t.Fatalf("sysoArgs = %#v, want %#v", got, wantSyso)
	}

	wantLipo := []string{"tool", "lipo", "-output", "/tmp/out", "-input", "/tmp/amd64", "-input", "/tmp/arm64"}
	if got := lipoArgs("/tmp/out", "/tmp/amd64", "/tmp/arm64"); !reflect.DeepEqual(got, wantLipo) {
		t.Fatalf("lipoArgs = %#v, want %#v", got, wantLipo)
	}

	wantSign := []string{"tool", "sign", "--input", "/tmp/um-conv.app", "--identity", "-"}
	if got := signArgs("/tmp/um-conv.app"); !reflect.DeepEqual(got, wantSign) {
		t.Fatalf("signArgs = %#v, want %#v", got, wantSign)
	}
}

func TestNeedsBootstrap(t *testing.T) {
	root := t.TempDir()
	if needsBootstrap(root, "linux") {
		t.Fatal("linux should not require build/ bootstrap")
	}
	if !needsBootstrap(root, "windows") {
		t.Fatal("windows should require bootstrap when build/ is missing")
	}
	if !needsBootstrap(root, "darwin") {
		t.Fatal("darwin should require bootstrap when build/ is missing")
	}

	for _, rel := range []string{
		filepath.Join("build", "config.yml"),
		filepath.Join("build", "windows", "wails.exe.manifest"),
		filepath.Join("build", "windows", "info.json"),
	} {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("ok"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if needsBootstrap(root, "windows") {
		t.Fatal("windows should not require bootstrap when required files exist")
	}
	if !needsBootstrap(root, "darwin") {
		t.Fatal("darwin should still require bootstrap when darwin assets are missing")
	}

	for _, rel := range []string{
		filepath.Join("build", "darwin", "Info.plist"),
		filepath.Join("build", "darwin", "icons.icns"),
	} {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("ok"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if needsBootstrap(root, "darwin") {
		t.Fatal("darwin should not require bootstrap when required files exist")
	}
}

func TestAssembleAppBundle(t *testing.T) {
	const testPlist = `<key>CFBundleVersion</key><string>0.1.0</string>
 <key>CFBundleShortVersionString</key><string>0.1.0</string>
 <key>NSHumanReadableCopyright</key><string>(c) 2026</string>`
	root := t.TempDir()
	darwinDir := filepath.Join(root, "build", "darwin")
	lprojDir := filepath.Join(darwinDir, "zh-Hans.lproj")
	if err := os.MkdirAll(lprojDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(darwinDir, "Info.plist"), []byte(testPlist), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(darwinDir, "icons.icns"), []byte("icns"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(darwinDir, "Assets.car"), []byte("car"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lprojDir, "InfoPlist.strings"), []byte("strings"), 0o644); err != nil {
		t.Fatal(err)
	}

	binSrc := filepath.Join(root, "um-conv-bin")
	if err := os.WriteFile(binSrc, []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}

	appDir := filepath.Join(t.TempDir(), appBundleName)
	if err := assembleAppBundle(root, appDir, binSrc, "v1.2.3-alpha-2-gabcdef&test"); err != nil {
		t.Fatalf("assembleAppBundle failed: %v", err)
	}

	credits, err := os.ReadFile(filepath.Join(appDir, "Contents", "Resources", "Credits.html"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(credits, []byte("1.2.3")) || !bytes.Contains(credits, []byte(`href="https://git.um-react.app/um/um-conv"`)) {
		t.Fatalf("unexpected credits: %s", credits)
	}

	binInfo, err := os.Stat(filepath.Join(appDir, "Contents", "MacOS", binaryName))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && binInfo.Mode().Perm() != 0o755 {
		t.Fatalf("bundle binary perm = %o, want 0755", binInfo.Mode().Perm())
	}

	for _, check := range []struct {
		rel  string
		want string
	}{
		{filepath.Join("Contents", "Info.plist"), strings.NewReplacer("0.1.0", "1.2.3", "(c) 2026", "© 2026 UM 开发团队").Replace(testPlist)},
		{filepath.Join("Contents", "Resources", "icons.icns"), "icns"},
		{filepath.Join("Contents", "Resources", "Assets.car"), "car"},
		{filepath.Join("Contents", "Resources", "zh-Hans.lproj", "InfoPlist.strings"), "strings"},
	} {
		got, err := os.ReadFile(filepath.Join(appDir, check.rel))
		if err != nil {
			t.Fatalf("read %s: %v", check.rel, err)
		}
		if string(got) != check.want {
			t.Fatalf("%s = %q, want %q", check.rel, got, check.want)
		}
	}
}

func TestResolveBuildIdentity(t *testing.T) {
	if v, c := resolveBuildIdentity("v1.0.0\n", true, "abc123\n"); v != "v1.0.0" || c != "abc123" {
		t.Fatalf("got (%q, %q), want (v1.0.0, abc123)", v, c)
	}
	if v, c := resolveBuildIdentity("", false, ""); v != defaultVersion || c != defaultCommit {
		t.Fatalf("got (%q, %q), want (%q, %q)", v, c, defaultVersion, defaultCommit)
	}
	if v, c := resolveBuildIdentity("v1.0.0-dirty", true, "  "); v != "v1.0.0-dirty" || c != defaultCommit {
		t.Fatalf("got (%q, %q), want (v1.0.0-dirty, %q)", v, c, defaultCommit)
	}
}

func TestCopyDir(t *testing.T) {
	src := t.TempDir()
	dst := filepath.Join(t.TempDir(), "zh-Hans.lproj")
	if err := os.WriteFile(filepath.Join(src, "InfoPlist.strings"), []byte("test"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyDir(src, dst); err != nil {
		t.Fatalf("copyDir failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dst, "InfoPlist.strings"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "test" {
		t.Fatalf("got %q, want test", got)
	}
}

func TestCopyPlatformAssets(t *testing.T) {
	t.Run("missing directory logs info and skips", func(t *testing.T) {
		root := t.TempDir()
		assetsBase := filepath.Join(root, "scripts", "build-prod", "assets")
		outDir := filepath.Join(root, "dist")
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}

		var logs bytes.Buffer
		if err := copyPlatformAssets(root, assetsBase, "windows", outDir, &logs); err != nil {
			t.Fatalf("copyPlatformAssets failed: %v", err)
		}
		got := logs.String()
		if !strings.Contains(got, "INFO") || !strings.Contains(got, "scripts/build-prod/assets/windows") {
			t.Fatalf("unexpected log output: %q", got)
		}
	})

	t.Run("existing directory copies files and skips DS_Store", func(t *testing.T) {
		root := t.TempDir()
		assetsBase := filepath.Join(root, "scripts", "build-prod", "assets")
		darwinAssets := filepath.Join(assetsBase, "darwin")
		subDir := filepath.Join(darwinAssets, "sub")
		if err := os.MkdirAll(subDir, 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(darwinAssets, "使用说明.txt"), []byte("readme"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(subDir, "note.txt"), []byte("nested"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(darwinAssets, "run.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(darwinAssets, ".DS_Store"), []byte("junk"), 0o644); err != nil {
			t.Fatal(err)
		}

		outDir := filepath.Join(root, "dist")
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}

		var logs bytes.Buffer
		if err := copyPlatformAssets(root, assetsBase, "darwin", outDir, &logs); err != nil {
			t.Fatalf("copyPlatformAssets failed: %v", err)
		}

		for _, tc := range []struct {
			rel  string
			want string
		}{
			{"使用说明.txt", "readme"},
			{filepath.Join("sub", "note.txt"), "nested"},
			{"run.sh", "#!/bin/sh\n"},
		} {
			got, err := os.ReadFile(filepath.Join(outDir, tc.rel))
			if err != nil {
				t.Fatalf("read copied %s: %v", tc.rel, err)
			}
			if string(got) != tc.want {
				t.Fatalf("%s = %q, want %q", tc.rel, got, tc.want)
			}
		}

		if runtime.GOOS != "windows" {
			info, err := os.Stat(filepath.Join(outDir, "run.sh"))
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != 0o755 {
				t.Fatalf("run.sh perm = %o, want 0755", info.Mode().Perm())
			}
		}

		if _, err := os.Stat(filepath.Join(outDir, ".DS_Store")); !os.IsNotExist(err) {
			t.Fatalf(".DS_Store should not be copied, stat err = %v", err)
		}
	})

	t.Run("non-directory path returns error", func(t *testing.T) {
		root := t.TempDir()
		assetsBase := filepath.Join(root, "scripts", "build-prod", "assets")
		if err := os.MkdirAll(assetsBase, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(assetsBase, "linux"), []byte("not a dir"), 0o644); err != nil {
			t.Fatal(err)
		}
		outDir := filepath.Join(root, "dist")
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}

		var logs bytes.Buffer
		if err := copyPlatformAssets(root, assetsBase, "linux", outDir, &logs); err == nil {
			t.Fatal("expected error for non-directory assets path")
		}
	})
}

func TestResolveMode(t *testing.T) {
	tests := []struct {
		name         string
		frontendOnly bool
		skipFrontend bool
		want         buildMode
		wantErr      bool
	}{
		{name: "default", want: modeFull},
		{name: "frontend only", frontendOnly: true, want: modeFrontendOnly},
		{name: "skip frontend", skipFrontend: true, want: modeSkipFrontend},
		{name: "mutually exclusive", frontendOnly: true, skipFrontend: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveMode(tt.frontendOnly, tt.skipFrontend)
			if (err != nil) != tt.wantErr {
				t.Fatalf("resolveMode error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("resolveMode = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRequiredTools(t *testing.T) {
	if got, want := requiredTools(modeFull), []string{"wails3", "go", "npm"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("full tools = %#v, want %#v", got, want)
	}
	if got, want := requiredTools(modeFrontendOnly), []string{"wails3", "go", "npm"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("frontend-only tools = %#v, want %#v", got, want)
	}
	if got, want := requiredTools(modeSkipFrontend), []string{"wails3", "go"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("skip-frontend tools = %#v, want %#v", got, want)
	}
}

func TestCheckFrontendDist(t *testing.T) {
	root := t.TempDir()
	if err := checkFrontendDist(root); err == nil {
		t.Fatal("expected error when frontend/dist is missing")
	}

	dist := filepath.Join(root, "frontend", "dist")
	if err := os.MkdirAll(dist, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := checkFrontendDist(root); err == nil {
		t.Fatal("expected error when frontend/dist/index.html is missing")
	}

	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkFrontendDist(root); err != nil {
		t.Fatalf("checkFrontendDist: %v", err)
	}
}

func TestWindowsVersionResources(t *testing.T) {
	dir := t.TempDir()
	version := "v1.2.3-alpha-2-gabcdef-dirty"
	src, dst := filepath.Join(dir, "template"), filepath.Join(dir, "output")
	template := `{"fixed":{"file_version":"0.1.0","product_version":"0.1.0"},"info":{"0409":{"ProductName":"Example","CompanyName":"um-conv","FileDescription":"音视频转换器最小示例","LegalCopyright":"(c) 2026","Comments":"Wails v3 + React + ffmpeg"},"0804":{"ProductName":"音视频转换器"}}}`
	if err := os.WriteFile(src, []byte(template), 0644); err != nil {
		t.Fatal(err)
	}
	if err := writeWindowsInfo(src, dst, version); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("最小示例")) || bytes.Contains(data, []byte("Wails v3")) {
		t.Fatalf("stale Windows metadata: %s", data)
	}
	for _, want := range []string{
		`"file_version":"1.2.3.0"`, `"product_version":"1.2.3.0"`,
		`"FileVersion":"1.2.3-alpha-2-gabcdef-dirty"`, `"ProductVersion":"1.2.3-alpha-2-gabcdef-dirty"`,
		`"ProductName":"Example"`, `"ProductName":"um-conv"`,
		`"CompanyName":"UM 开发团队"`, `"FileDescription":"音乐解锁 - 音频转换器"`,
		`"LegalCopyright":"© 2026 UM 开发团队"`, `"Comments":"https://git.um-react.app/um/um-conv"`,
	} {
		if !bytes.Contains(data, []byte(want)) {
			t.Fatalf("missing %s in %s", want, data)
		}
	}
	manifest := `<assemblyIdentity type="win32" version="0.1.0"/>`
	if err := os.WriteFile(src, []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	if err := writeResourceXML(src, dst, xmlField{manifestVersion, numericVersion(version) + ".0"}); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != strings.ReplaceAll(manifest, "0.1.0", "1.2.3.0") {
		t.Fatalf("unexpected manifest: %s", data)
	}
}

func TestNumericVersion(t *testing.T) {
	for input, want := range map[string]string{"v1.2.3": "1.2.3", "1.2.3-alpha": "1.2.3", "abcdef-dirty": "0.0.0", "v1.2.65536": "0.0.0"} {
		if got := numericVersion(input); got != want {
			t.Errorf("numericVersion(%q) = %q, want %q", input, got, want)
		}
	}
}
