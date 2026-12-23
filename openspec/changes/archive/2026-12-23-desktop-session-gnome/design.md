# Design

## Context

See `proposal.md` for motivation and scope. Current repository state that constrains the design:

- `desktop/src/autostart.js:18-32` skips autostart registration whenever `process.env.DATABASUS_DESKTOP_TEST === "1"`. Both `desktop/tests/window.test.js:51` and `desktop/tests/installed.mjs:205` set `DATABASUS_DESKTOP_TEST: "1"`.
- `desktop/src/window.js:62-68` creates `new Tray(icon)` and attaches a context menu with `Open Databasus` (`show`) and `Quit` (`() => app.quit()`). No test under `desktop/tests/` inspects or activates the tray.
- `desktop/databasus.desktop:1-6` installs `/usr/share/applications/databasus.desktop` pointing to `/opt/databasus/databasus-desktop`.
- `desktop/apparmor.sh:18-27` and `desktop/apparmor:1-4` install and load `/etc/apparmor.d/databasus-desktop` with `userns` permission when `/etc/apparmor.d/abi/4.0` and `/sys/kernel/security/apparmor/profiles` exist.
- On the local Ubuntu development VM, `/dev/kvm` is owned by `root:kvm` (`0660`), user `ubuntu` is in `docker` but not `kvm`, and `qemu-system-x86_64` is not installed on the host. Namespace `amd64` runners expose `/dev/kvm` and rootful Docker.

Constrained by:
- Root `AGENTS.md`: foreground verification, no Docker pruning, no secret logging, no weakened security checks, cleanup of long-lived processes.
- `.agents/skills/code-shape/SKILL.md`: full Python type annotations on named functions/methods, domain-named files and variables, no `utils`/`helpers` modules.

## Goals / Non-Goals

**Goals:**
- Provide a reproducible Ubuntu 24.04 LTS GNOME KVM runner (`scripts/desktop_session_gnome.py`) and guest verifier (`scripts/desktop/gnome_session_check.py`) that prove real AppArmor enforcement, `.desktop` launch, autostart across a real `gdm3` logout/login, and live GNOME tray `Open Databasus` + `Quit` behavior.
- Cache the prepared GNOME base `qcow2` while booting each run from a disposable per-run overlay.

**Non-Goals:**
- Shared test-runner registration and release CI gating (handled in `desktop-session-gnome-ci`).
- Database backup/restore scenarios inside the GNOME VM or non-GNOME / `linux/arm64` VMs.

## Decisions

### 1. Run QEMU/KVM inside a pinned Docker container with `--device=/dev/kvm`

Run `qemu-system-x86_64`, `qemu-img`, and `genisoimage` inside a disposable container started from the already-pinned `ubuntu:noble` image digest (`DISTRIBUTIONS["desktop-e2e-ubuntu-24-04"].image`), passing `--device=/dev/kvm` and `databasus.test-run` / `databasus.test-root-run` labels.

### 2. Cache a prepared Ubuntu 24.04 GNOME base image and boot per-run overlays with one `cidata` ISO

Download a pinned Ubuntu 24.04 amd64 cloud image via `download_verified_artifact` with an exact SHA-256 checksum into `~/.cache/databasus-desktop-session/` (or `DATABASUS_VM_CACHE`). On cache miss, provision a clean GNOME base `qcow2` (without Databasus) keyed by the cloud image checksum plus `PROVISION_USER_DATA` hash under an `fcntl` file lock. Each run boots a disposable `qcow2` overlay with a single read-only NoCloud `cidata` ISO carrying `user-data`, `meta-data`, the candidate `.deb`, and `gnome_session_check.py`.

### 3. Use Ubuntu 24.04 GNOME Xorg session with `gdm3` autologin and `ubuntu-appindicators@ubuntu.com`

Configure `xserver-xorg-video-dummy`, `WaylandEnable=false`, `AutomaticLogin=tester`, and `ubuntu-appindicators@ubuntu.com` so `gnome-shell` runs reliably under QEMU without GPU passthrough and exposes X11 window state via `wmctrl` alongside live `StatusNotifierWatcher` / `com.canonical.dbusmenu` D-Bus interfaces.

### 4. Verify and drive the live tray through GNOME's `StatusNotifierWatcher` and `com.canonical.dbusmenu`

Confirm `org.kde.StatusNotifierWatcher` is owned by `gnome-shell`, find Databasus's registered item by Electron PID, verify `Open Databasus` and `Quit` exist in its `com.canonical.dbusmenu` layout, and invoke them via `com.canonical.dbusmenu.Event(..., "clicked", ..., ignore_reply=True)`.

### 5. Guest communication and failure diagnostics over serial console

Stream guest logs to QEMU's serial console (`-serial stdio`), require exit code 0, no `Kernel panic`, and `Verified gnome-session`, and dump `journalctl` and process state on guest failure.
