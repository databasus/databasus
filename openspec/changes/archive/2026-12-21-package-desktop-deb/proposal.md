# Proposal

## Why

An unpacked build cannot prove that apt installs a working application.

## What Changes

Part 01 packages Linux x64 and supplies clean Debian systems for the installed checks.

## Capabilities

### Modified Capabilities

- `desktop-distribution` preserves the owner's profile, key and backups through upgrades, removal and reinstallation so the owner can return to the original workspace.

## Impact

Root AGENTS.md applies. 367 additions. Build on Ubuntu x64. Installed checks need parts 02 and 03. Other formats, signing and publication are out of scope.

Size rationale: Reusing the host could hide missing libraries. Independent PostgreSQL and MinIO services keep the restore checks separate from the installed profile.

Change baseline: c2098c9749c4ae5d1bb3a93b755f59609d6d2373
Owned paths:
- desktop/build.js
- desktop/tests/orders.sql
- desktop/version.cjs
- mise.toml
- openspec/changes/01-package-desktop-deb/.openspec.yaml
- openspec/changes/01-package-desktop-deb/design.md
- openspec/changes/01-package-desktop-deb/proposal.md
- openspec/changes/01-package-desktop-deb/specs/desktop-distribution/spec.md
- openspec/changes/01-package-desktop-deb/tasks.md
- openspec/changes/01-package-desktop-deb/tests.md
- openspec/changes/verify-desktop-deb/specs/desktop-distribution/spec.md
- scripts/desktop/debian.py
- scripts/desktop/orders.py
- scripts/desktop_build.py
- scripts/desktop_deb.py
- scripts/desktop_package_check.py
- scripts/environment/tests/development_commands_test.py
- scripts/testing/tests/runner_linux_test.py
- scripts/testing/tests/runner_project.py
