package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"html/template"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"git.um-react.app/um/um-conv/scripts/internal/iconstage"
	"git.um-react.app/um/um-conv/scripts/internal/product"
)

const (
	appBundleName  = "um-conv.app"
	binaryName     = "um-conv"
	windowsExeName = "um-conv.exe"
	defaultVersion = "v0.0.0"
	defaultCommit  = "custom"
)

func main() {
	osFlag := flag.String("os", "", "target OS: windows (win64), darwin (macos), linux (default host OS)")
	archFlag := flag.String("arch", "", "target arch (darwin: universal/amd64/arm64; windows: amd64/arm64/386; linux: amd64/arm64)")
	outFlag := flag.String("o", "dist", "output directory")
	frontendOnly := flag.Bool("frontend-only", false, "只生成 TypeScript bindings 并构建前端（frontend/dist），不编译应用；与平台无关，忽略 -os/-arch/-o")
	skipFrontend := flag.Bool("skip-frontend", false, "跳过 bindings 生成与前端构建，直接使用已有的 frontend/dist（需先用 -frontend-only 生成）")
	flag.Parse()

	root, err := os.Getwd()
	if err != nil {
		fatalf("getwd: %v", err)
	}

	mode, err := resolveMode(*frontendOnly, *skipFrontend)
	if err != nil {
		fatalf("%v", err)
	}

	if mode == modeFrontendOnly {
		for _, tool := range requiredTools(mode) {
			if _, err := exec.LookPath(tool); err != nil {
				fatalf("未找到必需工具 %s: %v", tool, err)
			}
		}
		if err := buildFrontend(root, toolEnv(os.Environ())); err != nil {
			fatalf("%v", err)
		}
		return
	}

	targetOS, targetArch, err := resolveTarget(*osFlag, *archFlag, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		fatalf("%v", err)
	}

	for _, tool := range requiredTools(mode) {
		if _, err := exec.LookPath(tool); err != nil {
			fatalf("未找到必需工具 %s: %v", tool, err)
		}
	}
	if mode == modeSkipFrontend {
		if err := checkFrontendDist(root); err != nil {
			fatalf("%v", err)
		}
	}

	outDir := strings.TrimSpace(*outFlag)
	if outDir == "" {
		outDir = "dist"
	}
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(root, outDir)
	}

	version, commit := readBuildIdentity(root)
	fmt.Printf(">> version %s (%s), target %s/%s\n", version, commit, targetOS, targetArch)

	tEnv := toolEnv(os.Environ())

	if needsBootstrap(root, targetOS) {
		fmt.Println(">> 生成 build/ 脚手架…")
		if err := runCmd(root, tEnv, "go", "run", "./scripts/bootstrap", "-force"); err != nil {
			fatalf("bootstrap failed: %v", err)
		}
	} else if targetOS == "darwin" {
		fmt.Println(">> 准备应用图标…")
		if err := iconstage.Stage(root); err != nil {
			fatalf("stage icons: %v", err)
		}
		if err := runCmd(root, tEnv, "wails3", "generate", "icons",
			"-input", "build/appicon.png",
			"-macfilename", "build/darwin/icons.icns",
			"-windowsfilename", "build/windows/icon.ico",
			"-iconcomposerinput", "build/appicon.icon",
			"-macassetdir", "build/darwin",
		); err != nil {
			fatalf("wails3 generate icons: %v", err)
		}
	}

	if mode == modeSkipFrontend {
		fmt.Println(">> 跳过前端构建，使用已有的 frontend/dist")
	} else if err := buildFrontend(root, tEnv); err != nil {
		fatalf("%v", err)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatalf("创建输出目录失败: %v", err)
	}

	switch targetOS {
	case "windows":
		if err := buildWindows(root, outDir, targetArch, version, commit, tEnv); err != nil {
			fatalf("%v", err)
		}
	case "linux":
		if err := buildLinux(root, outDir, targetArch, version, commit); err != nil {
			fatalf("%v", err)
		}
	case "darwin":
		if err := buildDarwin(root, outDir, targetArch, version, commit, tEnv); err != nil {
			fatalf("%v", err)
		}
	default:
		fatalf("不支持的目标系统 %q", targetOS)
	}

	assetsBase := filepath.Join(root, "scripts", "build-prod", "assets")
	if err := copyPlatformAssets(root, assetsBase, targetOS, outDir, os.Stdout); err != nil {
		fatalf("拷贝平台资源失败: %v", err)
	}
}

