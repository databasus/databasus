# Design

## Context

See proposal.md for the intended outcome. Root AGENTS.md governs packaging, CI and verification. backend/AGENTS.md applies to shared test platform rules. Keep application files separate from private profiles as required by docs/architecture.md:31,334-338. No application architecture or screen changes.

## Goals / Non-Goals

**Goals**

Package once per version, format and architecture. Run the same installed journey on every system. Retain the existing opt-in command and require all results before release.

**Non-Goals**

No cross-architecture emulation, extra test tiers, distribution-specific application builds or changes to the backup format.

## Decisions

### Share Linux packaging

scripts/desktop_package.py:16-65 already validates the build and stages a private copy, then hardcodes DEB and amd64. Keep staging, the launcher, menu and Windows branch. Use one pinned [nFPM configuration](https://nfpm.goreleaser.com/docs/configuration/) with per-format dependencies and the actual installation method. Replace manual DEB assembly after checking parity. Maintaining two writers would duplicate ownership, version and dependency handling.

Keep `mise run desktop:deb` defaulting to x64. Accept a Linux target for DEB and RPM and only x64 for Pacman. Use the existing checks in scripts/desktop_build.py:49-72. Check installed architecture and package revision with the native manager. The app displays X.Y.Z even if the package manager adds a release suffix. Preserve root ownership, executable modes and the existing amd64 DEB filename.

Use RPM dependency capabilities common to dnf and zypper where package names differ, including the provider of libX11-xcb.so.1. Install on minimal systems before adding driver tools so a test dependency cannot hide an application dependency. Keep host Xvfb and the scoped container sandbox from scripts/desktop/debian.py:23-51,68-89. Never relax repository signature checks, host policy or Chromium isolation.

Ship a DEB profile for the exact installed executable where [Ubuntu user namespace restrictions](https://documentation.ubuntu.com/release-notes/24.04/) apply. Load and remove it through compatible package hooks. Check older parsers and systems without active AppArmor. Exercise the installed path as an ordinary user on a disposable Ubuntu host with restrictions enforced. Container startup alone tests the host kernel under Docker policy. Leave graphical login integration to stage 18.

### Share distribution selection

Use backend/internal/lib/testplatform/groups.json:42-46 as the only distribution list. Register one literal suite per release with its supported platforms. Add optional manager and image reference fields to the strict group record in backend/internal/lib/testplatform/groups.go:13-18,47-52. Require both for installed Linux suites. Derive format from manager and the opt-in selector names in scripts/test_plan.py:35-36 from those entries. A separate list would duplicate registration and leave the CI reader unable to recognize generated names.

Keep the existing duplicate and unknown-suite checks, platform exclusions and generated table. Use the same literal names for direct selection and CI matrix rows. The existing preflight rejects excluded groups and binds the selection to the job, revision, native platform and exact suite (scripts/ci/ci_selection.py:34-94). Keep platform policy in the registry. Resolve image pins by reference and extend offline verification to each registered release and architecture, including rolling snapshots. Apply docs/how-to-upgrade-deps.md:23-36,47-56,137-139 to tool locks and images. Signed repository packages can still change after the base image is pinned.

| Suite suffixes | Manager | Format | Native rows |
| --- | --- | --- | --- |
| ubuntu-22-04, ubuntu-24-04, ubuntu-26-04, debian-12, debian-13 | apt | DEB | 10 |
| fedora-45, rocky-10, almalinux-10, centos-stream-10 | dnf | RPM | 8 |
| opensuse-tumbleweed | zypper | RPM | 2 |
| arch | pacman -U | Pacman | 1 |

### Reuse both installations and both restores

scripts/desktop_e2e_debian.py:17-55 exports only x64 assets and packages each run. For each architecture, select the matching assets and build the baseline A (0.0.1 at the pinned revision) and candidate B (0.0.2 at the candidate revision) once. Package each required format once. Keep the existing local build and DATABASUS_DESKTOP_APP paths. Store packages outside suite directories for the duration of the run. CI uses the downloaded pair directly. Pass two package paths to the same installed scenario in every case.

Share scripts/desktop_e2e_debian.py:56-105 across managers. Vary system preparation, installation, metadata query and removal. Pass the expected method from the selected distribution into desktop/tests/installed.mjs:54,148 so the UI cannot supply its own expected value. Keep the two clean installations, independent PostgreSQL and MinIO fixtures, archive, key and both comparisons. A second startup-only branch would hide distribution-specific restore failures.

### Release fixtures after each distribution

The runner executes installed suites sequentially (scripts/testing/desktop_runs.py:97-116). Waiting for final cleanup would leave each suite's PostgreSQL, MinIO and second installation running. Give each suite its own credentials, volumes, working directory and network named by run and suite. Use e2e/browser/network_subnet.py:10-39 for a random /24 within 10.160.0.0/11, retrying only address overlap as required by docs/testing.md:110.

Reuse the label-based removal loop in scripts/testing/test_execution.py:234-253. Label each container, network and volume with a suite-specific `databasus.test-run` value that includes the run ID and the common `databasus.test-root-run` value. In the runner's existing cleanup block (scripts/testing/desktop_runs.py:144-151), remove only that suite's resources before deleting its directory, even on failure or interruption. Report cleanup errors as failures. Keep the final run-wide sweep for leftovers.

### Gate release

.github/workflows/ci-release.yml:506-563,1339-1340 couples the build, Debian check and Windows handoff. The Windows job consumes only the installer kit. Once the build supplies it, waiting for Debian would delay Windows diagnostics and require a special Linux job.

```text
Ubuntu x64 build --> Linux matrix (21 native checks) --+
                 --> Windows x64 ----------------------+--> release gate
```

Upload one artifact per format and architecture containing A and B, plus the existing Windows kit separately. Download each named artifact from the current run with the pinned [download action](https://github.com/actions/download-artifact/blob/9000827ccba6bdab643e8b6fd33ac0654aef8333/action.yml#L42-L46). Its default integrity check covers transfer. Keep build validation in packaging and installed version, architecture and method checks in the journey. A separate checksum manifest and repeated journeys for each input path add no installation coverage.

Derive one matrix from the registry and validate exact membership before dispatch. A count alone can hide a duplicate. Keep the existing native architecture check, job selection, frontend setup and test-group runner. Disable matrix fail-fast, tolerate no failures and require the build, Linux matrix and Windows job before version selection. Manual develop runs verify without publishing.

scripts/run_tests.py:25-40,135-136 dispatches only the named Debian group. Dispatch every selected installed group. Use the existing suite log and the two successful comparisons in scripts/desktop/orders.py:64-67 to confirm completion. Fail the command if any selected installation lacks either comparison, even if dispatch was skipped or the child exited zero. Report the fields in the [CI requirement](specs/ci-pipeline/spec.md#requirement-require-the-complete-linux-package-matrix) with the existing run and suite output.

## Risks / Trade-offs

- Cross-distribution RPM dependencies or missing runtime libraries can prevent startup. Verify with a clean install and both restores on each target.
- Native arm64 or AppArmor access may be unavailable locally. Record missing evidence explicitly and leave the corresponding verification incomplete until exercised on suitable hosts.
- Repeating the journey costs runner time. Keep every check and record durations before considering scheduling changes.

## Migration Plan

Switch local selection, packaging and CI together after Debian parity and the native checks. Existing commands and profiles remain valid. Reverting the change restores the prior packaging and CI definitions without migrating user data.
