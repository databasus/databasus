# Tasks

## 1. Reproduce the launcher mismatch

- [x] 1.1 Extend `scripts/desktop/gnome_session_check.py` to compare the installed `StartupWMClass` with the live Databasus window class after menu launch and tray restore. Run `mise run test-group desktop-session-gnome` and confirm the current package fails on the missing declaration.
- [x] 1.2 Install the baseline RPM in a disposable Fedora GNOME VM. Run the launcher assertions in [tests.md](tests.md#impact), pin Databasus from the grid and capture the pin for comparison. Probe the sandboxed workspace as an ordinary user. Record its Wayland app ID and any changes while open. If it already matches the launcher, investigate the shell association before changing it. Preserve this VM and user for the upgrade.

## 2. Associate the running window with Databasus

- [x] 2.1 Configure the installed Linux application before Electron startup as needed for both normal and login launch. Run `mise run test-group desktop` to check hidden startup, intentional focus and single-window reuse.
- [x] 2.2 Declare the observed Databasus-specific class in `desktop/databasus.desktop`. Verify both opens with `mise run test-group desktop-session-gnome`. Upgrade the baseline RPM in the same Fedora VM and repeat the launcher assertions. Verify a stable native Wayland `databasus` app ID and matching XWayland class with the automated Fedora probe.
- [x] 2.3 Check for unsolicited attention, remapping or identity changes during background activity using the automated session probes. If reproduced, add a failing assertion for the observed trigger, correct it and rerun the affected probe. Record the evidence for flashing separately from the launcher match, including any gaps.
- [x] 2.4 Run the required one-time visual check in the upgraded Fedora GNOME VM. Use automated input to launch from the original pin, reopen after hiding and reopen after a fresh login. At each step verify from screenshots that the same pin shows one running entry with the grid name and icon. Record the result with the change. Leave this task open if any step cannot be verified.

## Verification

Fedora 45, GNOME 51.2, Wayland, no dock extension. In a disposable VM, the released 3.85.0 RPM passed the launcher path and image checks. Its workspace advertised `databasus-desktop` on Wayland and XWayland. The Wayland ID stayed constant. The dash showed a second, generic running icon next to the pinned elephant.

The in-place upgrade to the local 4.0.0 test RPM preserved `databasus.desktop` in favorites and passed the same path and image checks. Screenshots showed one running indicator under the original elephant with the label `Databasus` in all three cases: launch from the pin, reopen from application search after closing, and click the pin after hidden startup on a fresh login. The backend PID stayed the same across each reopen.

The candidate sent `app_id=databasus` once on native Wayland. XWayland reported `WM_CLASS = "databasus", "databasus"` and showed the same single running icon. The Ubuntu GNOME X11 test failed before the fix on the missing declaration for `databasus-desktop` and passed after the fix on menu launch and tray restore.

Flashing did not reproduce. On both Fedora display backends, Calculator held focus while the visible workspace refreshed its database list (HTTP 200). Wayland showed no further activation requests after launch. XWayland showed no urgency or attention request. Neither probe found a remap or identity change during the refresh. This observation covers stock GNOME and the tested refresh interval; the cause of the reported intermittent flashing remains unknown.
