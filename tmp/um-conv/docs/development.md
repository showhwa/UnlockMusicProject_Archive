# 开发与构建指南

## 技术栈

- **后端**：Go 1.26 + [Wails v3](https://v3.wails.io/)（`v3.1.0`），配合 `go-toml/v2`、`json-patch/v5`、`ncruces/go-sqlite3`（纯 Go/WASM SQLite，用于读取酷狗与 QQ 音乐密钥数据库）与 `unlock-music/go-mmkv`（用于解析酷狗 Android MMKV 密钥数据）。
- **前端**：React 19 + Fluent UI v9 + Zustand 5 + Vite 8 + TypeScript 5.9 + Vitest 5（生产构建 `vite build` 跳过 `tsc`，类型检查需运行 `npm run typecheck`）。
- **转换与解密**：外部 `ffmpeg`（通过 `-progress pipe:1` 上报转码进度）、`um_cli_rs`、`qmpc-mmkv-cli`，以及可选的 `adb`（从已 root 的 Android 设备读取密钥）。

## 环境依赖

- **Go**：`1.26+`（参见 [`go.mod`](../go.mod)）。
- **Node.js**：版本以 [`frontend/.node-version`](../frontend/.node-version)（当前 `v26.13.0`）为准，推荐使用 `fnm` 管理版本；包管理器仅使用 `npm` 并保留 [`frontend/package-lock.json`](../frontend/package-lock.json)。
- **just**：项目任务编排工具（<https://github.com/casey/just#installation>，Windows 示例：`winget install Casey.Just`）。
- **wails3 CLI**：

  ```bash
  go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
  export PATH="$(go env GOPATH)/bin:$PATH"
  ```

  安装完成后可执行 `wails3 doctor` 验证本机 Wails 环境。
- **平台开发依赖**：
  - **Windows**：[WebView2](https://developer.microsoft.com/microsoft-edge/webview2/)（Windows 10/11 通常已自带）。
  - **Arch Linux**：Wails v3 默认依赖 GTK4 + WebKitGTK 6.0：

    ```bash
    sudo pacman -S --needed base-devel gtk4 webkitgtk-6.0
    ```

- **可选工具**：
  - 本地运行调试及依赖真实命令的测试需要 `ffmpeg`（以及按需准备 `um_cli_rs`、`qmpc-mmkv-cli`、`adb`）。
  - 仅在执行 `just icons` 重新生成应用图标时需要 ImageMagick（`magick`）。

## 初始化项目

`build/` 与 `frontend/bindings/` 均**不入库**（见 [`.gitignore`](../.gitignore)）。克隆仓库后，在执行 `wails3 build` 或 `wails3 task` 前必须先初始化依赖并生成 `build/` 脚手架：

```bash
just tidy
just frontend-deps
just bootstrap
# 强制重建 build/：just force=true bootstrap
```

[`scripts/bootstrap/main.go`](../scripts/bootstrap/main.go) 会调用 `wails3 generate build-assets` 生成 `build/`（若仓库根目录存在 `build.toml`，则会从中读取覆盖默认产品元信息的配置），并同步将 `app/assets/icon.{png,svg}` 写入 `build/appicon.png` 与 `build/appicon.icon`、生成平台图标及 macOS 访达本地化显示名称（`音乐解锁`，回退 `um-conv`）。

## 本地开发与绑定生成

```bash
just dev          # 自动执行 bootstrap 和 frontend-deps，再启动 wails3 task dev
```

开发模式默认使用 Vite 端口 `9245`（可通过环境变量 `WAILS_VITE_PORT` 覆盖，参见 [`Taskfile.yml`](../Taskfile.yml) 与 [`frontend/vite.config.ts`](../frontend/vite.config.ts)）。

当 Go 协议或服务签名变更稳定后，在仓库根目录重新生成 TypeScript 绑定：

```bash
just binding
# 等价于：wails3 generate bindings -clean=true -time-type=Date -ts ./...
```

如需一次性安装前端依赖、构建前端产物并刷新绑定，可执行：

```bash
just frontend
```

## 测试、类型检查与格式化

- **Go**：

  ```bash
  go test ./...
  gofmt -w <changed-go-files...>
  go vet ./...
  ```

  修改 Windows `HideConsoleWindow` / `SysProcAttr` 时，可在非 Windows 上交叉编译验证：

  ```bash
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go test -c -o /tmp/um-conv-utils-windows.test ./app/utils
  ```

  子进程空闲优先级只能在 Windows 上手动确认（任务管理器或 `Get-Process … | Select-Object PriorityClass`）。

- **前端**（在 `frontend/` 下运行，确保 Node 版本匹配 `.node-version`）：

  ```bash
  cd frontend
  npm run typecheck
  npm test
  npm run build
  npm run format:check
  # 仅格式化改动文件：
  npm exec -- prettier --write <changed-files...>
  ```

## 构建与打包

### 本机构建

```bash
just build        # 内部先执行 bootstrap，再调用 wails3 build
```

[`Taskfile.yml`](../Taskfile.yml) 中的 `prepare:icon` 会调用 [`scripts/prepare-icon/main.go`](../scripts/prepare-icon/main.go) 将 `app/assets/icon.png` 与 `app/assets/icon.svg` 写入 `build/appicon.png` 和 `build/appicon.icon`。

如需从 `app/assets/icon.svg` 重新生成 `icon.png` 与 `icon.ico`：

```bash
just icons
```

### 发布用跨平台构建（无 CGO）

[`scripts/build-prod/main.go`](../scripts/build-prod/main.go) 统一负责各平台生产构建（均以 `CGO_ENABLED=0` 交叉编译，不打包压缩包），支持 `-os`（`windows` / `win64`、`darwin`、`linux`）、`-arch` 与 `-o`（指定输出目录，默认 `dist`）：

```bash
# Windows (amd64) → dist/um-conv.exe
just build-prod-win64

# macOS (universal2: arm64 + amd64) → dist/um-conv.app + dist/使用说明.txt
just build-prod-darwin
# 指定架构（universal / arm64 / amd64）：
just arch=arm64 build-prod-darwin
# 指定输出目录：
just out=dist/darwin build-prod-darwin

# Linux (amd64 / arm64) → dist/linux/um-conv
go run ./scripts/build-prod -os=linux -arch=amd64 -o dist/linux
```

各目标平台的构建行为如下：

1. **前置生成**：若目标平台所需的 `build/` 脚手架缺失，自动执行 `go run ./scripts/bootstrap -force`（已存在且目标为 `darwin` 时仅刷新应用图标）；随后以 `CGO_ENABLED=0` 配合 `-f "-tags=purego"` 运行 `wails3 generate bindings -clean=true -time-type=Date -ts ./...`，并构建前端产物（`frontend/dist`）。
2. **Windows**（`-tags production`）：使用 `wails3 generate syso` 结合 `app/assets/icon.ico`、`build/windows/wails.exe.manifest` 与 `build/windows/info.json` 在仓库根目录生成临时 `.syso` 文件（编译后自动清理），并以 `CGO_ENABLED=0`、`-trimpath -buildvcs=false -ldflags="-w -s -H windowsgui -X main.AppVersion=… -X main.AppCommit=…"` 编译输出 `um-conv.exe`。
3. **macOS**（`-tags production,purego`）：分别交叉编译 `amd64` 与 `arm64` 并通过 `wails3 tool lipo` 合并为通用二进制（或单架构编译），组装 `um-conv.app`，并使用 `wails3 tool sign --identity -` 进行 ad-hoc 签名。
4. **Linux**（`-tags production,purego`）：直接以 `CGO_ENABLED=0` 编译纯 Go 可执行文件 `um-conv`。
5. **平台附加资源（`scripts/build-prod/assets/<system>`）**：构建完成后，若存在 `scripts/build-prod/assets/<system>`（例如 [`scripts/build-prod/assets/darwin/使用说明.txt`](../scripts/build-prod/assets/darwin/使用说明.txt)），将其内容递归拷贝至输出目录；若不存在则打印 `INFO` 日志并跳过。

`-frontend-only` 只生成 TypeScript bindings 并构建前端（`frontend/dist`），与目标平台无关，会忽略 `-os` / `-arch` / `-o`；`-skip-frontend` 跳过前端步骤，直接使用已有的 `frontend/dist`（缺失时报错），不再需要 `npm`。两者互斥，都不带时行为不变（本地开发照常使用）。

CI（[`.gitea/workflows/build.yaml`](../.gitea/workflows/build.yaml)）分为两步：`build-frontend` 作业只执行一次：准备并缓存以 `CGO_ENABLED=0` 编译并用 `-trimpath -ldflags="-s -w"` 去除调试信息的 `wails3` CLI、下载 Go 模块，运行 `go run ./scripts/build-prod -frontend-only`，把 `frontend/dist` 作为 `frontend-dist` 产物上传；随后 `build-app` 矩阵作业（`windows`、`darwin`）恢复 `wails3` 缓存、下载 Go 模块，下载 `frontend-dist`，各自缓存本平台的 Go 编译缓存，并以 `-skip-frontend` 调用 `scripts/build-prod` 构建 `win64` 与 `darwin`。打包前将产物目录与文件时间戳统一设为当前 commit 时间（`touch -h -d`）：Windows 产物打包为可复现 `.zip`（`zip -9Xoy`），macOS 产物打包为可复现 `.tar.gz`（POSIX pax 格式，文件按名称排序、uid/gid 归零、仅保留 mtime、`gzip -9n`）。

`just build-prod-*` 与 `scripts/build-prod` 均通过 `git describe --tags --always --dirty` 和 `git rev-parse --short HEAD` 获取版本与提交号：

- 当前提交正好是 `v1.0.0`、短哈希是 `abcdef1` 时，写入 `v1.0.0` 与 `abcdef1`。
- 比某个 tag 超前若干提交时，写入诸如 `v1.0.0-3-gabcdef1` 与短哈希；仓库尚无任何 tag 时，版本回退为短哈希。
- 工作区相对 HEAD 有已跟踪文件改动时，版本追加 `-dirty` 后缀（例如 `v1.0.0-dirty`），提交号仍是短哈希。未跟踪文件不算 dirty。
- 不是 git 仓库或找不到 git 时，回退写入 `v0.0.0` 与 `custom`。

生产构建会同步系统版本信息。例如，`v1.2.3-alpha` 对应 macOS 的 `1.2.3` 和 Windows 的四段数字版本 `1.2.3.0`，Windows 文件和产品版本的文本字段保留 `1.2.3-alpha`。无法提取三段数字时，数字版本回退到全零。

`just dev` 与 `just build` 不查 git，沿用 [`main.go`](../main.go) 里的默认值 `v0.0.0` / `custom`。自定义 Go 构建仍可通过 `-ldflags` 覆盖：

- `-X main.AppVersion=<version>`
- `-X main.AppCommit=<commit>`

## 常用命令速查

```bash
just tidy                   # 整理 Go 模块依赖
just frontend-deps          # 按需安装前端依赖（不存在 node_modules 时执行 fnm use && npm ci）
just bootstrap              # 生成 build/ 脚手架（force=true 可强制重建）
just binding                # 重新生成 frontend/bindings/
just frontend               # 安装前端依赖、构建前端并刷新 bindings
just dev                    # 启动开发环境
just build                  # 当前平台本机构建
just icons                  # 从 icon.svg 重新生成 icon.png 与 icon.ico
just build-prod-win64       # 交叉编译 Windows amd64 可执行文件到 dist/
just build-prod-darwin      # 编译 macOS universal2 应用包与使用说明到 dist/
```