// buildMode 描述前端部分与应用编译部分各执行哪些步骤。
type buildMode int

const (
	modeFull         buildMode = iota // 默认：前端 + 应用编译
	modeFrontendOnly                  // 仅前端（bindings + npm + vite）
	modeSkipFrontend                  // 仅应用编译，复用已有 frontend/dist
)

func resolveMode(frontendOnly, skipFrontend bool) (buildMode, error) {
	switch {
	case frontendOnly && skipFrontend:
		return modeFull, fmt.Errorf("-frontend-only 与 -skip-frontend 不能同时使用")
	case frontendOnly:
		return modeFrontendOnly, nil
	case skipFrontend:
		return modeSkipFrontend, nil
	default:
		return modeFull, nil
	}
}

func requiredTools(mode buildMode) []string {
	if mode == modeSkipFrontend {
		return []string{"wails3", "go"}
	}
	return []string{"wails3", "go", "npm"}
}

// checkFrontendDist 确认 frontend/dist 已就绪，go:embed 才能打包前端资源。
func checkFrontendDist(root string) error {
	index := filepath.Join(root, "frontend", "dist", "index.html")
	if _, err := os.Stat(index); err != nil {
		return fmt.Errorf("-skip-frontend 需要已构建的前端产物，缺少 %s（请先运行 -frontend-only）: %w", filepath.ToSlash(filepath.Join("frontend", "dist", "index.html")), err)
	}
	return nil
}

func buildFrontend(root string, tEnv []string) error {
	fmt.Println(">> 生成 TypeScript bindings…")
	if err := runCmd(root, tEnv, "wails3", bindingsArgs()...); err != nil {
		return fmt.Errorf("wails3 generate bindings: %w", err)
	}

	fmt.Println(">> 构建前端产物…")
	frontendDir := filepath.Join(root, "frontend")
	if _, err := os.Stat(filepath.Join(frontendDir, "node_modules")); os.IsNotExist(err) {
		if err := runCmd(frontendDir, nil, "npm", "ci"); err != nil {
			return fmt.Errorf("npm ci: %w", err)
		}
	}
	if err := runCmd(frontendDir, nil, "npm", "run", "build"); err != nil {
		return fmt.Errorf("npm run build: %w", err)
	}
	return nil
}

func resolveTarget(requestedOS, requestedArch, hostOS, hostArch string) (string, string, error) {
	rawOS := strings.ToLower(strings.TrimSpace(requestedOS))
	rawArch := strings.ToLower(strings.TrimSpace(requestedArch))

	var targetOS string
	switch rawOS {
	case "":
		targetOS = hostOS
	case "windows", "win", "win32":
		targetOS = "windows"
	case "win64":
		targetOS = "windows"
		if rawArch == "" {
			rawArch = "amd64"
		}
	case "darwin", "macos", "osx":
		targetOS = "darwin"
	case "linux":
		targetOS = "linux"
	default:
		return "", "", fmt.Errorf("不支持的目标系统 %q（可选：windows, darwin, linux）", rawOS)
	}

	switch targetOS {
	case "darwin":
		switch rawArch {
		case "", "universal", "universal2":
			return "darwin", "universal", nil
		case "amd64", "arm64":
			return "darwin", rawArch, nil
		default:
			return "", "", fmt.Errorf("darwin 不支持的架构 %q（可选：universal, amd64, arm64）", rawArch)
		}
	case "windows":
		switch rawArch {
		case "":
			return "windows", "amd64", nil
		case "amd64", "arm64", "386":
			return "windows", rawArch, nil
		default:
			return "", "", fmt.Errorf("windows 不支持的架构 %q（可选：amd64, arm64, 386）", rawArch)
		}
	case "linux":
		switch rawArch {
		case "":
			if hostOS == "linux" && (hostArch == "amd64" || hostArch == "arm64") {
				return "linux", hostArch, nil
			}
			return "linux", "amd64", nil
		case "amd64", "arm64":
			return "linux", rawArch, nil
		default:
			return "", "", fmt.Errorf("linux 不支持的架构 %q（可选：amd64, arm64）", rawArch)
		}
	default:
		return "", "", fmt.Errorf("不支持的目标系统 %q（可选：windows, darwin, linux）", targetOS)
	}
}

