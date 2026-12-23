# Proposal

## Why

Databasus Desktop already builds and passes automated installation tests in release CI for Linux (`deb`, `rpm`, and `pacman`) and Windows (`exe`). However, those builds use a placeholder version (`0.0.2`), and the final `release` job in `.github/workflows/ci-release.yml` creates a GitHub Release with changelog text only. No Desktop installer is attached to the release.

As a result, users cannot download Desktop installers from GitHub Releases when a new Databasus version is published.

## What Changes

Extend the release pipeline so each Databasus release builds and attaches all six Desktop installers with the selected release version:

- Add a `build-desktop-release` job in `.github/workflows/ci-release.yml` that runs after `determine-version` selects a release (`should_release == 'true'`), in parallel with Docker image publication. It builds Desktop with `VITE_APP_VERSION=<new_version>`, packages all six installers into one directory via a minimal `release <destination>` branch in `scripts/desktop_package.py`, and uploads them as a short-lived workflow artifact.
- Attach these six versioned installers to the GitHub Release created by the `release` job:
  - `Databasus-<X.Y.Z>-x64.exe`
  - `databasus-desktop_<X.Y.Z>_amd64.deb`
  - `databasus-desktop_<X.Y.Z>_arm64.deb`
  - `databasus-desktop_<X.Y.Z>_amd64.rpm`
  - `databasus-desktop_<X.Y.Z>_arm64.rpm`
  - `databasus-desktop_<X.Y.Z>_amd64.pkg.tar.zst`
- Make `release` depend on `build-desktop-release` and verify that all six expected versioned files exist before invoking `gh release create`, so any missing or failed installer stops GitHub Release creation.
- Add a brief Desktop installers section to the generated release notes and raise the `release` job timeout to allow uploading all six files.
- Keep existing pre-release Desktop tests (using `0.0.2`), version selection timing, Docker image publication, Helm chart publication, and manual verification-only runs unchanged.
- Extend `scripts/release/tests/release_gate_test.py` and `scripts/release/tests/artifact_transfer_test.py` to check gating, artifact transfers, and real execution of the `Create GitHub Release` shell step against a stub `gh` binary.

**Limits and accepted trade-offs:**
- Because `build-desktop-release` runs in parallel with Docker image publication, a failure in `build-desktop-release` can leave Docker images (and the Helm chart) published while GitHub Release creation stays blocked until the failed jobs are rerun. This matches how a failure in `merge-verification-image-manifest` behaves today.
- Release installers are rebuilt from the same tested commit after version selection rather than reusing the `0.0.2` test packages, so the rebuilt versioned installers are not re-run through the automated installation tests (only single-package build metadata and existence of the six expected versioned files are verified before upload). No SHA-256 manifest, draft release verification, or code signing is added here.
- Asset filenames include the release version so a version selector on the website can download older versions without colliding filenames. As a trade-off, there is no fixed unversioned download URL for the latest release, so clients discover the latest release and asset URLs through the GitHub Releases API.

**Out of scope:**
- Website download links, version dropdown, or user-facing installation/uninstall documentation (`website/`, `README.md`).
- CI job balancing or splitting Desktop builds across platforms.
- Early candidate version calculation before tests.
- Automated upgrade tests against the previously published GitHub Release (planned after the first public release ships).
- Checksum manifests, provenance attestations, draft-release verification, or Windows/Linux installer signing.

## Capabilities

### New Capabilities

### Modified Capabilities
- `ci-pipeline`: Require release CI to build all six Desktop installers with the selected release version after the release gate passes and attach them to the GitHub Release, blocking release creation if any installer is missing or fails.

## Impact

Change baseline: 00bb259cca5a7d7d09eba48f74576f31060509b0

Owned paths:
- .github/workflows/ci-release.yml
- scripts/desktop_package.py
- scripts/release/tests/release_gate_test.py
- scripts/release/tests/artifact_transfer_test.py

- **Affected files:**
  - `.github/workflows/ci-release.yml`: add `build-desktop-release` job; update `release` job to download the release installers, verify all six files, mention Desktop in release notes, and pass all six files to `gh release create`.
  - `scripts/desktop_package.py`: add a `release <destination>` CLI branch that clears and recreates `<destination>` and calls `package()` for all six release target/method pairs.
  - `scripts/release/tests/release_gate_test.py`: gate, permission, and workflow contract checks for `build-desktop-release`, plus executing the `Create GitHub Release` step with a stub `gh` binary for both complete and missing-asset cases.
  - `scripts/release/tests/artifact_transfer_test.py`: register `build-desktop-release` and `release` artifact transfers under the shared retry-transfer assertions.
- **Estimated size:** ~120 handwritten added/replaced lines across workflow, Python packaging CLI branch, and Python tests (excluding OpenSpec artifacts).
- **Module guides:** Answers to root `AGENTS.md` (and `.agents/skills/ci-and-docker-security/SKILL.md`, `.agents/skills/code-shape/SKILL.md`, `.agents/skills/testing/SKILL.md`). No files under `backend/`, `frontend/`, `website/`, or `assets/readme/` change.
- **Breaking changes:** None.
