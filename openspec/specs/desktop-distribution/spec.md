# Desktop Distribution Specification

## Purpose

Defines the unpacked Desktop applications built locally and in CI.

## Requirements

### Requirement: Build Desktop from the repository root

The root `mise run desktop:build` command SHALL build the database tools, frontend and backend and package them with Electron for Linux x64, Linux arm64 and Windows x64. Release CI SHALL run the same command on Linux x64.

#### Scenario: Build all Desktop targets

- **WHEN** a developer or CI runs the command on Ubuntu with the pinned tools and patchelf
- **THEN** the build creates three application directories named `linux-x64`, `linux-arm64` and `win32-x64` under `desktop` in the repository’s `temp` directory
- **AND** each directory contains the matching Electron runtime, application entry, icon, frontend, backend, database tools and both remote SQLite readers
- **AND** beside its executable the backend finds the frontend in the `build` subdirectory of `ui`, the executable clients in the target subdirectory of `tools` under `assets` and both Linux readers in `sqlite-reader-binaries`
