# 编译指南

## 使用容器编译

推荐的方式，支持 [podman]（推荐）与 [docker w/ BuildKit][docker]（macOS 上推荐使用 [Colima](https://github.com/abiosoft/colima)，其他容器运行时请自行选择）。

[podman]: https://podman.io/
[docker]: https://docs.docker.com/build/buildkit/

使用 `docker` 时将下方的 `podman` 修改为 `docker` 即可。

```sh
podman build -f containers/win64.Dockerfile --output type=local,dest=dist .
```

编译时提供当前构建哈希：

```sh
podman build \
  -f containers/win64.Dockerfile \
  --build-arg COMMIT="$(git rev-parse --short HEAD)" \
  --output type=local,dest=dist .
```

在 Debian 容器内完成 Windows 交叉编译，产物写出到 `dist/qmpc-mmkv-cli.exe`。

### macOS 交叉编译（基于 `zig cc`）

```sh
podman build -f containers/darwin.Dockerfile --output type=local,dest=dist/macos .
```

产物写出到 `dist/macos/qmpc-mmkv-cli`（包含 `arm64` 与 `x86_64` 的 Universal Binary）。

## macOS 平台构建

### 本机构建

需先安装 Xcode Command Line Tools（提供 `clang`）、`meson` 与 `ninja`，参考开发指南的[安装依赖](./developing.md#安装依赖)区。

```sh
meson setup build-macos --buildtype=release
meson compile -C build-macos
```

产物位于 `build-macos/qmpc-mmkv-cli/qmpc-mmkv-cli`（架构与当前 Mac 一致，即 `arm64` 或 `x86_64`）。

### 跨架构构建与 Universal Binary

需构建另一种架构或 Universal Binary 时，可安装 `zig` 并按下方[跨平台构建 macOS（基于 Zig）](#跨平台构建-macos基于-zig)分别编译 `arm64` 与 `x86_64`，然后在 macOS 上使用 `lipo` 合并：

```sh
lipo -create -output qmpc-mmkv-cli \
  build-macos-arm64/qmpc-mmkv-cli/qmpc-mmkv-cli \
  build-macos-x86_64/qmpc-mmkv-cli/qmpc-mmkv-cli
```

### 交叉编译 Windows 产物（MinGW-w64）

通过 Homebrew 安装 `mingw-w64`（`brew install mingw-w64`，详见[安装依赖](./developing.md#安装依赖)）。由于 `toolchains/mingw-w64.ini` 默认 `toolchain_bin = '/usr/bin'`，而 Homebrew 默认安装路径为 `/opt/homebrew/bin`（Apple Silicon）或 `/usr/local/bin`（Intel），需复制 `toolchains/local.ini.example` 为 `toolchains/local.ini` 并指定目录：

```ini
[constants]
toolchain_bin = '/opt/homebrew/bin' # Intel Mac 为 '/usr/local/bin'
```

配置并编译：

```sh
meson setup build-win \
  --cross-file toolchains/mingw-w64.ini \
  --cross-file toolchains/local.ini \
  --buildtype=release
meson compile -C build-win
```

产物为 `build-win/qmpc-mmkv-cli/qmpc-mmkv-cli.exe`。

## Linux 下交叉编译 Windows（MinGW-w64）

需要提前安装有 Meson 与 MinGW-w64，参考开发指南的[安装依赖](./developing.md#安装依赖)区。

```sh
meson setup build-win --cross-file toolchains/mingw-w64.ini --buildtype=release
meson compile -C build-win
```

### 自定义工具链目录

复制 `toolchains/local.ini.example` 为 `toolchains/local.ini`，然后修改 `toolchain_bin` 指向的目录。

重新编译：

```sh
meson setup build-custom \
  --cross-file toolchains/mingw-w64.ini \
  --cross-file toolchains/local.ini \
  --buildtype=release
meson compile -C build-custom
```

### 静态 / 动态库

```sh
meson setup builddir --cross-file toolchains/mingw-w64.ini   # 默认 static
meson configure builddir -Ddefault_library=shared            # 或 both
meson compile -C builddir
```

动态构建时，请将 `libqmpc` 及依赖 DLL（构建目录下 `libqmpc/`、`subprojects/STC-*/` 等）与 EXE 同目录。

旧构建目录若残留过期的子项目选项，可新建目录避免干扰。

## 跨平台构建 macOS（基于 Zig）

适用于 Linux 与 macOS 环境，只需安装 `zig` 并确保其在 `PATH` 中（无需 Xcode / macOS SDK），然后指定对应的 cross-file：

```sh
# Apple Silicon (arm64)
meson setup build-macos-arm64 --cross-file toolchains/macos-arm64.ini --buildtype=release
meson compile -C build-macos-arm64

# Intel (x86_64)
meson setup build-macos-x86_64 --cross-file toolchains/macos-x86_64.ini --buildtype=release
meson compile -C build-macos-x86_64
```

如需合并为 Universal Binary，可在 macOS 上使用 `lipo`，或在 Linux 上使用 `llvm-lipo`（与 `containers/darwin.Dockerfile` 一致）。

## 运行

产物用法见仓库根目录 [README · 使用指南](../README.md#使用指南)。
