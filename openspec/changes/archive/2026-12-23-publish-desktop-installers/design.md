# Design

## Context

See `proposal.md` for motivation. Today `.github/workflows/ci-release.yml` builds and tests Desktop in `build-desktop` (`ci-release.yml:537-600`) with placeholder version `VITE_APP_VERSION=0.0.2` (`ci-release.yml:570`), runs native and installed E2E jobs (`test-desktop-linux`, `test-desktop-session-gnome`, `test-desktop-windows`, `test-desktop-app-linux`, `test-desktop-app-windows`), and selects the real release version only in `determine-version` (`ci-release.yml:1468-1595`) after all 27 release-gate jobs pass.

After `determine-version` sets `should_release == 'true'`, `push-image` and `push-verification-image` run in parallel, merge multi-arch manifests, and feed `release` (`ci-release.yml:1839-1962`), which creates the GitHub Release with `gh release create` (`ci-release.yml:1962`) and attaches no assets.

`scripts/desktop_package.py` (`desktop_package.py:21-60`) already validates the unpacked build via `check_application()` (`desktop_package.py:29`), validates numeric `X.Y.Z` version syntax (`desktop_package.py:31-32`), fails on `makensis`/`nfpm` errors (`check=True`) or missing output (`Path.replace()`), and embeds the built version into each output filename:
- `Databasus-<version>-x64.exe` (`desktop_package.py:46`)
- `databasus-desktop_<version>_<arch>.<deb|rpm|pkg.tar.zst>` (`desktop_package.py:51`)

This change answers to root `AGENTS.md`, `.agents/skills/ci-and-docker-security/SKILL.md` (pinned GitHub Action SHAs, top-level read-only permissions, elevated permissions only on the publishing job), `.agents/skills/code-shape/SKILL.md` (typed Python functions and tests), and `.agents/skills/testing/SKILL.md`. It does not change `docs/architecture.md` because the release architecture (gate -> version selection -> parallel publication -> GitHub Release) stays intact.

## Goals / Non-Goals

**Goals:**
- Build and package all six Desktop installers using `needs.determine-version.outputs.new_version` in parallel with Docker image publication.
- Transfer the six installers from the build job to `release` using the workflow's existing bounded three-attempt artifact transfer anchors (`*upload-artifact-1..3` / `*download-artifact-1..3`).
- Fail before creating the GitHub Release if any expected versioned installer file is missing.
- Verify workflow gating, artifact transfer settings, and execution of the `Create GitHub Release` shell step locally with `suite scripts` and `mise run lint-workflows`.

**Non-Goals:**
- Changing when `determine-version` runs or removing the `0.0.2` pre-release E2E build.
- Re-testing the rebuilt release installers, generating checksum files, or signing binaries.
- Publishing alias/versionless duplicate files alongside versioned assets.

## Decisions

### 1. Build release installers in a dedicated post-gate job (`build-desktop-release`)

`build-desktop-release` runs on `namespace-profile-8vcpu-16ram-ubuntu-22-x64` (`needs: [determine-version]`, `if: ${{ needs.determine-version.outputs.should_release == 'true' }}`), inheriting the top-level `permissions: contents: read`. It reuses the existing anchors `*read-test-bootstrap`, `*install-desktop-tools`, `*setup-test-go-cache`, and `*download-backend-modules`, builds with `VITE_APP_VERSION="${{ needs.determine-version.outputs.new_version }}" mise run desktop:build`, packages all six installers into `temp/desktop/release`, and uploads that folder as artifact `desktop-release` via `*upload-artifact-1..3` with `ARTIFACT_COMPRESSION_LEVEL: '0'` (the installers are already compressed) and `ARTIFACT_TIMEOUT_MINUTES: '5'`.

- **Alternative rejected: compute the version before tests and reuse the `build-desktop` packages.** That requires changing `ci-pipeline`'s existing version-selection gate, handling version drift between commits, and refactoring the `0.0.1 -> 0.0.2` baseline/candidate upgrade test flow. Deferred until CI balancing and post-first-release upgrade tests are tackled separately.
- **Alternative rejected: build Desktop directly inside the `release` job.** That would force `release` (which holds `contents: write`) to run the entire Go/Node/Electron/NSIS/nfpm build toolchain and wait sequentially until both Docker manifest merges finish, increasing both privilege exposure and wall-clock time.

