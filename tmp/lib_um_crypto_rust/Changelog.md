# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.14] - 2026-12-11

### Added
- CLI: macOS universal2 (`x86_64` + `arm64`) build with `cargo-zigbuild` and `rcodesign` ad-hoc signing
- Build: Dockerfiles for Windows (`containers/win32.Dockerfile`) and macOS universal2 (`containers/darwin-universal2.Dockerfile`) CLI cross-compilation
- CI: Parallel Windows and macOS CLI builds with unified draft release and `buildx` retry wrapper
- Docs: macOS universal build guide (`docs/macos-universal.md`)

### Changed
- CI: Migrate Windows and macOS CLI workflows into containerized `build-cli.yaml` with standardized packaging

### Fixed
- Docs: Fix documentation inaccuracies across crate READMEs, build guides, and release instructions

## [0.1.13] - 2026-11-24

### Added
- CLI: Kuwo decryption command (`kuwo`) with JSON output and optional output path
- CLI: KGM database encryption check, info-only output, optional output path, and ekey handling
- CLI: JSON serialization support for QMC2 command
- CI: Release packaging, draft release generation, and build caching

### Fixed
- NCM: Keep `music:` prefix in decrypted metadata and log metadata to stderr in CLI
- CLI: Improve command handling, verbosity, and binary naming (`um_cli_rs`)

## [0.1.12] - 2025-09-08

### Fixed
- Address clippy warnings
- Reduce mp3 false-positive detection

## [0.1.11] - 2025-09-03

### Changed
- Exclude .idea directory from version control
- Moved to new git hosting.

## [0.1.10] - 2025-05-04

### Changed
- Remove anyhow dependency from kuwo module
- Remove anyhow usage from qmc module

### Fixed
- Fix wasm build process

## [0.1.9] - 2025-03-31

### Changed
- Drop mp1/mp2 format test

## [0.1.8] - 2025-03-31

### Changed
- MP3: sync frame check

## [0.1.7] - 2025-03-31

### Added
- Script to bump all versions

### Fixed
- Support mp3 files with junk data after header

## [0.1.6] - 2025-02-25

### Changed
- Expose KGG db decryption function.
- MKV will have `.mka` extension.

## [0.1.5] - 2025-02-25

### Added
- Add MKV detection.

## [0.1.4] - 2025-02-25

### Changed
- Refactor KGM.

## [0.1.3] - 2025-02-24

### Added
- Support for KGG file format (KGMv5)

## [0.1.2] - 2024-12-15

### Changed
- Detect mp3 file that had multiple ID3 tag.

## [0.1.1] - 2024-12-15

### Added
- QRC file support

## [0.1.0] - 2024-12-15

### Added
- Initial release
