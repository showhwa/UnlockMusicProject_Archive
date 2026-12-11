---
name: release
description: >-
  Release runbook for qmpc-mmkv. Use when preparing a new version, bumping
  versions, updating third-party credits, tagging a release, or checking how CI
  builds and publishes release artifacts.
---

# Release Runbook

## Version Source of Truth

- Edit only root `meson.build` (`project(..., version: 'X.Y.Z')`).
- `qmpc-mmkv-cli/meson.build` compiles `meson.project_version()` into
  `QMPC_VERSION` and `-Dcommit` into `QMPC_COMMIT` (default `dev`).
- Leave `pyproject.toml` untouched (local dev-tool config only);
  `qmpc-mmkv-gui/src/app.rc` has no version resource.

## Pre-Release Checklist

1. Ensure `main` is up to date and the working tree is clean.
2. If `subprojects/*.wrap` changed since the last release, fetch wraps via
   `meson setup` and refresh `credits.txt`:

   ```sh
   ./scripts/gen-credits.sh
   ```

3. Run formatting and lint hooks:

   ```sh
   uv run prek run --all-files
   ```

4. Verify unit tests and cross-builds pass (see `docs/testing.md` and
   `docs/build.md`):
   - Linux static tests + coverage: `Dockerfile.test` (or native `meson test`)
   - Windows x64 cross-build: `Dockerfile`
   - macOS universal cross-build: `Dockerfile.macos`

## Bump, Tag, and Push

1. Update `version:` in `meson.build` to `X.Y.Z` (SemVer).
2. Commit on `main` following Conventional Commits:

   ```sh
   git add meson.build
   git commit -m "chore: bump version to vX.Y.Z"
   ```

3. Create a lightweight tag (matching historical tags `v0.1.0`..`v1.0.4`) and
   push both branch and tag:

   ```sh
   git tag vX.Y.Z
   git push origin main vX.Y.Z
   ```

## CI Artifacts & Gitea Publish

- Pushing triggers `.gitea/workflows/build.yaml` on `ubuntu-latest`, passing
  `--build-arg COMMIT="${GITHUB_SHA::7}"` to Docker Buildx:
  - `build` (`Dockerfile`) → artifact `qmpc-mmkv-cli` containing
    `qmpc-mmkv-cli.exe`, `LICENSE.txt`, and `credits.txt` (`qmpc-mmkv-gui.exe`
    is built in the image but excluded from release artifacts).
  - `build-macos` (`Dockerfile.macos`) → artifact `qmpc-mmkv-cli-darwin`
    containing universal binary `qmpc-mmkv-cli-darwin`, `LICENSE.txt`, and
    `credits.txt`.
  - `test` (`Dockerfile.test`) → artifact `linux-test-reports`.
- CI does **not** auto-create Gitea Releases. Once all jobs are green, manually
  create Release `vX.Y.Z` on Gitea (`https://git.um-react.app/um/qmpc-mmkv/releases`)
  and attach both CLI artifacts (or local Docker exports built with
  `--build-arg COMMIT="$(git rev-parse --short=7 HEAD)"`).
