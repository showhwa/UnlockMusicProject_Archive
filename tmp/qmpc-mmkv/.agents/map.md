# Project Map & Ownership

## Layout

| Path | Role |
|------|------|
| `libqmpc/` | Core library; public API in `include/`, impl in `src/`, static-only tests in `tests/` |
| `qmpc-mmkv-cli/` | CLI tool; links `libqmpc_dep`; embeds `QMPC_VERSION` and `QMPC_COMMIT` |
| `qmpc-mmkv-gui/` | Win32 GUI stub; Meson `subdir` only when `host_machine.system() == 'windows'` |
| `subprojects/*.wrap` | Meson wrap deps: STC, tiny-AES-c, md5-c |
| `toolchains/mingw-w64.ini` | Debian/Arch MinGW-w64 cross-file; override locally via gitignored `local.ini` |
| `toolchains/macos-*.ini` | `zig cc` macOS (`arm64` / `x86_64`) cross-files |
| `Dockerfile` | Debian cross-build → Windows CLI + GUI EXE (`dist/`) |
| `Dockerfile.macos` | Debian + `zig cc` cross-build → macOS CLI (`arm64` / `x86_64` / universal) |
| `Dockerfile.test` | Debian static build + `meson test` + `gcovr` coverage reports |
| `.gitea/workflows/build.yaml` | CI on `ubuntu-latest`: Docker test, Windows & macOS cross-builds; CLI artifacts |

## Platform Split

- Windows: WinAPI in `*_win.c` and `libqmpc/src/hwid_win/` (real HWID via HDD + Net).
- macOS: codename `darwin` for sources (`*_darwin.c`, `libqmpc/src/darwin/`), commands, and release binaries.
- Fallback / Linux: `*_other.c` and `libqmpc/src/hwid/hwid_other.c` (HWID stub).

## Docs Ownership

| Path | Audience | Scope |
|------|----------|-------|
| `AGENTS.md` | Agent (always-on) | Minimal invariants and doc index |
| `.agents/map.md` | Agent (on-demand) | Repo map, toolchains, CI, doc ownership |
| `.agents/skills/*/SKILL.md` | Agent (progressive) | Multi-step operational runbooks (e.g. `release`) |
| `.agents/rules/*.md` | Agent (glob-scoped) | Area conventions (`libqmpc`, `hwid_win`, `gui`) |
| `README.md`, `docs/*.md` | Human & agent | Usage, build, test, dev setup, protocol notes |
| `libqmpc/src/hwid_win/**/README.md` | Both | Provenance / attribution |
