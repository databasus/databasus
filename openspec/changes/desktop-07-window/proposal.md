# Proposal

## Why

Users need a single local window that keeps scheduled work running after they close it.

## What Changes

- Connect the prepared services to a sandboxed Electron window and tray. Reopen the same workspace across restarts and port changes.
- Apply after `desktop-06-setup`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
- `desktop-window` — User interface, session boundary and service lifetime.

### Modified Capabilities
None.

## Impact

Linux application entry, window, tray, diagnostics and a packaged window test. Follow root `AGENTS.md`.

Budget 265 implementation + 155 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

Size rationale: API setup keeps onboarding out of the window test. The packaged app is still needed to verify tray actions, session persistence, isolation and service shutdown together.

**Out of scope**
- Frontend redesign, autostart, installers, new HTTP endpoints.
- Registration and master key download belong in a later E2E journey. Verify package marker forwarding with installers.
