# Design

## Context

Root `AGENTS.md` and `docs/architecture.md:338-344` place window and service ownership in the launcher. It claims the profile before startup (`desktop/src/main.cjs:17-35`). It currently subscribes to relaunches only after navigation and always shows the window (`desktop/src/window.js:49-73`).

## Goals / Non-Goals

Keep one profile, one window and one startup path. Leave graceful Quit intact. Let the OS end the session without adding delays or logout handlers.

## Decisions

On each primary packaged launch, Electron checks the user's OS startup entry. Create it only when absent. Leave existing entries untouched, including disabled ones. A deleted entry returns on next launch. Log errors without secrets and continue. The OS entry is the only state. No settings file, background retry or account lookup is needed. Skip development and automated tests to protect real login items (`desktop/tests/window.test.js:17-33`).

Use the current executable with a fixed `--autostart` argument. On Windows query the current user's `Run` value by the stable name `Databasus` through the existing Windows bindings (`desktop/src/platform/windows.js:5-7`). [Electron 45.7.0](https://github.com/electron/electron/blob/v45.7.0/shell/browser/browser_win.cc#L175-L196) filters login items by executable path but [writes by name](https://github.com/electron/electron/blob/v45.7.0/shell/browser/browser_win.cc#L611-L641). Preserve any existing value and its enabled state regardless of path. Create only on confirmed absence. Log lookup or write errors and skip further changes.

On Linux create an [XDG autostart entry](https://specifications.freedesktop.org/autostart/latest/) under the user's configuration home. Use [desktop entry escaping](https://specifications.freedesktop.org/desktop-entry/latest/exec-variables.html), including literal percent signs. Avoid shell commands.

Listen for manual launches as soon as the primary process claims the window. Remember a request to show it until ready. A login launch never changes existing visibility. Hiding after showing would flash the workspace. Document login behavior in `desktop/README.md`.

## Risks / Trade-offs

Assume one trusted OS user. Local services start even before initial account setup. On a shared machine another local user could claim the first administrator account. Forced logout can interrupt work. Part 01 and existing backup recovery handle restart. Autostart depends on a stable executable path. Verify installed upgrades and removal with their installers in later stages.
