// Bootstrap generates the gitignored build/ scaffold via wails3.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"git.um-react.app/um/um-conv/scripts/internal/iconstage"
	"git.um-react.app/um/um-conv/scripts/internal/product"
	"github.com/pelletier/go-toml/v2"
)

type BuildConfig struct {
	Name               string
	BinaryName         string
	Dir                string
	ProductName        string
	ProductCompany     string
	ProductIdentifier  string
	ProductDescription string
	ProductCopyright   string
	ProductComments    string
	ProductVersion     string
}

func readBuildConfig(path string) BuildConfig {
	buildConfig := BuildConfig{
		Name:               "um-conv",
		BinaryName:         "um-conv",
		Dir:                "build",
		ProductName:        product.Name,
		ProductCompany:     product.Company,
		ProductIdentifier:  "com.um.conv",
		ProductDescription: product.Description,
		ProductCopyright:   product.Copyright,
		ProductComments:    product.URL,
		ProductVersion:     "0.1.0",
	}
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Use default config as it is, if file does not exist
			return buildConfig
		}
		fatalf("read config: %v", err)
	}
	if err := toml.Unmarshal(content, &buildConfig); err != nil {
		fatalf("unmarshal config: %v", err)
	}
	return buildConfig
}

func isBootstrapped(root string) bool {
	configPath := filepath.Join(root, "build", "config.yml")
	_, err := os.Stat(configPath)
	return err == nil
}

func main() {
	force := flag.Bool("force", false, "regenerate build/ even if it already exists")
	config := flag.String("config", "build.toml", "path to build.toml")
	flag.Parse()

	root, err := os.Getwd()
	if err != nil {
		fatalf("getwd: %v", err)
	}

	if _, err := exec.LookPath("wails3"); err != nil {
		fmt.Fprintln(os.Stderr, "未找到 wails3，请先安装：")
		fmt.Fprintln(os.Stderr, "  go install github.com/wailsapp/wails/v3/cmd/wails3@latest")
		os.Exit(1)
	}

	if isBootstrapped(root) && !*force {
		fmt.Println("SKIP: Already bootstrapped.")
		return
	}

	fmt.Println(">> 生成 build/ 脚手架…")
	buildDir := filepath.Join(root, "build")
	if err := os.RemoveAll(buildDir); err != nil {
		fatalf("remove build/: %v", err)
	}

	// Read off build.toml from project root, or `-config`
	buildConfig := readBuildConfig(filepath.Join(root, *config))

	cmd := exec.Command("wails3", "generate",
		"build-assets",
		"-name", buildConfig.Name,
		"-binaryname", buildConfig.BinaryName,
		"-dir", buildConfig.Dir,
		"-productname", buildConfig.ProductName,
		"-productcompany", buildConfig.ProductCompany,
		"-productidentifier", buildConfig.ProductIdentifier,
		"-productdescription", buildConfig.ProductDescription,
		"-productcopyright", buildConfig.ProductCopyright,
		"-productcomments", buildConfig.ProductComments,
		"-productversion", buildConfig.ProductVersion,
	)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fatalf("wails3 generate build-assets: %v", err)
	}

	fmt.Println(">> 生成应用图标…")
	if err := iconstage.Stage(root); err != nil {
		fatalf("stage icons: %v", err)
	}
	for _, rel := range []string{
		filepath.Join("build", "darwin", "Assets.car"),
		filepath.Join("build", "darwin", "icons.icns"),
		filepath.Join("build", "windows", "icon.ico"),
	} {
		if err := os.Remove(filepath.Join(root, rel)); err != nil && !errors.Is(err, os.ErrNotExist) {
			fatalf("remove default %s: %v", rel, err)
		}
	}

	iconCmd := exec.Command("wails3", "generate", "icons",
		"-input", "build/appicon.png",
		"-macfilename", "build/darwin/icons.icns",
		"-windowsfilename", "build/windows/icon.ico",
		"-iconcomposerinput", "build/appicon.icon",
		"-macassetdir", "build/darwin",
	)
	iconCmd.Dir = root
	iconCmd.Stdout = os.Stdout
	iconCmd.Stderr = os.Stderr
	if err := iconCmd.Run(); err != nil {
		fatalf("wails3 generate icons: %v", err)
	}

	fmt.Println(">> 配置 macOS 本地化显示名称…")
	if err := writeDarwinLocalizations(root, buildConfig.BinaryName); err != nil {
		fatalf("write darwin localizations: %v", err)
	}
	_, assetsCarErr := os.Stat(filepath.Join(root, "build", "darwin", "Assets.car"))
	hasAssetsCar := assetsCarErr == nil
	for _, plistName := range []string{"Info.plist", "Info.dev.plist"} {
		plistPath := filepath.Join(root, "build", "darwin", plistName)
		if err := patchDarwinInfoPlistFile(plistPath, buildConfig.BinaryName, hasAssetsCar); err != nil {
			fatalf("patch %s: %v", plistName, err)
		}
	}
	if err := patchDarwinTaskfileFile(filepath.Join(root, "build", "darwin", "Taskfile.yml")); err != nil {
		fatalf("patch build/darwin/Taskfile.yml: %v", err)
	}

	fmt.Println(">> 完成。接着可以：")
	fmt.Println("   just dev")
	fmt.Println("   just build-prod-win64")
	fmt.Println("   just build-prod-darwin")
}

