# Design

## Context

See [Why](proposal.md#why) for the Fedora report. The shared Linux package manifest installs `databasus.desktop` (`scripts/desktop/nfpm.yaml:8`). Its name and icon already work in the grid (`desktop/databasus.desktop:3-5`). The window and tray also receive the packaged image (`desktop/src/window.js:25-29,62`). The Electron manifest names the application `databasus-desktop` (`desktop/package.json:2`, `desktop/build.js:10-13,62`).

## Goals / Non-Goals

Keep the association independent of how the window was opened. Preserve the single window, profile lock and explicit reopen behavior described in `docs/architecture.md:338-342`. Root `AGENTS.md` governs both directories. No architecture change, additional launcher, forced display backend or periodic icon refresh is needed.

## Decisions

1. **Keep the installed launcher ID.** Renaming the launcher would invalidate existing pins. Configure the packaged Linux application before Electron becomes ready (`desktop/version.cjs:1-7`, `desktop/src/main.cjs:55`). Use the pinned runtime's Linux desktop name setting for `databasus.desktop` and verify the actual Wayland `app_id` is `databasus`. If the runtime derives that field from its window class, set the class at startup and verify again. Avoid relying on command-line arguments in the menu entry alone: login starts the executable separately (`desktop/src/autostart.js:11-15`).
2. **Match the X11 class as emitted.** Inspect the final `WM_CLASS` class component on X11 and XWayland. Declare that exact value, including case, in `StartupWMClass` in the shared launcher. Guessing from the tooltip could bind the wrong class. A generic Electron class could group unrelated apps; give the window a Databasus-specific class if necessary.
3. **Observe flashing independently.** Compare the affected Fedora session before and after the change. Inspect the shell's window association, visibility and attention state when the flash occurs. If Desktop changes the association or requests attention without user input, correct that trigger and repeat the reproduction. Suppressing focus globally would interfere with intentional opens (`desktop/src/main.cjs:25-30,59-64`, `desktop/src/window.js:41-46`).

## Risks / Trade-offs

- The Ubuntu GNOME test VM disables Wayland (`scripts/desktop_session_gnome.py:53`). Its window lookup checks the title (`scripts/desktop/gnome_session_check.py:103-109`). → Compare the live class with the installed launcher's declaration on first open and tray restore. Run one disposable Fedora GNOME VM for the RPM upgrade, Wayland and XWayland probes and required visual check. Filter protocol output in memory to the relevant window events. Use automated guest input and screenshots to verify the existing pin actually groups the running window after upgrade and login.
- A dock extension can animate a stable entry. → Compare the same steps in stock GNOME if flashing persists. Report whether it reproduced and which state changed. Leave unconfirmed flashing open.

## Migration Plan

Ship the launcher and Electron settings in the same Linux package update. Verify an existing pin survives the upgrade. Rolling back both files together restores the prior behavior without editing user settings.
