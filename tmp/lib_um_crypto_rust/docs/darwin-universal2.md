# 构建 macOS universal 版 CLI

利用 Docker buildx + cargo-zigbuild（Zig 作为链接器）交叉编译，产出 x86_64 + arm64 的 universal2 二进制。

## 构建

在仓库根目录执行：

```sh
docker buildx build \
  -f containers/darwin-universal2.Dockerfile \
  --target artifacts \
  --output type=local,dest=dist \
  .
```

产物为 `dist/um_cli_rs`。

构建脚本位于 [`containers/darwin-universal2.Dockerfile`](../containers/darwin-universal2.Dockerfile)，CI 见 [`.gitea/workflows/build-cli.yaml`](../.gitea/workflows/build-cli.yaml) 的 `build-darwin` 任务。

## 签名与 Gatekeeper

两个切片都带有 ad-hoc 签名（由 rcodesign 完成），未做开发者签名和公证。
从浏览器下载的文件可能被 Gatekeeper 隔离，可执行：

```sh
xattr -d com.apple.quarantine <文件>
```
