# Design

## Context

Root `AGENTS.md` applies. The launcher takes the profile lock before claiming the Electron instance. A concurrent launch can win the instance lock while the profile is busy, leaving both processes unable to start (`desktop/src/profile.js:12-34`, `desktop/src/main.cjs:17-27`). Relaunch handling starts only after navigation (`desktop/src/window.js:49-69`).

## Goals / Non-Goals

Keep one startup path. Leave Quit, OS logout and recovery unchanged.

## Decisions

After validating the private profile root, use it as the [Electron instance lock directory](https://github.com/electron/electron/blob/v45.7.0/shell/browser/api/electron_api_app.cc#L1031-L1069). Subscribe to relaunches immediately. A secondary launch forwards its intent and exits. Remove the competing lock request from the busy path. Only the primary takes the profile lock. If a surviving backend holds it, report the existing busy error without preparing settings or browser storage. Under the profile lock, set both browser paths to the verified browser directory before Electron is ready. Document this order in `docs/architecture.md:342`.

Each packaged primary instance registers the current executable with `--autostart`. Registering on launch covers unpacked builds without an installer, account lookup or saved preference. Use `process.defaultApp` to skip development because the unpacked executable named `electron` reports `app.isPackaged` as false. Explicitly opt packaged tests out of registration, including child launches (`desktop/tests/window.test.js:17-33`). A temporary profile alone cannot isolate OS settings.

On Windows use [Electron's login item API](https://www.electronjs.org/docs/latest/api/app#appsetloginitemsettingssettings-macos-windows) to enable the per-user `Databasus` entry. No registry lookup is needed. Warn on reported errors and continue. [Electron 45.7.0](https://github.com/electron/electron/blob/v45.7.0/shell/browser/browser_win.cc#L611-L643) does not report every registry failure.

On Linux write the user's [XDG autostart entry](https://specifications.freedesktop.org/autostart/latest/) directly so no temporary file leaves the profile. Use [desktop entry escaping](https://specifications.freedesktop.org/desktop-entry/latest/exec-variables.html), including literal percent signs. Check parent directories and apply the safety rules in `desktop/src/platform/linux.js:15-57`. Open without following links or truncating. Verify the open file is regular, user-owned, singly linked and writable only by its owner before truncating and writing through the same descriptor.

Remember a manual request until navigation finishes, then show and focus the window. Ignore secondary login requests. Showing and then hiding the window would flash the workspace.

## Risks / Trade-offs

- Disabling startup in the OS lasts until Desktop starts again. Document this in `desktop/README.md`.
- An interrupted write on Linux can prevent automatic startup. Launching Desktop manually rewrites the entry.
- Services can start before account setup. Assume one trusted OS user because another local user could claim the first administrator account.
