package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleInfoPlist = `<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
    <dict>
        <key>CFBundlePackageType</key>
            <string>APPL</string>
        <key>CFBundleName</key>
            <string>音视频转换器</string>
        <key>CFBundleExecutable</key>
            <string>um-conv</string>
        <key>CFBundleIconFile</key>
            <string>icons</string>
        <key>CFBundleIconName</key>
            <string>appicon</string>
    </dict>
</plist>
`

func TestPatchDarwinInfoPlistWithoutAssetsCar(t *testing.T) {
	got, err := patchDarwinInfoPlist(sampleInfoPlist, "um-conv", false)
	if err != nil {
		t.Fatalf("patchDarwinInfoPlist failed: %v", err)
	}
	if strings.Contains(got, "音视频转换器") {
		t.Fatalf("CFBundleName should be replaced with um-conv:\n%s", got)
	}
	if !strings.Contains(got, "<key>CFBundleName</key>\n            <string>um-conv</string>") {
		t.Fatalf("expected CFBundleName=um-conv:\n%s", got)
	}
	if !strings.Contains(got, "<key>CFBundleDisplayName</key>\n            <string>um-conv</string>") {
		t.Fatalf("expected CFBundleDisplayName=um-conv:\n%s", got)
	}
	if !strings.Contains(got, "<key>CFBundleDevelopmentRegion</key>\n            <string>en</string>") {
		t.Fatalf("expected CFBundleDevelopmentRegion=en:\n%s", got)
	}
	if !strings.Contains(got, "<key>LSHasLocalizedDisplayName</key>\n            <true/>") {
		t.Fatalf("expected LSHasLocalizedDisplayName=<true/>:\n%s", got)
	}
	if strings.Contains(got, "CFBundleIconName") {
		t.Fatalf("expected CFBundleIconName removed when Assets.car absent:\n%s", got)
	}

	// Idempotent second run.
	again, err := patchDarwinInfoPlist(got, "um-conv", false)
	if err != nil {
		t.Fatalf("second patch failed: %v", err)
	}
	if again != got {
		t.Fatalf("patch should be idempotent:\nfirst:\n%s\nsecond:\n%s", got, again)
	}
}

func TestPatchDarwinInfoPlistWithAssetsCar(t *testing.T) {
	got, err := patchDarwinInfoPlist(sampleInfoPlist, "um-conv", true)
	if err != nil {
		t.Fatalf("patchDarwinInfoPlist failed: %v", err)
	}
	if !strings.Contains(got, "<key>CFBundleIconName</key>") {
		t.Fatalf("expected CFBundleIconName preserved when Assets.car exists:\n%s", got)
	}
}

func TestWriteDarwinLocalizations(t *testing.T) {
	root := t.TempDir()
	if err := writeDarwinLocalizations(root, "um-conv"); err != nil {
		t.Fatalf("writeDarwinLocalizations failed: %v", err)
	}

	checks := map[string]string{
		"en":      "um-conv",
		"zh-Hans": "音乐解锁",
		"zh-Hant": "音乐解锁",
	}
	for locale, want := range checks {
		p := filepath.Join(root, "build", "darwin", locale+".lproj", "InfoPlist.strings")
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		text := string(data)
		if !strings.Contains(text, `"`+"CFBundleDisplayName"+`" = "`+want+`";`) {
			t.Fatalf("%s missing CFBundleDisplayName=%s:\n%s", locale, want, text)
		}
		if !strings.Contains(text, `"`+"CFBundleName"+`" = "`+want+`";`) {
			t.Fatalf("%s missing CFBundleName=%s:\n%s", locale, want, text)
		}
	}
}

func TestPatchDarwinTaskfile(t *testing.T) {
	sample := `  create:app:bundle:
    cmds:
      - cp build/darwin/Info.plist "{{.BIN_DIR}}/{{.APP_NAME}}.app/Contents"
      - task: '{{if eq OS "darwin"}}codesign:adhoc{{else}}codesign:skip{{end}}'

  run:
    cmds:
      - cp "build/darwin/Info.dev.plist" "{{.BIN_DIR}}/{{.APP_NAME}}.dev.app/Contents/Info.plist"
      - xattr -cr "{{.BIN_DIR}}/{{.APP_NAME}}.dev.app"
`
	got, err := patchDarwinTaskfile(sample)
	if err != nil {
		t.Fatalf("patchDarwinTaskfile failed: %v", err)
	}
	if strings.Count(got, "for lproj in build/darwin/*.lproj") != 2 {
		t.Fatalf("expected 2 lproj copy blocks:\n%s", got)
	}
	if strings.Index(got, ".app/Contents/Resources/") > strings.Index(got, "codesign:adhoc") {
		t.Fatalf("prod lproj copy must precede codesign:\n%s", got)
	}
	if strings.Index(got, ".dev.app/Contents/Resources/") > strings.Index(got, "xattr -cr") {
		t.Fatalf("dev lproj copy must precede xattr/codesign:\n%s", got)
	}

	// Idempotent second run.
	again, err := patchDarwinTaskfile(got)
	if err != nil {
		t.Fatalf("second patch failed: %v", err)
	}
	if again != got {
		t.Fatalf("patch should be idempotent:\n%s", again)
	}
}
