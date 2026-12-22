# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Linux staging, dependencies, launcher and menu | All installed Linux groups, Debian parity and Ubuntu policy checks below | A missing library, wrong marker or blocked sandbox prevents startup or recovery. |
| Package installation, window driver and fixture cleanup | Both restores on each native row, failure and interruption checks | A reused profile can mask data loss. Leftover services can exhaust the host. |
| Shared packaging and installed entry point | Windows kit preparation, Windows recovery and native Desktop | Linux metadata or arguments can leak into Windows or unpacked builds. |
| Group rules, selectors and dispatch | testplatform, scripts, review-hooks and desktop | A selected group can be skipped silently or run by default. |
| Tool locks, system images and setup documentation | scripts, verify-deps, generated platform table and documented commands | Incorrect pins or instructions can prevent a clean install. |
| Release workflow and artifact transfer | scripts and workflow lint | A missing check or a replacement build could permit release without testing the intended packages. |

### Full installed journey

Run the [listed distributions](design.md#share-distribution-selection) together through the selection below. Require 11 native x64 and 10 native arm64 results. Use `mise run test-group desktop-e2e-<suffix>` to reproduce a single failure.

Run the combined selection without supplied applications or packages. Confirm one native candidate build serves both unpacked checks and packaging. Check that installers are mounted read-only and the first machine reuses the candidate mount for reinstall. Verify the menu in each installed format.

For each system run the same [full recovery assertions](specs/desktop-package-e2e/spec.md) once. Check the installed build record against the expected version, revision and target before each launch. Verify the package manager's installed version and architecture, menu, icon, ordinary user, sandbox, visible version and installation type. Check that the checkout and system database clients are unavailable. Confirm the same encrypted PostgreSQL 17 backup ID and nonempty source comparison after upgrade and again after importing the B archive and separate key on the clean system. Check the original profile, neighboring file, key, local archive and remote objects across removal and reinstall. Fail if either comparison is missing.

### Runner cleanup

In the same run, observe Debian 12 and 13 using one DEB pair with independent networks, test subnets, databases, storage and profiles. When the second suite starts, the first suite's containers, network, volumes and private directory must be gone. The shared packages and unrelated resources must remain available.

Once, interrupt a run with the app open and force a separate failed launch. Require nonzero exits and redacted logs. Check cleanup before any following suite and after exit. Preserve supplied inputs and unrelated resources. Force Docker listing to fail. Record Docker filter arguments. Check that suite cleanup uses only the suite-specific filter, absence of the next installation and the subsequent sweep with the unsuffixed root run ID.

### Package and host

- Compare DEB control fields, file ownership, executable modes and installed paths with the existing Debian package using `dpkg-deb --info` and `dpkg-deb --contents`. Reject stale builds, conflicting versions and Pacman arm64 without overwriting a valid package.
- On a disposable Ubuntu 24.04 host with AppArmor enforcing user namespace restrictions, automate apt installation, launch under Xvfb as an ordinary user through the installed binary and assert a visible sandboxed window with the existing driver. Verify the profile is effective after upgrade, removal drops the permission, reinstall restores it, and an unrelated executable and global restriction stay unchanged. Do not use the development Playwright profile. Check that upgrade keeps the package link. For a foreign file, symlink or dangling symlink, require configuration to fail and both rollback and removal to succeed without touching that policy. Check compatibility during all DEB runs.
- Run `python scripts/desktop_package_check.py` and `python scripts/desktop_e2e_windows.py` after the versioned build and NSIS packaging. Check that the kit contains the matching installer and driver. Repeat the documented silent Windows recovery test on a disposable Windows x64 host using the kit and the candidate revision when shared Windows execution changes.

### Selection and release checks

Extend the native runner selection test to invoke `--prepare-job desktop-e2e-debian-13` and then `--group desktop-e2e-debian-13` in CI mode. Require one invocation of the selected installed journey with the matching DEB pair. Require both successful restore comparisons and one result identifying revision, distribution, release, architecture, format, package versions, duration and outcome. In the existing command harness, omit a comparison despite a zero child exit. Require a nonzero group exit and no successful recovery result. This checks dispatch without repeating the database journey.

For Arch on arm64, require local exclusion and failed CI preparation. Keep the existing unknown-name, suite-substitution and job identity regressions. Verify unchanged default selection and identical local and CI groups.

Update existing workflow tests to require the exact 21 Linux rows in the emitted JSON and the independent Windows check, all depending directly on the same build. Require the matrix suite to reach both preflight and execution. Check each required upload name and source path in its own step, allowing other uploads. Check that consumers download the matching artifact from this run and cannot rebuild missing packages. Require both triggers, independent failures, blocked release on a missing, skipped, cancelled or failed required result, and no publication on manual develop. Hosted execution is separate from local workflow verification.

## Not selected

- Browser UI code and dependency installation stay unchanged. The scripts suite covers shared frontend installation, browser selection and independent outcomes after a Desktop build failure. Keep the browser UI gate in CI.
- Server images, browser E2E, lifecycle and server upgrades use separate deployment and recovery paths. The distribution list covers installed Desktop only.
- Engine code, bundled clients and their supported versions remain unchanged. The installation journey exercises PostgreSQL 17 and checks startup of all required bundled clients. No database engine version selection changes.
- No UI sources, API, verification agent or Windows installer logic changes. The Windows kit and its standalone check have no change-plan suite.

## Local verification

On Ubuntu x64 at c38685fe with the working changes, the versioned build produced all three unpacked targets. The packaging commands produced all five Linux installers and the Windows kit. The kit's installer and driver matched their sources. Wrong revisions, mismatched versions, the wrong target and Pacman arm64 failed without changing an existing installer.

The CI packaging command built ten files from one baseline export and one baseline frontend build. Supplied DEBs with the expected filenames and versions but a stale baseline revision, a stale candidate revision or the wrong candidate target failed the installed build check before launch.

Compared with the previous x64 DEB, nFPM preserves installed application paths, ownership and executable modes. It omits the archive root entry and sets four parent directories to 0755 instead of 0775. The DEB adds the AppArmor profile and prefers libasound2t64 where libasound2 is virtual. On Ubuntu 24.04, apt otherwise selected an incompatible provider.

On a disposable Ubuntu 24.04 VM, apt installed A, upgraded to B, removed B and reinstalled B. An ordinary user ran `setpriv --no-new-privs xvfb-run -a dbus-run-session -- /driver/node /driver/installed.mjs sandbox deb` after upgrade and reinstall. Both windows passed the sandbox checks. The link kept its inode across upgrade. Removal unloaded the profile and removed the link. The global restriction stayed at 1 and unrelated `unshare -Ur true` remained denied.

In an Ubuntu 24.04 container, a regular file, foreign symlink or dangling symlink at the profile path stopped configuration. In all three cases the rollback hook and `dpkg --remove` reported the conflict and succeeded. Replacing the link after successful installation also allowed removal. The administrator's policy stayed intact and `dpkg --audit` reported no problems.

Debian 12 and 13 used the same two DEB files and separate /24 networks. The first suite's directory, containers, network and volumes were gone when the second suite started. Interrupting a window and forcing a separate failed launch returned nonzero, left no resources under either run ID and preserved the supplied packages and unrelated PostgreSQL.

Simulated failures listing or removing containers, networks and volumes each stopped the next installation and triggered the final sweep by root run ID. The release regression rejected a missing row, a duplicate, a substituted group and incorrect suite arguments to either preparation or execution.

Offline verification rejected missing, extra and malformed platform digests. Checked the published image indexes and platform manifests with `docker buildx imagetools inspect --raw`. Docker Hub only lists the current Tumbleweed tag. The pinned digest was already present locally on December 2, at least 20 days before verification on December 22, 2026. The CentOS pin is the CentOS Stream 10 development image from November 2024.

Before the simplifications, `DATABASUS_DESKTOP_APP="$PWD/temp/desktop/linux-x64" mise run test-change package-linux-desktop` completed in 2258 seconds on x64. All 11 systems passed both restores, with 22 source comparisons and no leftover Docker resources for the run. The same candidate also passed the Debian 13 job through local CI preflight and the supplied DEB pair.

| Format | Native x64 installation times in seconds |
| --- | --- |
| DEB | Debian 12 (168), Debian 13 (169), Ubuntu 22.04 (162), 24.04 (179), 26.04 (178) |
| RPM | Fedora 45 (183), Rocky 10 (303), AlmaLinux 10 (143), CentOS Stream 10 (151), openSUSE Tumbleweed (304) |
| Pacman | Arch (111) |

Minimal Tumbleweed had no system fonts. Registration failed before the request was sent and succeeded after installing DejaVu. The RPM now requires either distribution's DejaVu package. The Tumbleweed driver gets `dbus-run-session` from `dbus-1-daemon`.

The arm64 DEBs and RPMs were built on x64. The ten native arm64 journeys are assigned to CI. Arch is excluded on arm64. Windows installation and hosted workflow results also remain unverified here. No emulation was used.

### Combined local build after simplification

With both supply variables unset, `mise run test-change package-linux-desktop` built the x64 candidate once. Both unpacked checks passed. Packaging built the baseline once and produced three pairs. A separate CI packaging command produced all five pairs. All ten menu entries matched desktop/databasus.desktop. Each suite cleanup issued three queries with its own label. The six simulated Docker errors still prevented later installations and preserved the final sweep.

Ten x64 distributions completed both restores. Tumbleweed passed the upgrade restore and reinstall. The clean installation stopped when OpenH264 metadata timed out. A separate install also encountered an update repository timeout. With zypper limited to the signed repo-oss in the disposable container, the candidate and driver dependencies installed and removal succeeded. The owner requested stopping the repeat run before Tumbleweed. Both runs released their Docker resources. Full Tumbleweed recovery with repo-oss remains for CI.

## Selection

Run `mise run test-change package-linux-desktop` on each Linux architecture and record executed rows separately from exclusions.

```tests
backend ./internal/lib/testplatform
suite desktop
suite desktop-e2e-debian-12
suite desktop-e2e-debian-13
suite desktop-e2e-ubuntu-22-04
suite desktop-e2e-ubuntu-24-04
suite desktop-e2e-ubuntu-26-04
suite desktop-e2e-fedora-45
suite desktop-e2e-rocky-10
suite desktop-e2e-almalinux-10
suite desktop-e2e-centos-stream-10
suite desktop-e2e-opensuse-tumbleweed
suite desktop-e2e-arch
suite scripts
suite review-hooks
```
