---
name: release
description: >-
  Release runbook for qmpc-mmkv. Use when preparing a new version, bumping
  versions, updating third-party credits, tagging a release, or checking how CI
  builds and publishes release artifacts.
---

# Release Runbook

## Version Source of Truth

- Edit only root `VERSION` (referenced by `meson.build` via
  `project(..., version: files('VERSION'))`).
- `qmpc-mmkv-cli/meson.build` compiles `meson.project_version()` into
  `QMPC_VERSION` and `-Dcommit` into `QMPC_COMMIT` (default `dev`).
- Leave `pyproject.toml` untouched (local dev-tool config only).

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
   - Linux static tests + coverage: `containers/test.Dockerfile` (or native `meson test`)
   - Windows x64 cross-build: `containers/win64.Dockerfile`
   - macOS universal cross-build: `containers/darwin.Dockerfile`

## Bump, Tag, and Push

1. Ensure the working tree is clean on `main`, then run the helper script to
   update `VERSION`, commit (`chore: bump version to vX.Y.Z`), and create
   lightweight tag `vX.Y.Z` (matching historical tags `v0.1.0`..`v1.0.5`):

   ```sh
   ./scripts/bump-version.py X.Y.Z
   ```

2. Push both branch and tag using the command printed by the script:

   ```sh
   git push origin main vX.Y.Z
   ```

## CI Artifacts & Gitea Publish

- Pushing triggers `.gitea/workflows/build.yaml` on `ubuntu-latest`, passing
  `--build-arg COMMIT="${GITHUB_SHA::7}"` to `docker build`:
  - `build` (`win64`, `containers/win64.Dockerfile`) → artifact `qmpc-mmkv-cli-win64.zip` containing
    `qmpc-mmkv-cli.exe`, `LICENSE.txt`, and `credits.txt`.
  - `build` (`darwin`, `containers/darwin.Dockerfile`) → artifact `qmpc-mmkv-cli-darwin.tar.gz`
    containing universal binary `qmpc-mmkv-cli`, `LICENSE.txt`, and
    `credits.txt`.
  - `test` (`containers/test.Dockerfile`) → artifact `linux-test-reports`.
- CI does **not** auto-create Gitea Releases. Once all jobs are green, manually
  create Release `vX.Y.Z` on Gitea (`https://git.um-react.app/um/qmpc-mmkv/releases`)
  and attach both CLI artifacts (or local Docker exports built with
  `--build-arg COMMIT="$(git rev-parse --short=7 HEAD)"`).