func needsBootstrap(root, targetOS string) bool {
	var required []string
	switch targetOS {
	case "darwin":
		required = []string{
			filepath.Join("build", "config.yml"),
			filepath.Join("build", "darwin", "Info.plist"),
			filepath.Join("build", "darwin", "icons.icns"),
		}
	case "windows":
		required = []string{
			filepath.Join("build", "config.yml"),
			filepath.Join("build", "windows", "wails.exe.manifest"),
			filepath.Join("build", "windows", "info.json"),
		}
	case "linux":
		return false
	default:
		return true
	}

	for _, rel := range required {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			return true
		}
	}
	return false
}

func buildWindows(root, outDir, arch, version, commit string, tEnv []string) error {
	iconPath := filepath.Join(root, "app", "assets", "icon.ico")
	manifestPath := filepath.Join(root, "build", "windows", "wails.exe.manifest")
	infoPath := filepath.Join(root, "build", "windows", "info.json")
	for _, p := range []string{iconPath, manifestPath, infoPath} {
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf("缺少 Windows 资源文件 %s: %w", p, err)
		}
	}

	tmpDir, err := os.MkdirTemp("", "um-conv-windows-prod-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)
	manifest := filepath.Join(tmpDir, "wails.exe.manifest")
	info := filepath.Join(tmpDir, "info.json")
	if err := writeWindowsInfo(infoPath, info, version); err != nil {
		return err
	}
	if err := writeResourceXML(manifestPath, manifest, xmlField{manifestVersion, numericVersion(version) + ".0"}); err != nil {
		return err
	}

	sysoName := fmt.Sprintf("wails_windows_%s.syso", arch)
	sysoPath := filepath.Join(root, sysoName)
	if err := os.Remove(sysoPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("清理旧 syso 失败: %w", err)
	}
	defer func() {
		_ = os.Remove(sysoPath)
	}()

	fmt.Println(">> 生成 Windows .syso 资源…")
	if err := runCmd(root, tEnv, "wails3", sysoArgs(
		arch,
		filepath.ToSlash(filepath.Join("app", "assets", "icon.ico")),
		manifest,
		info,
		sysoName,
	)...); err != nil {
		return fmt.Errorf("wails3 generate syso: %w", err)
	}

	outExe := filepath.Join(outDir, windowsExeName)
	fmt.Println(">> 编译 Windows 生产可执行文件…")
	env := goBuildEnv(os.Environ(), "windows", arch)
	args := goBuildArgs("windows", outExe, version, commit)
	if err := runCmd(root, env, "go", args...); err != nil {
		return fmt.Errorf("go build windows/%s: %w", arch, err)
	}
	if err := os.Chmod(outExe, 0o755); err != nil {
		return fmt.Errorf("chmod %s: %w", outExe, err)
	}
	printOutputPath(root, outExe)
	return nil
}

func buildLinux(root, outDir, arch, version, commit string) error {
	outBin := filepath.Join(outDir, binaryName)
	fmt.Println(">> 编译 Linux 生产可执行文件…")
	env := goBuildEnv(os.Environ(), "linux", arch)
	args := goBuildArgs("linux", outBin, version, commit)
	if err := runCmd(root, env, "go", args...); err != nil {
		return fmt.Errorf("go build linux/%s: %w", arch, err)
	}
	if err := os.Chmod(outBin, 0o755); err != nil {
		return fmt.Errorf("chmod %s: %w", outBin, err)
	}
	printOutputPath(root, outBin)
	return nil
}

