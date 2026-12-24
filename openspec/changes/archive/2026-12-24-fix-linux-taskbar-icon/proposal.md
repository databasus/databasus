# Proposal

## Why

On Fedora, GNOME shows the Databasus logo in the application grid. The running window appears in the taskbar with a generic icon and the label `databasus-desktop`. The user also reports intermittent flashing there.

GNOME uses the installed launcher to populate the grid. To show the same icon for a running window, it must associate that window with the launcher. Our launcher is `databasus.desktop`, while Electron's package name is `databasus-desktop`. This suggests a failed match. The screenshots alone establish neither the window identifier nor the cause of the flashing.

## What Changes

- Match the installed Linux window to the existing launcher on native Wayland, X11 and XWayland. A pinned launcher and a running window should share one Databasus icon, including after reopening the window.
- Check the flashing separately on Fedora. Correct any repeated changes in window identity or unsolicited attention requests from Desktop that reproduce it. Record any remaining flashing and its trigger separately.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop-window`: Keep the running workspace associated with its Linux launcher and its taskbar entry stable during normal use.

## Impact

Change baseline: 0dd8f65a0bc59292d7a2d61ddb8ccf5d079f16d6

Owned paths:

- desktop/databasus.desktop
- desktop/package.json
- scripts/desktop/gnome_session_check.py

The Linux Electron startup path and the launcher shared by DEB, RPM and Pacman packages change together. The existing GNOME session check will compare the installed launcher with the running window. Estimate: 30–50 handwritten lines, including checks. The root `AGENTS.md` applies; `desktop/` and `scripts/` have no separate module guide.

Out of scope: replacing the icon artwork, changing tray controls or login behavior, renaming packages or profiles, modifying GNOME extensions, and changing Windows, the web interface or server APIs.
