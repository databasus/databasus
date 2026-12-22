# Proposal

## Why

Desktop builds for Linux x64 and arm64, but only Debian 12 x64 has a tested installer. An unpacked application can start on a developer's machine even when the package omits a system library or an upgrade loses access to the owner's backups. Users need to install through their distribution and recover on a clean machine.

## What Changes

- Produce five Linux packages per version on Ubuntu. Share each DEB and RPM across distributions on its architecture. Arch Linux gets an x64 Pacman package.
- Require all 21 Linux installation checks on native hardware before release. On each system, restore the same encrypted PostgreSQL backup twice. First restore it after upgrading Desktop. Then import the saved Databasus archive and separately exported key on a clean machine and restore the backup again. A missing result blocks release.
- After one Ubuntu build, run all Linux checks and the Windows installer check independently. A Debian failure still blocks release, but Windows can report its own result. Choose the release version only after all required checks pass.
- Keep the existing Debian commands. When checking several distributions locally, release each system's containers, network and volumes before starting the next one.
- Verify Ubuntu startup with AppArmor enabled. Container results alone cannot establish host policy compatibility.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop-distribution` covers supported Linux packages, dependencies and sandboxed startup.
- `desktop-package-e2e` requires both restores on every supported Linux system.
- `local-development-workflow` runs each installation check on its native architecture.
- `change-test-plans` accepts the same distribution checks in change plans.
- `ci-pipeline` shares packages and requires all native results before release.

## Impact

Root AGENTS.md and backend/AGENTS.md apply. Estimate 460 handwritten additions or replacements including packaging and a pinned nFPM tool (110), distribution data, platform selection and image checks (85), installed tests, cleanup and package transfer (115), workflow (70), regression tests (55) and guides (25). Measure during implementation. No public API, profile, database schema or existing command changes.

Size rationale: Use one Linux matrix, the existing test runner and its cleanup, and the workflow's built-in artifact transfer. Run one recovery journey per system regardless of how the packages were built. A shorter startup test would miss failed recovery after machine loss. Rebuilding per row would test different files.

A later stage will expand the general backend tests and the tests of unpacked Desktop on Linux x64, Linux arm64 and Windows x64. All 21 installed Linux checks are mandatory here. Other exclusions are installer publication, update notifications, interactive desktop integration, RHEL, EL before 10, Arch Linux ARM, new schedulers and separate reporting infrastructure.
