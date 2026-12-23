# Proposal

## Why

Native tests restore a local backup. They cannot show whether a package upgrade or loss of the original computer leaves the owner able to decrypt a remote backup.

## What Changes

Part 02 restores the same encrypted remote backup after upgrading and again on a clean installation of the upgraded version. The owner needs the saved installation archive and separately exported key. Both restores must match the original database.

## Capabilities

### New Capabilities

- `desktop-package-e2e` verifies recovery after upgrade and machine loss.

## Impact

Root AGENTS.md applies. 460 additions including moved native test actions. Installed checks use 01 and 03. No changes to the UI, API or backup formats.

Size rationale: The native and installed tests share window actions. Only the second restore proves recovery without the original installation.

Change baseline: c2098c9749c4ae5d1bb3a93b755f59609d6d2373
Owned paths:
- desktop/tests/debian.mjs
- desktop/tests/window.test.js
- desktop/tests/workspace.mjs
- openspec/changes/02-verify-desktop-recovery/.openspec.yaml
- openspec/changes/02-verify-desktop-recovery/design.md
- openspec/changes/02-verify-desktop-recovery/proposal.md
- openspec/changes/02-verify-desktop-recovery/specs/desktop-package-e2e/spec.md
- openspec/changes/02-verify-desktop-recovery/tasks.md
- openspec/changes/02-verify-desktop-recovery/tests.md
- openspec/changes/verify-desktop-deb/specs/desktop-package-e2e/spec.md
