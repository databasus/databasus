# Proposal

## Why

Desktop users have to open the application after each sign-in before local services run.

## What Changes

- On each packaged launch, create the current user's OS startup entry only if missing. Leave existing entries untouched. Start hidden at sign-in without a prompt or setting.
- Keep manual launches visible, including during background startup. Accept forced session termination and retain normal Quit behavior.
- Verify login and interrupted work manually in Windows, GNOME and KDE VMs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop-window` distinguishes OS login from a manual launch.

## Impact

Part 02 follows `01-desktop-windows-wal-recovery`. Rebuild Desktop before checking real sessions. Root `AGENTS.md` applies. Estimate 95 launcher lines, 10 guidance lines and no new automated scenarios.

**Out of scope** — Frontend, backend, scheduler, sleep handling, logout hooks, services before login, installers, update mechanics and VM automation.
