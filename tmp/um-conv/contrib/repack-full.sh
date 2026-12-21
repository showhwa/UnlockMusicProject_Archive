#!/bin/bash
set -euo pipefail

qmpc_mmkv_ver="latest"
lib_um_crypto_rust_ver="latest"
um_conv_ver="latest"
ffmpeg_ver="latest"
cache_dir=".cache"
output_dir="dist/repack-full"

# default versions
qmpc_mmkv_ver=v1.0.6
lib_um_crypto_rust_ver=v0.1.14
ffmpeg_ver=8.1.3-2
um_conv_ver=v0.0.6

# Create a repack of all variants, including the full set of cli tools.
while getopts "c:q:r:u:f:o:" flag; do
  case "$flag" in
  c) cache_dir="$OPTARG" ;;
  q) qmpc_mmkv_ver="$OPTARG" ;;
  r) lib_um_crypto_rust_ver="$OPTARG" ;;
  u) um_conv_ver="$OPTARG" ;;
  f) ffmpeg_ver="$OPTARG" ;;
  o) output_dir="$OPTARG" ;;
  \?) echo "Invalid option: -$OPTARG" ;;
  esac
done

#### Check command
for cmd in bsdtar curl pv rcodesign zip xz jq lipo; do
  err=0
  if ! command -v "$cmd" &>/dev/null; then
    echo "Error: $cmd is not installed. Please install it and try again."
    err=1
  fi
  if [[ "$err" -ne 0 ]]; then
    echo "Error: Please install missing commands and try again."
    exit 1
  fi
done

####

cache_download() {
  local url="$1"
  local target_file="$2"

  mkdir -p "$(dirname "$target_file")"

  if [[ ! -f "$target_file" ]]; then
    curl -fLo "${target_file}.download" "$url" &&
      mv "${target_file}.download" "$target_file"
  fi
}

resolve_latest() {
  local baseurl="$1"
  local repo="$2"
  curl -fsL "${baseurl}/repos/${repo}/releases?limit=1&per_page=1" | jq -r '.[0].tag_name'
}

resolve_latest_um() {
  resolve_latest "https://git.um-react.app/api/v1" "$1"
}

resolve_latest_github() {
  resolve_latest "https://api.github.com" "$1"
}

[[ "$qmpc_mmkv_ver" = "latest" ]] &&
  qmpc_mmkv_ver="$(resolve_latest_um "um/qmpc-mmkv")"
[[ "$lib_um_crypto_rust_ver" = "latest" ]] &&
  lib_um_crypto_rust_ver="$(resolve_latest_um "um/lib_um_crypto_rust")"
[[ "$ffmpeg_ver" = "latest" ]] &&
  ffmpeg_ver="$(resolve_latest_github "jellyfin/jellyfin-ffmpeg" | sed 's/^v//')"
[[ "$um_conv_ver" = "latest" ]] &&
  um_conv_ver="$(resolve_latest_um "um/um-conv")"
release_dir="${output_dir}/um-conv-${um_conv_ver}"

echo "qmpc_mmkv_ver: $qmpc_mmkv_ver"
echo "lib_um_crypto_rust_ver: $lib_um_crypto_rust_ver"
echo "ffmpeg_ver: $ffmpeg_ver"
echo "um_conv_ver: $um_conv_ver"
echo "release_dir: $release_dir"

rm -rf "${release_dir}"
mkdir -p "${release_dir}"

#### Cache downloads

# qmpc-mmkv-cli
cache_download "https://git.um-react.app/um/qmpc-mmkv/releases/download/${qmpc_mmkv_ver}/qmpc-mmkv-cli-win64.zip" "${cache_dir}/qmpc-mmkv-cli-win64-${qmpc_mmkv_ver}.zip"
cache_download "https://git.um-react.app/um/qmpc-mmkv/releases/download/${qmpc_mmkv_ver}/qmpc-mmkv-cli-darwin.tar.gz" "${cache_dir}/qmpc-mmkv-cli-darwin-${qmpc_mmkv_ver}.tar.gz"

# um_cli_rs
cache_download "https://git.um-react.app/um/lib_um_crypto_rust/releases/download/${lib_um_crypto_rust_ver}/um_cli_rs-darwin.tar.gz" "${cache_dir}/um_cli_rs-darwin-${lib_um_crypto_rust_ver}.tar.gz"
cache_download "https://git.um-react.app/um/lib_um_crypto_rust/releases/download/${lib_um_crypto_rust_ver}/um_cli_rs-win32.zip" "${cache_dir}/um_cli_rs-win32-${lib_um_crypto_rust_ver}.zip"

