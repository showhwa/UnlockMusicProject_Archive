# syntax=docker/dockerfile:1
#
# 基于官方 ghcr.io/rust-cross/cargo-zigbuild 镜像在 Linux 上交叉编译
# um_cli_rs 的 macOS universal2（x86_64 + arm64）二进制。
# 该镜像已预装 Rust、Zig、cargo-zigbuild、macOS SDK 及
# x86_64-apple-darwin / aarch64-apple-darwin 目标工具链。
#
# arm64 切片由 Zig 链接器自带 ad-hoc 签名；x86_64 切片 Zig 不签名，
# 因此链接时预留 headerpad，再用 rcodesign 对整个 universal 文件做 ad-hoc 签名。
# 最低支持 macOS 11.0，可用 --build-arg MACOSX_DEPLOYMENT_TARGET=xx 调整。
#
#   docker buildx build \
#     -f containers/darwin-universal2.Dockerfile \
#     --target artifacts \
#     --output type=local,dest=dist \
#     .

ARG ZIGBUILD_IMAGE=ghcr.io/rust-cross/cargo-zigbuild:0.24
ARG MACOSX_DEPLOYMENT_TARGET=11.0
ARG APPLE_CODESIGN_VERSION=0.29.0
ARG APPLE_CODESIGN_SHA256=dbe85cedd8ee4217b64e9a0e4c2aef92ab8bcaaa41f20bde99781ff02e600002

# ---------- 工具链 ----------
FROM ${ZIGBUILD_IMAGE} AS toolchain

# rcodesign（apple-codesign）x86_64 musl 静态二进制，固定 sha256
ARG APPLE_CODESIGN_VERSION
ARG APPLE_CODESIGN_SHA256
ADD --checksum=sha256:${APPLE_CODESIGN_SHA256} \
    https://github.com/indygreg/apple-platform-rs/releases/download/apple-codesign%2F${APPLE_CODESIGN_VERSION}/apple-codesign-${APPLE_CODESIGN_VERSION}-x86_64-unknown-linux-musl.tar.gz \
    /tmp/rcodesign.tar.gz
RUN tar -xzf /tmp/rcodesign.tar.gz -C /usr/local/bin --strip-components=1 \
      "apple-codesign-${APPLE_CODESIGN_VERSION}-x86_64-unknown-linux-musl/rcodesign" \
 && rm /tmp/rcodesign.tar.gz \
 && rcodesign --version

# ---------- 编译 ----------
FROM toolchain AS build
ARG MACOSX_DEPLOYMENT_TARGET
ENV MACOSX_DEPLOYMENT_TARGET=${MACOSX_DEPLOYMENT_TARGET}
# Zig 链接器不给 x86_64 切片留签名空间，预留 headerpad 供 rcodesign 写入签名
ENV CARGO_TARGET_X86_64_APPLE_DARWIN_RUSTFLAGS="-C link-arg=-Wl,-headerpad,0x1000"
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,target=/src/target \
    cargo zigbuild --release --locked \
      --target universal2-apple-darwin \
      -p um_cli \
 && mkdir -p /dist \
 && mv target/universal2-apple-darwin/release/um_cli_rs /dist/um_cli_rs \
 && rcodesign sign /dist/um_cli_rs

# ---------- 导出层 ----------
FROM scratch AS artifacts
COPY --from=build /dist/ /
