FROM debian:trixie-slim AS toolchain
ARG TARGETARCH
ARG ZIG_VERSION=0.17.1
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
       meson ninja-build ca-certificates patch git-core curl xz-utils llvm \
    && rm -rf /var/lib/apt/lists/* \
    && arch="${TARGETARCH:-$(dpkg --print-architecture)}" \
    && case "$arch" in \
         amd64) \
           ZIG_ARCH="x86_64-linux"; \
           ZIG_SHA256="3581863e3cbcfd0fce0efc682ce7e9e93da96668a977791d356a26d2a7e9b17a" ;; \
         arm64) \
           ZIG_ARCH="aarch64-linux"; \
           ZIG_SHA256="a1546d5646eb184437918d6635ca6b762a0e889eac09cef720ee7a1ed3fe7795" ;; \
         *) echo "Unsupported architecture: $arch" >&2; exit 1 ;; \
       esac \
    && curl -fsSL "https://ziglang.org/download/${ZIG_VERSION}/zig-${ZIG_ARCH}-${ZIG_VERSION}.tar.xz" -o /tmp/zig.tar.xz \
    && echo "${ZIG_SHA256}  /tmp/zig.tar.xz" | sha256sum -c - \
    && mkdir -p /opt/zig \
    && tar -xJf /tmp/zig.tar.xz -C /opt/zig --strip-components=1 \
    && rm -f /tmp/zig.tar.xz
ENV PATH="/opt/zig:${PATH}" \
    ZIG_GLOBAL_CACHE_DIR=/tmp/zig-cache
WORKDIR /src

FROM toolchain AS build
ARG COMMIT=dev
COPY . .
RUN meson setup build-macos-arm64 --cross-file toolchains/macos-arm64.ini \
       -Dbuildtype=release -Doptimization=2 \
       -Dstrip=true -Dwerror=true -Ddefault_library=static \
       -Dcommit="$COMMIT" \
    && meson compile -C build-macos-arm64 \
    && meson setup build-macos-x86_64 --cross-file toolchains/macos-x86_64.ini \
       -Dbuildtype=release -Doptimization=2 \
       -Dstrip=true -Dwerror=true -Ddefault_library=static \
       -Dcommit="$COMMIT" \
    && meson compile -C build-macos-x86_64 \
    && mkdir /out \
    && LIPO=$(command -v llvm-lipo || command -v llvm-lipo-19) \
    && "$LIPO" -create -output /out/qmpc-mmkv-cli \
       build-macos-arm64/qmpc-mmkv-cli/qmpc-mmkv-cli \
       build-macos-x86_64/qmpc-mmkv-cli/qmpc-mmkv-cli

FROM scratch AS artifacts
COPY --from=build /out/ /
