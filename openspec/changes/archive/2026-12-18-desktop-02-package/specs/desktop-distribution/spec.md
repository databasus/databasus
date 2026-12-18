## Purpose

Defines the unpacked Desktop applications built locally and in CI.

## ADDED Requirements

### Requirement: Build Desktop from the repository root

The root `mise run desktop:build` command SHALL build the database tools, frontend and backend and package them with Electron for Linux x64, Linux arm64 and Windows x64. Release CI SHALL run the same command on Linux x64.

#### Scenario: Build all Desktop targets
- **WHEN** a developer or CI runs the command on Ubuntu with the pinned tools and patchelf
- **THEN** the build produces `temp/desktop/linux-x64`, `temp/desktop/linux-arm64` and `temp/desktop/win32-x64`
- **AND** each directory contains the matching Electron runtime, application entry, icon, frontend, backend, database tools and both remote SQLite readers
- **AND** the backend can locate `ui/build/`, the executable clients in `assets/tools/<target>/` and both Linux readers in `sqlite-reader-binaries/` beside its executable