# ffmpeg
cache_download "https://github.com/jellyfin/jellyfin-ffmpeg/releases/download/v${ffmpeg_ver}/jellyfin-ffmpeg_${ffmpeg_ver}_portable_win64-clang-gpl.zip" "${cache_dir}/jellyfin-ffmpeg_${ffmpeg_ver}_win64.zip"
cache_download "https://github.com/jellyfin/jellyfin-ffmpeg/releases/download/v${ffmpeg_ver}/jellyfin-ffmpeg_${ffmpeg_ver}_portable_mac64-gpl.tar.xz" "${cache_dir}/jellyfin-ffmpeg_${ffmpeg_ver}_mac64.tar.xz"
cache_download "https://github.com/jellyfin/jellyfin-ffmpeg/releases/download/v${ffmpeg_ver}/jellyfin-ffmpeg_${ffmpeg_ver}_portable_macarm64-gpl.tar.xz" "${cache_dir}/jellyfin-ffmpeg_${ffmpeg_ver}_macarm64.tar.xz"

# adb
cache_download "https://dl.google.com/android/repository/platform-tools-latest-windows.zip" "${cache_dir}/adb-tools-win32.zip"
cache_download "https://dl.google.com/android/repository/platform-tools-latest-darwin.zip" "${cache_dir}/adb-tools-darwin.zip"

# um_conv
cache_download "https://git.um-react.app/um/um-conv/releases/download/${um_conv_ver}/um-conv-windows-amd64.zip" "${cache_dir}/um-conv-windows-amd64-${um_conv_ver}.zip"
cache_download "https://git.um-react.app/um/um-conv/releases/download/${um_conv_ver}/um-conv-darwin-universal2.tar.gz" "${cache_dir}/um-conv-darwin-universal2-${um_conv_ver}.tar.gz"

rm -rf "${cache_dir}/build"

fix_file_time() {
  find . -exec touch -h -d "1980-01-01T12:01:00Z" {} +
}

get_cwd_files() {
  find . -mindepth 1 -exec bash -c 'for path do echo "${path#./}"; done' bash {} + | sort
}

get_cwd_files_zero() {
  find . -mindepth 1 -exec bash -c 'for path do printf "%s\000" "${path#./}"; done' bash {} + | sort -z
}

#### Unpack files
repack_win64() {
  ### Win64 build
  local BUILD_WIN64="${cache_dir}/build/um-conv-${um_conv_ver}-win64"
  local BUILD_WIN64_BIN="${BUILD_WIN64}/bin"
  mkdir -p "$BUILD_WIN64_BIN"
  ## Unpack app
  bsdtar -xvf "${cache_dir}/um-conv-windows-amd64-${um_conv_ver}.zip" -C "${BUILD_WIN64}"
  ## Unpack ffmpeg
  bsdtar -xvf "${cache_dir}/jellyfin-ffmpeg_${ffmpeg_ver}_win64.zip" -C "${BUILD_WIN64_BIN}" ffmpeg.exe
  ## Unpack qmpc-mmkv-cli
  bsdtar -xvf "${cache_dir}/qmpc-mmkv-cli-win64-${qmpc_mmkv_ver}.zip" -C "${BUILD_WIN64_BIN}"
  mv "${BUILD_WIN64_BIN}/credits.txt" "${BUILD_WIN64_BIN}/qmpc-mmkv-cli.credits.txt"
  mv "${BUILD_WIN64_BIN}/LICENSE.txt" "${BUILD_WIN64_BIN}/qmpc-mmkv-cli.LICENSE.txt"
  ## Unpack um_cli_rs
  bsdtar -xvf "${cache_dir}/um_cli_rs-win32-${lib_um_crypto_rust_ver}.zip" -C "${BUILD_WIN64_BIN}"
  mv "${BUILD_WIN64_BIN}/LICENSE_MIT" "${BUILD_WIN64_BIN}/um_cli_rs.LICENSE_MIT.txt"
  mv "${BUILD_WIN64_BIN}/LICENSE_APACHE" "${BUILD_WIN64_BIN}/um_cli_rs.LICENSE_APACHE.txt"
  ## Unpack adb
  bsdtar -xvf "${cache_dir}/adb-tools-win32.zip" --strip-components 1 -C "${BUILD_WIN64_BIN}" platform-tools/{adb.exe,AdbWinApi.dll,NOTICE.txt}
  mv "${BUILD_WIN64_BIN}/NOTICE.txt" "${BUILD_WIN64_BIN}/android-platform-tools.NOTICE.txt"
  ### Pack to full archive.
  (
    cd "${BUILD_WIN64}"
    fix_file_time
    export TZ=UTC
    export LC_ALL=C.UTF-8
    get_cwd_files | zip -9Xoyq - -@
  ) | pv >"${release_dir}/um-conv-windows-amd64-${um_conv_ver}-full.zip"
  cp "${cache_dir}/um-conv-windows-amd64-${um_conv_ver}.zip" "${release_dir}/"
  (cd "${release_dir}" && sha256sum "um-conv-windows-amd64-${um_conv_ver}"*) >>"${release_dir}/um-conv-${um_conv_ver}.sha256sum"
}

