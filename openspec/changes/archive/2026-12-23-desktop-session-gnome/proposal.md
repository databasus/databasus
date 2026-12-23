# Proposal

## Why

The Linux Desktop package checks in `test-desktop-linux` run inside minimal distribution containers under a host `Xvfb` display with `DATABASUS_DESKTOP_TEST=1` set. Because those containers share the host kernel and have no desktop environment, three user-visible Linux behaviors remain unverified in automated testing:

- **Host AppArmor enforcement.** On Ubuntu 24.04+, `kernel.apparmor_restrict_unprivileged_userns=1` blocks unprivileged Chromium sandboxes unless the packaged `/etc/apparmor.d/databasus-desktop` profile loads cleanly on the target kernel. Containers inherit the host kernel and do not exercise guest AppArmor policy.
- **Sign-in autostart.** Both `desktop/tests/window.test.js` and `desktop/tests/installed.mjs` set `DATABASUS_DESKTOP_TEST=1`, which disables `enableAutostart` in `desktop/src/autostart.js`. No automated test verifies that launching the installed `.desktop` entry creates `~/.config/autostart/databasus.desktop` or that signing out and back in starts Databasus hidden in the background.
- **Live system tray.** `desktop/src/window.js` creates a `Tray` with `Open Databasus` and `Quit`, but no test verifies that a real Linux desktop panel registers the icon or that activating those menu items reopens the hidden window and cleanly stops Electron, backend, and PostgreSQL.

## What Changes

Add the Ubuntu 24.04 GNOME KVM graphical-session runner (`scripts/desktop_session_gnome.py`) and guest verifier (`scripts/desktop/gnome_session_check.py`) that boot a disposable Ubuntu 24.04 LTS virtual machine with a real Ubuntu kernel, AppArmor, `gdm3`, `gnome-shell`, and `gnome-shell-extension-appindicator`, install the packaged `.deb`, and verify the graphical session lifecycle end to end:

1. **Run QEMU/KVM inside a disposable pinned Ubuntu container.**
   - Start `qemu-system-x86_64`, `qemu-img`, and `genisoimage` inside a container from the pinned `ubuntu:noble` digest with `--device=/dev/kvm` and `databasus.test-run` / `databasus.test-root-run` labels so host `qemu` packages or `kvm` group membership are not required.
   - Download and SHA-256-verify a pinned `ubuntu-24.04-server-cloudimg-amd64.img`, cache a prepared Ubuntu 24.04 GNOME base `qcow2` (keyed by cloud image checksum plus provisioning spec, without Databasus), and boot each run from a disposable `qcow2` overlay with a single read-only `cidata` ISO carrying `user-data`, `meta-data`, the candidate `.deb`, and `gnome_session_check.py`.
2. **Verify AppArmor, `.desktop` launch, real `gdm3` autostart, and live GNOME tray inside the guest.**
   - Verify `kernel.apparmor_restrict_unprivileged_userns=1`, install the candidate `.deb` via `apt-get`, confirm `/etc/apparmor.d/databasus-desktop` is loaded, launch `/usr/share/applications/databasus.desktop` as ordinary user `tester` without `DATABASUS_DESKTOP_TEST`, and confirm the sandboxed Chromium renderer (`Seccomp=2`, nested `NSpid`) and `~/.config/autostart/databasus.desktop`.
   - Stop Databasus, restart the graphical login session (`gdm3`), and confirm OS autostart launches Databasus hidden with its live tray item registered in `gnome-shell`'s `org.kde.StatusNotifierWatcher`.
   - Activate `Open Databasus` via `com.canonical.dbusmenu`, close the window via `wmctrl -ic` to confirm hiding without stopping the backend or tray, and activate `Quit` to confirm Electron, backend, and PostgreSQL exit cleanly, then print `Verified gnome-session`.

Limitations and risks:
- Covers Ubuntu 24.04 GNOME on `linux/amd64` with `/dev/kvm`; `linux/arm64` runners lack `/dev/kvm`.
- Initial base image provisioning downloads Ubuntu GNOME packages from Ubuntu repositories; once cached under `~/.cache/databasus-desktop-session/` (or `DATABASUS_VM_CACHE`), subsequent runs boot disposable overlays offline from the base image.

Out of scope:
- Registering the suite in `testplatform`, `run_tests.py`, and `.github/workflows/ci-release.yml` (handled by the companion `desktop-session-gnome-ci` change).
- Windows 11, Fedora KDE / SELinux, `linux/arm64` KVM, or extra database engine scenarios.

## Capabilities

### New Capabilities

### Modified Capabilities
- `desktop-package-e2e`: add the Ubuntu 24.04 GNOME KVM graphical-session requirement covering host AppArmor enforcement, `.desktop` launch, real sign-out/sign-in autostart, and live GNOME tray `Open Databasus` and `Quit` interactions.

## Impact

Change baseline: 8c85bafa0dff0c5d1d41b5e7b0d26640192a400f

Owned paths:
- scripts/desktop_session_gnome.py
- scripts/desktop/gnome_session_check.py

Answering module guides: root `AGENTS.md`.

Estimated handwritten additions: ~468 lines across the host KVM runner and guest GNOME verifier.
Size rationale: All non-essential pieces were omitted (no Windows/KDE VMs, no SSH daemon or custom disk builder, no product changes, and CI/runner wiring split into `desktop-session-gnome-ci`). Cutting below 300 lines would drop either the cached GNOME base provisioning and isolated KVM launcher or the real `gdm3` session restart, AppArmor/sandbox checks, and live GNOME `StatusNotifierWatcher`/`dbusmenu` tray verification.
