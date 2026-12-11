# syntax=docker/dockerfile:1
#
# 基于官方 ghcr.io/rust-cross/cargo-xwin 镜像在 Linux 上交叉编译
# um_cli_rs 的 Windows x86_64（x86_64-pc-windows-msvc）二进制。
# 该镜像已预装 Rust、Clang、LLD、cargo-xwin 及 x86_64-pc-windows-msvc
# 目标工具链，构建时通过 BuildKit 缓存挂载复用 Microsoft CRT 与 Windows SDK。
#
# 编译时静态链接 CRT（+crt-static）并忽略缺失 PDB 的警告（/IGNORE:4099）。
#
#   docker buildx build \
#     -f containers/win32.Dockerfile \
#     --target artifacts \
#     --output type=local,dest=dist \
#     .

ARG XWIN_IMAGE=ghcr.io/rust-cross/cargo-xwin:0.24

# ---------- 编译 ----------
FROM ${XWIN_IMAGE} AS build

ENV XWIN_ARCH=x86_64
ENV XWIN_CACHE_DIR=/root/.cache/cargo-xwin
ENV RUSTFLAGS="-C target-feature=+crt-static -C link-arg=/IGNORE:4099"
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,target=/root/.cache/cargo-xwin \
    --mount=type=cache,target=/src/target \
    cargo xwin build --release --locked \
      --target x86_64-pc-windows-msvc \
      -p um_cli \
 && mkdir -p /dist \
 && cp target/x86_64-pc-windows-msvc/release/um_cli_rs.exe /dist/um_cli_rs.exe

# ---------- 导出层 ----------
FROM scratch AS artifacts
COPY --from=build /dist/ /