func buildDarwin(root, outDir, arch, version, commit string, tEnv []string) error {
	tmpDir, err := os.MkdirTemp("", "um-conv-darwin-prod-*")
	if err != nil {
		return fmt.Errorf("mkdtemp: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	binOut := filepath.Join(tmpDir, binaryName)
	fmt.Println(">> 编译 macOS 生产二进制…")
	if err := buildDarwinBinary(root, tmpDir, binOut, arch, version, commit, tEnv); err != nil {
		return err
	}

	appDir := filepath.Join(outDir, appBundleName)
	if err := os.RemoveAll(appDir); err != nil {
		return fmt.Errorf("清理旧 .app 失败: %w", err)
	}
	if err := assembleAppBundle(root, appDir, binOut, version); err != nil {
		return fmt.Errorf("组装 .app 失败: %w", err)
	}

	fmt.Println(">> Ad-hoc 签名 .app…")
	if err := signAppBundle(root, appDir, tEnv); err != nil {
		return fmt.Errorf("签名 .app 失败: %w", err)
	}
	printOutputPath(root, appDir)
	return nil
}

func buildDarwinBinary(root, tmpDir, outPath, arch, version, commit string, tEnv []string) error {
	if arch == "universal" {
		amd64Out := filepath.Join(tmpDir, binaryName+"-amd64")
		arm64Out := filepath.Join(tmpDir, binaryName+"-arm64")
		if err := compileDarwinArch(root, amd64Out, "amd64", version, commit); err != nil {
			return err
		}
		if err := compileDarwinArch(root, arm64Out, "arm64", version, commit); err != nil {
			return err
		}
		return runCmd(root, tEnv, "wails3", lipoArgs(outPath, amd64Out, arm64Out)...)
	}
	return compileDarwinArch(root, outPath, arch, version, commit)
}

func compileDarwinArch(root, outPath, goarch, version, commit string) error {
	env := goBuildEnv(os.Environ(), "darwin", goarch)
	args := goBuildArgs("darwin", outPath, version, commit)
	return runCmd(root, env, "go", args...)
}

func toolEnv(base []string) []string {
	out := make([]string, 0, len(base)+3)
	for _, entry := range base {
		k, _, ok := strings.Cut(entry, "=")
		if ok {
			switch strings.ToUpper(k) {
			case "GOOS", "GOARCH", "CGO_ENABLED", "WAILS_MCP_CHILD", "WAILS_PUREGO":
				continue
			}
		}
		out = append(out, entry)
	}
	return append(out,
		"CGO_ENABLED=0",
		"WAILS_MCP_CHILD=1",
		"WAILS_PUREGO=1",
	)
}

func goBuildEnv(base []string, goos, goarch string) []string {
	out := make([]string, 0, len(base)+3)
	for _, entry := range base {
		k, _, ok := strings.Cut(entry, "=")
		if ok {
			switch strings.ToUpper(k) {
			case "GOOS", "GOARCH", "CGO_ENABLED":
				continue
			}
		}
		out = append(out, entry)
	}
	return append(out,
		"GOOS="+goos,
		"GOARCH="+goarch,
		"CGO_ENABLED=0",
	)
}

func goBuildArgs(goos, outPath, version, commit string) []string {
	tags := "production,purego"
	ldflags := fmt.Sprintf("-w -s -X main.AppVersion=%s -X main.AppCommit=%s", version, commit)
	if goos == "windows" {
		tags = "production"
		ldflags = fmt.Sprintf("-w -s -H windowsgui -X main.AppVersion=%s -X main.AppCommit=%s", version, commit)
	}
	return []string{
		"build",
		"-tags", tags,
		"-trimpath",
		"-buildvcs=false",
		"-ldflags=" + ldflags,
		"-o", outPath,
		".",
	}
}

func bindingsArgs() []string {
	return []string{
		"generate", "bindings",
		"-clean=true",
		"-f", "-tags=purego",
		"-time-type=Date",
		"-ts",
		"./...",
	}
}

func sysoArgs(arch, iconPath, manifestPath, infoPath, outPath string) []string {
	return []string{
		"generate", "syso",
		"-arch", arch,
		"-icon", iconPath,
		"-manifest", manifestPath,
		"-info", infoPath,
		"-out", outPath,
	}
}

func lipoArgs(outPath, amd64Path, arm64Path string) []string {
	return []string{
		"tool", "lipo",
		"-output", outPath,
		"-input", amd64Path,
		"-input", arm64Path,
	}
}

func signArgs(appDir string) []string {
	return []string{
		"tool", "sign",
		"--input", appDir,
		"--identity", "-",
	}
}

//go:embed Credits.html
var creditsHTML string

var creditsTemplate = template.Must(template.New("Credits.html").Parse(creditsHTML))

func assembleAppBundle(root, appDir, binPath, version string) error {
	contentsDir := filepath.Join(appDir, "Contents")
	macOSDir := filepath.Join(contentsDir, "MacOS")
	resDir := filepath.Join(contentsDir, "Resources")
	for _, dir := range []string{macOSDir, resDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	if err := copyFile(binPath, filepath.Join(macOSDir, binaryName), 0o755); err != nil {
		return err
	}
	number := numericVersion(version)
	if err := writeResourceXML(filepath.Join(root, "build", "darwin", "Info.plist"), filepath.Join(contentsDir, "Info.plist"),
		xmlField{bundleVersion, number},
		xmlField{shortVersion, number},
		xmlField{bundleCopyright, product.Copyright},
	); err != nil {
		return err
	}
	// AppKit loads Credits.html in the standard About panel.
	var credits bytes.Buffer
	if err := creditsTemplate.Execute(&credits, product.Project); err != nil {
		return fmt.Errorf("render Credits.html: %w", err)
	}
	if err := os.WriteFile(filepath.Join(resDir, "Credits.html"), credits.Bytes(), 0644); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(root, "build", "darwin", "icons.icns"), filepath.Join(resDir, "icons.icns"), 0o644); err != nil {
		return err
	}

	assetsCar := filepath.Join(root, "build", "darwin", "Assets.car")
	if _, err := os.Stat(assetsCar); err == nil {
		if err := copyFile(assetsCar, filepath.Join(resDir, "Assets.car"), 0o644); err != nil {
			return err
		}
	}

	lprojDirs, err := filepath.Glob(filepath.Join(root, "build", "darwin", "*.lproj"))
	if err != nil {
		return err
	}
	for _, src := range lprojDirs {
		info, err := os.Stat(src)
		if err != nil || !info.IsDir() {
			continue
		}
		if err := copyDir(src, filepath.Join(resDir, filepath.Base(src))); err != nil {
			return err
		}
	}

	return nil
}

func signAppBundle(root, appDir string, tEnv []string) error {
	if runtime.GOOS == "darwin" {
		if _, err := exec.LookPath("xattr"); err == nil {
			if err := runCmd(root, nil, "xattr", "-cr", appDir); err != nil {
				return fmt.Errorf("xattr -cr: %w", err)
			}
		}
	}
	if err := runCmd(root, tEnv, "wails3", signArgs(appDir)...); err != nil {
		return fmt.Errorf("wails3 tool sign: %w", err)
	}
	if runtime.GOOS == "darwin" {
		if _, err := exec.LookPath("codesign"); err == nil {
			if err := runCmd(root, nil, "codesign", "--verify", "--all-architectures", "--deep", "--strict", appDir); err != nil {
				return fmt.Errorf("codesign verify: %w", err)
			}
		}
	}
	return nil
}

func runCmd(dir string, env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target, 0o644)
	})
}

