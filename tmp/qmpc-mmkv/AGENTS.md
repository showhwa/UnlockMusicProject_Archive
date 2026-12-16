# Agent brief

C23 · Meson ≥1.3 · `default_library=static` (tests require static) · targets Win x64, macOS (`zig cc`), Linux.

## Invariants

- Headers: `#pragma once` only (no include-guard macros).
- Platform naming: Windows `*_win.c`/`hwid_win/`; macOS uses codename `darwin`; fallback `*_other.c`.
- Text UTF-8; Win32 calls convert to UTF-16 for `*W` APIs.
- Never commit build artifacts (`build*`, `dist/`).
- Keep this file minimal; put detailed runbooks and area rules in the docs/skills below.

## Index

| File | When to read |
|------|--------------|
| `.agents/map.md` | Repo layout, toolchains, Dockerfiles, CI workflow, doc ownership |
| `.agents/skills/release/SKILL.md` | Cutting a release (version bump, credits, tagging, CI & Gitea publish) |
| `.agents/rules/libqmpc.md` | Editing `libqmpc/**` (exports, wraps, tests) |
| `.agents/rules/hwid-win.md` | Editing `libqmpc/src/hwid_win/**` (DiskId32 / RE provenance) |
| `docs/build.md` | Container / MinGW / Zig macOS build and artifact export commands |
| `docs/testing.md` | Native and Wine unit test commands |
| `docs/developing.md` | System deps, `uv` toolchain, `prek` formatting hooks |

## Commits

- Commit coherent, verified changes using the repository's message convention unless the user directs otherwise. Inspect the working tree and staged diff, and stage only task changes. Leave overlapping work uncommitted if it cannot be staged safely.