### 2. Keep versioned filenames and add a minimal `release <destination>` branch to `scripts/desktop_package.py`

In `scripts/desktop_package.py`, add a `release <destination>` CLI branch in `__main__` that clears and recreates `<destination>` itself (`shutil.rmtree(destination, ignore_errors=True)` then `destination.mkdir(parents=True, exist_ok=True)`) and calls existing `package()` for `("win32-x64", ("windows",))` and `LINUX_METHODS`.

- **Alternative rejected: add a separate `package_release` wrapper with duplicate version regex, metadata, and file-existence checks plus mocked unit tests.** `package()` (`scripts/desktop_package.py:29-59`) already checks `build.json` and `package.json` via `check_application()`, validates `X.Y.Z`, fails on packager errors or missing output, and writes the built version into each filename. The `release` job then enforces exact `${NEW_VERSION}` filenames via `test -f` before `gh release create`, so duplicate validation and a mocked unit test suite would add code without closing a real gap.
- **Alternative rejected: rename assets to versionless names (e.g., `Databasus-x64.exe`).** The website will include a version dropdown so users can download older releases; versionless names collide in a user's Downloads folder when downloading multiple versions. Because the static website already queries the GitHub Releases API to populate the dropdown, it learns both the latest release and exact asset download URLs from the same API response without needing versionless duplicates (which would double release storage and clutter the Assets list with 12 files).
- **Alternative rejected: six inline shell commands in `ci-release.yml`.** Inline commands duplicate the target/method matrix already defined in `LINUX_METHODS` (`scripts/desktop_package.py:18`) and require duplicating cleanup and path handling in YAML.

### 3. Explicit asset verification, execution-tested release step, and upload in `release`

`release` adds `build-desktop-release` to `needs` (leaving `publish-helm-chart` unchanged since Helm depends only on the server image). It downloads `desktop-release` into `temp/desktop-release` via `*download-artifact-1..3`, passes `NEW_VERSION: ${{ needs.determine-version.outputs.new_version }}` in `env:` on the `Create GitHub Release` step, explicitly lists all six expected versioned paths in a Bash array, verifies each file with `test -f`, and passes `"${ASSETS[@]}"` to `gh release create`. `release`'s `timeout-minutes` increases from `10` to `20` to accommodate bounded artifact downloads plus uploading six installers (~1 GB total).

Keeping `NEW_VERSION` in `env:` leaves the `Create GitHub Release` shell body free of `${{ ... }}` expressions so `scripts/release/tests/release_gate_test.py` can extract and execute the exact step in a temporary directory with a stub `gh` binary on `PATH` (matching `scripts/release/tests/release_image_push_test.py`), testing both the complete six-file pass case and missing/wrong-version failure cases.

- **Alternative rejected: pass a glob like `temp/desktop-release/*` to `gh release create`.** A glob can silently succeed with fewer than six files if one installer was omitted, or attach stray files. Explicit paths make any missing or wrong-version installer a hard failure before the tag and release are created.
- **Alternative rejected: check the `Create GitHub Release` step only with static regexes.** Because `release` never runs on PRs, `develop`, or manual runs, shell bugs (such as wrong quoting or failing to abort when a file is missing) would escape static text checks until a live `main` release.

## Risks / Trade-offs

- **Release rebuild is not re-tested after version bump** -> Low risk because `build-desktop-release` runs the exact same commit, pinned toolchain, `mise run desktop:build`, and `scripts/desktop_package.py` code already verified in `build-desktop` and all Desktop E2E jobs; only `VITE_APP_VERSION` changes from `0.0.2` to `X.Y.Z`.
- **Docker images can already be pushed if `build-desktop-release` fails** -> Matches the existing behavior when `merge-verification-image-manifest` or `release` fails; maintainers can fix the transient issue and rerun failed jobs in the same workflow run to complete the GitHub Release.
- **Uploading six ~100–250 MB files in `release` takes longer than a notes-only release** -> Mitigation: raise `release` `timeout-minutes` to `20` and use `ARTIFACT_COMPRESSION_LEVEL: '0'` when transferring pre-compressed installers between jobs.