func copyPlatformAssets(root, assetsBaseDir, targetOS, outDir string, logw io.Writer) error {
	assetsDir := filepath.Join(assetsBaseDir, targetOS)
	displayPath := assetsDir
	if rel, err := filepath.Rel(root, assetsDir); err == nil {
		displayPath = filepath.ToSlash(rel)
	}

	info, err := os.Stat(assetsDir)
	if os.IsNotExist(err) {
		fmt.Fprintf(logw, "INFO: 资源目录不存在，跳过拷贝: %s\n", displayPath)
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("资源路径不是目录: %s", displayPath)
	}

	fmt.Fprintf(logw, ">> 拷贝平台资源 %s…\n", displayPath)
	return filepath.WalkDir(assetsDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(assetsDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if filepath.Base(path) == ".DS_Store" {
			return nil
		}
		target := filepath.Join(outDir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if fi.Mode()&0o111 != 0 {
			mode = 0o755
		}
		if err := copyFile(path, target, mode); err != nil {
			return err
		}
		writeOutputPath(logw, root, target)
		return nil
	})
}

func printOutputPath(root, outPath string) {
	writeOutputPath(os.Stdout, root, outPath)
}

func writeOutputPath(w io.Writer, root, outPath string) {
	if rel, err := filepath.Rel(root, outPath); err == nil {
		fmt.Fprintln(w, ">>", filepath.ToSlash(rel))
	} else {
		fmt.Fprintln(w, ">>", outPath)
	}
}

func resolveBuildIdentity(described string, describedOK bool, short string) (version, commit string) {
	described = strings.TrimSpace(described)
	short = strings.TrimSpace(short)
	if !describedOK || described == "" {
		return defaultVersion, defaultCommit
	}
	if short == "" {
		return described, defaultCommit
	}
	return described, short
}

func readBuildIdentity(dir string) (version, commit string) {
	described, err := gitOutput(dir, "describe", "--tags", "--always", "--dirty")
	if err != nil {
		return resolveBuildIdentity("", false, "")
	}
	short, err := gitOutput(dir, "rev-parse", "--short", "HEAD")
	if err != nil {
		return resolveBuildIdentity(described, true, "")
	}
	return resolveBuildIdentity(described, true, short)
}

func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
