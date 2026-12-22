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

For each system run the same [full recovery assertions](specs/desktop-package-e2e/spec.md) once. Verify the package manager's installed version and architecture, menu, icon, ordinary user, sandbox, visible version and installation type. Check that the checkout and system database clients are unavailable. Confirm the same encrypted PostgreSQL 17 backup ID and nonempty source comparison after upgrade and again after importing the B archive and separate key on the clean system. Check the original profile, neighboring file, key, local archive and remote objects across removal and reinstall. Fail if either comparison is missing.

### Runner cleanup

In the same run, observe Debian 12 and 13 using one DEB pair with independent networks, test subnets, databases, storage and profiles. When the second suite starts, the first suite's containers, network, volumes and private directory must be gone. The shared packages and unrelated resources must remain available.

Once, interrupt a run with the app open and force a separate failed launch. Require nonzero exits and redacted logs. Check cleanup before any following suite and after exit. Preserve supplied inputs and unrelated resources. Extend the existing runner cleanup regression to cover suite isolation, cleanup errors and the final sweep by root run ID.

### Package and host

- Compare DEB control fields, file ownership, executable modes and installed paths with the existing Debian package using `dpkg-deb --info` and `dpkg-deb --contents`. Reject stale builds, conflicting versions and Pacman arm64 without overwriting a valid package.
- On a disposable Ubuntu 24.04 host with AppArmor enforcing user namespace restrictions, automate apt installation, launch under Xvfb as an ordinary user through the installed binary and assert a visible sandboxed window with the existing driver. Verify the profile is effective after upgrade, removal drops the permission, reinstall restores it, and an unrelated executable and global restriction stay unchanged. Do not use the development Playwright profile. Check compatibility during all DEB runs.
- Run `python scripts/desktop_package_check.py` and `python scripts/desktop_e2e_windows.py` after the versioned build and NSIS packaging. Check that the kit contains the matching installer and driver. Repeat the documented silent Windows recovery test on a disposable Windows x64 host using the kit and the candidate revision when shared Windows execution changes.

### Selection and release checks

Extend the native runner selection test to invoke `--prepare-job desktop-e2e-debian-13` and then `--group desktop-e2e-debian-13` in CI mode. Require one invocation of the selected installed journey with the matching DEB pair. Require both successful restore comparisons and one result identifying revision, distribution, release, architecture, format, package versions, duration and outcome. In the existing command harness, omit a comparison despite a zero child exit. Require a nonzero group exit and no successful recovery result. This checks dispatch without repeating the database journey.

For Arch on arm64, require local exclusion and failed CI preparation. Keep the existing unknown-name, suite-substitution and job identity regressions. Verify unchanged default selection and identical local and CI groups.

Update existing workflow tests to require the exact 21 Linux rows and the independent Windows check, all depending directly on the same build. Check that consumers download the matching artifact from this run and cannot rebuild missing packages. Require both triggers, independent failures, blocked release on a missing, skipped, cancelled or failed required result, and no publication on manual develop. Hosted execution is separate from local workflow verification.

## Not selected

- Browser UI code and dependency installation stay unchanged. The scripts suite covers shared frontend installation, browser selection and independent outcomes after a Desktop build failure. Keep the browser UI gate in CI.
- Server images, browser E2E, lifecycle and server upgrades use separate deployment and recovery paths. The distribution list covers installed Desktop only.
- Engine code, bundled clients and their supported versions remain unchanged. The installation journey exercises PostgreSQL 17 and checks startup of all required bundled clients. No database engine version selection changes.
- No UI sources, API, verification agent or Windows installer logic changes. The Windows kit and its standalone check have no change-plan suite.

## Selection

The current parser accepts Debian 12 only among installed groups. As registration lands, add one `suite desktop-e2e-<suffix>` selector per remaining distribution from design.md before the final native runs. Require all eleven selectors in the implementation plan. Run `mise run test-change package-linux-desktop` on each Linux architecture and record executed rows separately from exclusions.

```tests
backend ./internal/lib/testplatform
suite desktop
suite desktop-e2e-debian-12
suite scripts
suite review-hooks
```
