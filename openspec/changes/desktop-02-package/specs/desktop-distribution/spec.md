## Purpose

Defines how to assemble and test an offline Databasus application on a supported computer.

## ADDED Requirements

### Requirement: Relocatable Desktop application

The build SHALL assemble an unpacked application for Linux x64, Linux arm64 and Windows x64 from an application entry, the existing interface, the local backend and the target's prepared tool bundle.

The Linux x64 baseline is clean Debian 12 amd64 with `task-gnome-desktop` and its recommended packages, an X11 session, Chromium sandboxing and the database tool prerequisites in `assets/tools/README.md`.

#### Scenario: Assemble offline from cached inputs
- **WHEN** a builder with pinned dependencies, cached runtime archives and prepared tools assembles a target
- **THEN** the output contains the matching runtime, entry, UI, backend, database tools and both remote SQLite readers without requiring network access
- **AND** the backend finds the interface in `ui/build/`, executable clients under `assets/tools/<target>/` and both Linux readers under `sqlite-reader-binaries/` beside its executable

#### Scenario: Move the application
- **WHEN** an ordinary user on that Linux x64 baseline launches the moved package with no access to the build directory or installed database clients
- **THEN** the supplied entry runs using only the distribution and supported system prerequisites

### Requirement: Verify before publication

The builder MUST verify the Electron archive checksum and match runtime and backend executable format and architecture to the target. Only `assets/tools/<target>/` beside the backend is trusted as prepared tools. Elsewhere in the package, reject `pg_basebackup`, `pg_receivewal`, `pg_combinebackup`, `pg_waldump` and `pg_resetwal` by filename, case-insensitively with or without `.exe`.

#### Scenario: Reject an invalid distribution
- **WHEN** assembly encounters a runtime archive checksum mismatch, wrong OS format, wrong architecture or a forbidden executable outside the tools directory
- **THEN** no incomplete or invalid application replaces the last verified output
