# Proposal

## Why

Windows x64 builds currently produce a directory. Release CI installs Desktop only on Debian, so it cannot detect a Windows installation that loses access to backups after program files are replaced. A Windows trial also exposed a real authentication failure. PostgreSQL tools used the host's PGPASSWORD instead of the password saved in Databasus.

## What Changes

Build an unsigned offline NSIS installer on Ubuntu. An administrator installs, upgrades and removes the program. An ordinary Windows user runs Desktop and keeps the same private profile, key and local backups after removal.

Make PostgreSQL logical backup and restore use the configured credentials on both Desktop and server installations.

After Debian passes, install Desktop on a disposable Windows x64 runner. One user schedules an encrypted local PostgreSQL backup and creates a Databasus archive containing its catalog entry. Remove and reinstall Desktop with the same EXE. The user then downloads that archive and exports the key from the retained profile, recovers the workspace and restores the original database backup. Check the restored rows. Both backups and the key must survive removal.

## Capabilities

### New Capabilities

### Modified Capabilities

- `desktop-distribution` adds Windows setup, upgrade and removal.
- `logical-backups` isolates PostgreSQL credentials from the host environment.
- `desktop-package-e2e` verifies both recoveries in the installed application.
- `ci-pipeline` requires the Windows result before release.

## Impact

Change baseline: 2bfb1fbe481d07e3f93d4bd1ced6243435818bb6

Owned paths:
- .github/workflows/ci-release.yml
- backend/internal/engines/postgresql/logical/client_tool.go
- backend/internal/engines/postgresql/logical/source_test.go
- backend/internal/engines/postgresql/logical/timescaledb_restore_test.go
- desktop/setup.nsi
- desktop/tests/debian.mjs
- desktop/tests/installed.mjs
- desktop/tests/window.test.js
- desktop/tests/windows.mjs
- desktop/tests/workspace.mjs
- docs/testing.md
- mise.toml
- scripts/ci/tests/frontend_ci_test.py
- scripts/desktop/debian.py
- scripts/desktop_deb.py
- scripts/desktop_e2e_debian.py
- scripts/desktop_e2e_windows.ps1
- scripts/desktop_e2e_windows.py
- scripts/desktop_nsis.py
- scripts/desktop_package.py
- scripts/release/tests/release_gate_test.py

Stage 14 combines the installer, the authentication fix needed on the runner and their release check in one change. Estimate 450 handwritten lines including 155 for packaging, 60 for the credential fix and regression, 155 for Windows preparation and the installed test, and 80 for CI, workflow tests and documentation.

Size rationale: Reuse the existing build checks, PostgreSQL fixture and window actions. Two launches under one account cover both recoveries without a separate copy of the archive or key. Dropping the import would leave catalog recovery untested.

Root `AGENTS.md` and `backend/AGENTS.md` apply. Ubuntu needs NSIS. Hosted execution needs a disposable Namespace Windows x64 profile with an interactive session. No API, schema or existing command breaks.

Out of scope

- Windows upgrade testing in CI until a published installer exists, cross-machine recovery, S3 on Windows and changes to Debian coverage or shared runner selection. Check in-place replacement once during implementation.
- Native Windows CI groups (stage 17), interactive Windows 11 acceptance (stage 18), distribution notices, release versioning and publication (stage 19), signing and automatic updates.
