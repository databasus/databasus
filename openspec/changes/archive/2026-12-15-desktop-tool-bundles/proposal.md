# Desktop tool bundles for Databasus

## Why

Desktop must run on a computer without Docker, an installed database or development tools. The backend already checks every required client at startup. Both the Windows test environment and the Linux image lack some of the files needed for a complete Desktop distribution.

## What Changes

- Prepare separate, relocatable Desktop tool bundles for Windows x64, Linux x64 and Linux arm64. Each contains the internal PostgreSQL 17 server, all logical backup and restore clients required on that target, both Linux SQLite readers for SSH, runtime libraries and third-party redistribution materials.
- Use prebuilt third-party programs and libraries. Download missing inputs during preparation and verify their checksums against repository records. Compile Databasus programs with their pinned Go dependencies. Keep generated directories and the download cache out of Git.
- Move each bundle to a clean system and verify it as a regular user. Run every client, initialize and start the internal database, run a query, stop the server and restart it.
- Cover Desktop in the shared dependency upgrade guide and offline verifier. Maintain shared components in one place and check target records and coordinated versions offline. Check package layouts and actual library dependencies during assembly.
- Restrict the Linux pacman installation marker to x64. Keep deb and rpm on both Linux architectures.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-tool-bundles` defines the contents, integrity requirements and relocation checks for all three Desktop tool bundles.
- `dependency-maintenance` covers coordinated Desktop upgrades and offline verification of prebuilt component records.
- `runtime-configuration` restricts the Linux pacman marker to x64.
- `frontend-application` uses the supported x64 installation label in the tooltip scenario.

## Impact

This change affects the backend inventory command, Windows client preparation, assembly of Linux bundles and both SQLite readers, dependency records, verification scripts and tests. The root `AGENTS.md` applies throughout. Go and frontend changes follow the respective module rules.

Define Desktop tool bundle alongside the existing single-engine client tool bundle in `docs/glossary.md`. Update `docs/how-to-upgrade-deps.md` and `assets/tools/README.md`. Explain how Desktop and Docker preparation differ in `docs/architecture.md`. Keep build and verification instructions next to the builder.

**BREAKING** The installation type response pattern excludes `desktop-arm64-pacman`. On Linux ARM64 the backend treats the pacman marker as invalid and reports `desktop-arm64-dev`. Request schemas, profile format, database schema and supported source database versions stay unchanged.

## Out of scope

- Packaging Electron, the frontend or the backend, managing user profiles and starting the application.
- Installation and updates on user machines, CI, publishing and backup and restore tests in the installed application.
- New platforms or database versions, physical backups and WAL tools in Desktop.
- Building third-party programs from source or changing the clients committed for the Docker image.
