# 测试

单元测试仅在 `default_library=static`（默认配置）时编译。

## 当前平台测试

在当前平台（Windows、macOS 或 Linux）直接配置、编译并运行单元测试：

```sh
meson setup build -Dwerror=true
meson compile -C build
meson test -C build --print-errorlogs
```

其中 Windows 专属测试（`utils-wstr2utf8`、`utils-utf82wstr`）仅在目标系统为 Windows 时编译运行；其余测试套件（`crypto`、`hwid`、`mmkv`、`utils`、`darwin`、`cli`）在所有平台均会执行。

## 交叉编译测试（Linux / macOS + Wine）

### 环境准备

- **Linux**：通过发行版包管理器安装 `mingw-w64` 与 `wine`。
- **macOS**：通过 Homebrew 安装 `mingw-w64`（`brew install mingw-w64`），并安装 Wine（可从 [WineHQ macOS](https://gitlab.winehq.org/wine/wine/-/wikis/MacOS) 下载安装包，或使用 `brew install --cask --no-quarantine gcenx/wine/wine-crossover`；Apple Silicon Mac 另需安装 Rosetta 2：`softwareupdate --install-rosetta`）。

### 通过 `meson test` 运行全部测试（推荐）

复制 `toolchains/local.ini.example` 为 `toolchains/local.ini`，并在 `[binaries]` 下配置 `exe_wrapper = 'wine'`（若 `wine` 不在 `PATH` 中，可填写可执行文件完整路径）。

Linux 示例（`toolchains/local.ini`；使用系统默认 `/usr/bin` 工具链时可省略 `[constants]`）：

```ini
[binaries]
exe_wrapper = 'wine'
```

macOS 示例（`toolchains/local.ini`，需同时覆盖 Homebrew 的 `toolchain_bin`）：

```ini
[constants]
toolchain_bin = '/opt/homebrew/bin' # Intel Mac 为 '/usr/local/bin'

[binaries]
exe_wrapper = 'wine'
```

配置并运行全部测试（Windows 专属测试也会一并在 Wine 下执行）：

```sh
meson setup build-win \
  --cross-file toolchains/mingw-w64.ini \
  --cross-file toolchains/local.ini \
  -Dwerror=true
meson compile -C build-win
WINEDEBUG=-all meson test -C build-win --print-errorlogs
```

### 手动运行单个测试程序

在 Linux 或 macOS 上也可以直接用 `wine` 执行交叉编译出的单个测试：

```sh
wine build-win/libqmpc/tests/crypto-test.exe
wine build-win/libqmpc/tests/crypto-test.exe hashes
```