func writeDarwinLocalizations(root, fallbackName string) error {
	locales := map[string]string{
		"en":      fallbackName,
		"zh-Hans": "音乐解锁",
		"zh-Hant": "音乐解锁",
	}
	for locale, displayName := range locales {
		dir := filepath.Join(root, "build", "darwin", locale+".lproj")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("mkdir %s: %w", dir, err)
		}
		content := fmt.Sprintf("\"CFBundleDisplayName\" = %q;\n\"CFBundleName\" = %q;\n", displayName, displayName)
		if err := os.WriteFile(filepath.Join(dir, "InfoPlist.strings"), []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s InfoPlist.strings: %w", locale, err)
		}
	}
	return nil
}

func patchDarwinInfoPlistFile(path, bundleBaseName string, hasAssetsCar bool) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	patched, err := patchDarwinInfoPlist(string(raw), bundleBaseName, hasAssetsCar)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(patched), 0o644)
}

var (
	rePlistStringKey = func(key string) *regexp.Regexp {
		return regexp.MustCompile(`(?s)([ \t]*)<key>` + regexp.QuoteMeta(key) + `</key>\s*<string>.*?</string>`)
	}
	rePlistBoolKey = func(key string) *regexp.Regexp {
		return regexp.MustCompile(`(?s)([ \t]*)<key>` + regexp.QuoteMeta(key) + `</key>\s*<(?:true|false)\s*/>`)
	}
	rePlistIconNameLine = regexp.MustCompile(`(?m)^[ \t]*<key>CFBundleIconName</key>\r?\n[ \t]*<string>.*?</string>\r?\n?`)
)

func patchDarwinInfoPlist(content, bundleBaseName string, hasAssetsCar bool) (string, error) {
	if !strings.Contains(content, "</dict>") {
		return "", fmt.Errorf("missing </dict> in Info.plist")
	}

	out := setPlistStringKey(content, "CFBundleName", bundleBaseName)
	out = setPlistStringKey(out, "CFBundleDisplayName", bundleBaseName)
	out = setPlistStringKey(out, "CFBundleDevelopmentRegion", "en")
	out = setPlistBoolKey(out, "LSHasLocalizedDisplayName", true)

	if !hasAssetsCar {
		out = rePlistIconNameLine.ReplaceAllString(out, "")
	}

	return out, nil
}

func setPlistStringKey(content, key, value string) string {
	re := rePlistStringKey(key)
	if re.MatchString(content) {
		return re.ReplaceAllStringFunc(content, func(match string) string {
			sub := re.FindStringSubmatch(match)
			indent := "        "
			if len(sub) > 1 && sub[1] != "" {
				indent = sub[1]
			}
			return fmt.Sprintf("%s<key>%s</key>\n%s    <string>%s</string>", indent, key, indent, escapeXML(value))
		})
	}
	entry := fmt.Sprintf("        <key>%s</key>\n            <string>%s</string>\n", key, escapeXML(value))
	return insertBeforeLastDictClose(content, entry)
}

func setPlistBoolKey(content, key string, value bool) string {
	boolTag := "<false/>"
	if value {
		boolTag = "<true/>"
	}
	re := rePlistBoolKey(key)
	if re.MatchString(content) {
		return re.ReplaceAllStringFunc(content, func(match string) string {
			sub := re.FindStringSubmatch(match)
			indent := "        "
			if len(sub) > 1 && sub[1] != "" {
				indent = sub[1]
			}
			return fmt.Sprintf("%s<key>%s</key>\n%s    %s", indent, key, indent, boolTag)
		})
	}
	entry := fmt.Sprintf("        <key>%s</key>\n            %s\n", key, boolTag)
	return insertBeforeLastDictClose(content, entry)
}

func insertBeforeLastDictClose(content, entry string) string {
	idx := strings.LastIndex(content, "</dict>")
	if idx < 0 {
		return content
	}
	lineStart := strings.LastIndex(content[:idx], "\n") + 1
	return content[:lineStart] + entry + content[lineStart:]
}

func escapeXML(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)
	return replacer.Replace(s)
}

func patchDarwinTaskfileFile(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	patched, err := patchDarwinTaskfile(string(raw))
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(patched), 0o644)
}

func patchDarwinTaskfile(content string) (string, error) {
	if strings.Contains(content, "for lproj in build/darwin/*.lproj") {
		return content, nil
	}

	const prodAnchor = `      - task: '{{if eq OS "darwin"}}codesign:adhoc{{else}}codesign:skip{{end}}'`
	const prodInsert = `      - |
          for lproj in build/darwin/*.lproj; do
            if [ -d "$lproj" ]; then
              cp -R "$lproj" "{{.BIN_DIR}}/{{.APP_NAME}}.app/Contents/Resources/"
            fi
          done
` + prodAnchor

	if !strings.Contains(content, prodAnchor) {
		return "", fmt.Errorf("missing create:app:bundle anchor in darwin Taskfile.yml")
	}
	out := strings.Replace(content, prodAnchor, prodInsert, 1)

	const devAnchor = `      - xattr -cr "{{.BIN_DIR}}/{{.APP_NAME}}.dev.app"`
	const devInsert = `      - |
          for lproj in build/darwin/*.lproj; do
            if [ -d "$lproj" ]; then
              cp -R "$lproj" "{{.BIN_DIR}}/{{.APP_NAME}}.dev.app/Contents/Resources/"
            fi
          done
` + devAnchor

	if !strings.Contains(out, devAnchor) {
		return "", fmt.Errorf("missing run anchor in darwin Taskfile.yml")
	}
	out = strings.Replace(out, devAnchor, devInsert, 1)

	return out, nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
