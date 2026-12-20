# Proposal

## Why

Scheduled backups cannot run after OS sign-in until the user opens Desktop.

## What Changes

- Each time packaged Desktop starts on Windows or Linux, enable startup at sign-in for the current OS user, even if they disabled or removed the entry. Offer no prompt or setting.
- Start hidden at sign-in. A manual launch opens the same window, even during startup.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop-window` distinguishes OS login from a manual launch.
- `runtime-configuration` allows only the current user's OS startup entry outside the profile.

## Impact

Change baseline: 8871386cd8a28d19de2b50bac58fe3acaae0f594

Owned paths:

- desktop/src/main.cjs
- desktop/src/profile.js
- desktop/src/window.js
- desktop/src/autostart.js
- desktop/src/platform/linux.js
- desktop/tests/window.test.js
- desktop/README.md
- docs/architecture.md

Part 02 follows `01-desktop-windows-wal-recovery`. Rebuild Desktop before testing. Root `AGENTS.md` applies. Estimate 80 launcher lines, 45 test lines and 8 documentation lines. The launcher must elect one instance before profile preparation so a concurrent launch cannot displace it.

**Out of scope** — Frontend, backend, scheduler, sleep handling, logout hooks, services before login, installers, update mechanics and VM automation.