repack_darwin() {
  ### Darwin build
  local BUILD_DARWIN="${cache_dir}/build/um-conv-${um_conv_ver}-darwin"
  local BUILD_DARWIN_APP="${BUILD_DARWIN}/um-conv.app"
  local BUILD_DARWIN_BIN="${BUILD_DARWIN_APP}/Contents/Helpers"
  local BUILD_DARWIN_LIC="${BUILD_DARWIN_APP}/Contents/Resources/Licenses"

  mkdir -p "${cache_dir}/build/um-conv-${um_conv_ver}-darwin"
  ## Unpack app
  bsdtar -xvf "${cache_dir}/um-conv-darwin-universal2-${um_conv_ver}.tar.gz" -C "${cache_dir}/build/um-conv-${um_conv_ver}-darwin"
  if [[ -d "${cache_dir}/build/um-conv-${um_conv_ver}-darwin/um-conv-darwin-universal2" ]]; then
    mv "${cache_dir}/build/um-conv-${um_conv_ver}-darwin" "${cache_dir}/build/um-conv-${um_conv_ver}-darwin-old"
    mv "${cache_dir}/build/um-conv-${um_conv_ver}-darwin-old/um-conv-darwin-universal2" "${cache_dir}/build/um-conv-${um_conv_ver}-darwin"
    rmdir "${cache_dir}/build/um-conv-${um_conv_ver}-darwin-old"
  fi

  mkdir -p "${BUILD_DARWIN_BIN}" "${BUILD_DARWIN_LIC}"
  ## Unpack ffmpeg & merge via lipo
  bsdtar -xvf "${cache_dir}/jellyfin-ffmpeg_${ffmpeg_ver}_mac64.tar.xz" -C "${BUILD_DARWIN_BIN}" "ffmpeg"
  mv "${BUILD_DARWIN_BIN}/ffmpeg" "${BUILD_DARWIN_BIN}/ffmpeg-x86"
  bsdtar -xvf "${cache_dir}/jellyfin-ffmpeg_${ffmpeg_ver}_macarm64.tar.xz" -C "${BUILD_DARWIN_BIN}" "ffmpeg"
  mv "${BUILD_DARWIN_BIN}/ffmpeg" "${BUILD_DARWIN_BIN}/ffmpeg-aarch64"
  lipo -create "${BUILD_DARWIN_BIN}/ffmpeg-x86" "${BUILD_DARWIN_BIN}/ffmpeg-aarch64" -output "${BUILD_DARWIN_BIN}/ffmpeg"
  rm "${BUILD_DARWIN_BIN}/ffmpeg-x86" "${BUILD_DARWIN_BIN}/ffmpeg-aarch64"
  ## Unpack qmpc-mmkv-cli
  bsdtar -xvf "${cache_dir}/qmpc-mmkv-cli-darwin-${qmpc_mmkv_ver}.tar.gz" -C "${BUILD_DARWIN_BIN}"
  mv "${BUILD_DARWIN_BIN}/credits.txt" "${BUILD_DARWIN_LIC}/qmpc-mmkv-cli.credits.txt"
  mv "${BUILD_DARWIN_BIN}/LICENSE.txt" "${BUILD_DARWIN_LIC}/qmpc-mmkv-cli.LICENSE.txt"
  ## Unpack um_cli_rs
  bsdtar -xvf "${cache_dir}/um_cli_rs-darwin-${lib_um_crypto_rust_ver}.tar.gz" -C "${BUILD_DARWIN_BIN}"
  mv "${BUILD_DARWIN_BIN}/LICENSE_MIT" "${BUILD_DARWIN_LIC}/um_cli_rs.LICENSE_MIT.txt"
  mv "${BUILD_DARWIN_BIN}/LICENSE_APACHE" "${BUILD_DARWIN_LIC}/um_cli_rs.LICENSE_APACHE.txt"
  ## Unpack adb
  bsdtar -xvf "${cache_dir}/adb-tools-darwin.zip" --strip-components 1 -C "${BUILD_DARWIN_BIN}" platform-tools/{adb,NOTICE.txt}
  mv "${BUILD_DARWIN_BIN}/NOTICE.txt" "${BUILD_DARWIN_LIC}/android-platform-tools.NOTICE.txt"

  ### Pack to full archive.
  rcodesign sign "${BUILD_DARWIN_APP}"
  (
    cd "${BUILD_DARWIN}"
    fix_file_time
    export TZ=UTC
    export LC_ALL=C.UTF-8
    unset TAR_OPTIONS XZ_OPT XZ_DEFAULTS

    get_cwd_files_zero |
      bsdtar \
        --uid=0 \
        --gid=0 \
        --numeric-owner \
        --no-xattrs \
        --no-recursion \
        --no-mac-metadata \
        --no-acls \
        --no-fflags \
        --null \
        -T - \
        -cf - |
      xz -9 -T1 --no-adjust -c
  ) | pv >"${release_dir}/um-conv-darwin-universal2-${um_conv_ver}-full.tar.xz"
  cp "${cache_dir}/um-conv-darwin-universal2-${um_conv_ver}.tar.gz" "${release_dir}/"
  (cd "${release_dir}" && sha256sum "um-conv-darwin-universal2-${um_conv_ver}."*) >>"${release_dir}/um-conv-${um_conv_ver}.sha256sum"
}

#### Do repack
repack_win64
repack_darwin
