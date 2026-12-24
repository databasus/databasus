# Design

## Context

See `proposal.md` for motivation and scope. Current implementation state:

- `scripts/desktop_build.py:13-14` pins `BASELINE_REVISION = "ccc02560c1b6b6370fb15815dc5c53eeacbbf44c"`, `BASELINE_VERSION = "0.0.1"` and `CANDIDATE_VERSION = "0.0.2"`. `scripts/desktop_e2e_linux.py:21-58` exports that commit with `git archive`, rebuilds it from scratch, and pairs it with the candidate.
- `scripts/desktop/installation.py:133,177-181` selects the older package with lexicographical `min(packages)` and checks `/opt/databasus/build.json` against `BASELINE_REVISION` / `BASELINE_VERSION` or `HEAD` / `CANDIDATE_VERSION`. `scripts/desktop_session_gnome.py:12,170` imports `CANDIDATE_VERSION` to locate `databasus-desktop_{CANDIDATE_VERSION}_amd64.deb`. `scripts/desktop/orders.py:9-74` starts external PostgreSQL 17 and MinIO containers on a private Docker network for Linux package tests.
- `scripts/desktop_e2e_windows.py:11-35` stages only `Databasus-0.0.2-x64.exe` plus `node.exe` (verified from `mise.lock`) and `playwright-core`. `scripts/desktop_e2e_windows.ps1:53-107` creates one local user, silently installs `0.0.2`, runs `backup`, tests replacement and uninstall while running (with a decoy `postgres.exe`), reinstalls `0.0.2`, and runs `recover` under the same user profile.
- `desktop/tests/installed.mjs:11-23,151-198` drives sign-up, sign-in and archive import via Playwright UI selectors, while workspace creation, storage creation, database creation, backup scheduling, backup restoration and archive creation/download call `/api/v1/...` directly through `workspace.getApi(page)` (`desktop/tests/workspace.mjs:18-56`). `desktop/tests/windows.mjs:11-67` uses local storage and a 2-row table (`notes`) rather than `desktop/tests/orders.sql`.
- `scripts/check_image.sh:89-100` runs `docker exec "$container_name" ./main --list-admins` against an empty instance with no registered administrator. Password sign-in is `POST /api/v1/sessions` (`backend/internal/modules/users/internal/httpapi/sign_in_handler.go:10`).
- `backend/README.md:9` requires a running PostgreSQL instance for database CLI commands such as `--list-admins` and `--new-password`, while `docs/architecture.md:340` stops Desktop's embedded PostgreSQL when the Desktop launcher exits.
- Starting with `v3.85.0`, GitHub Releases publishes all six Desktop installers (`Databasus-<ver>-x64.exe`, `databasus-desktop_<ver>_amd64.deb`, `databasus-desktop_<ver>_arm64.deb`, `databasus-desktop_<ver>_amd64.rpm`, `databasus-desktop_<ver>_arm64.rpm`, `databasus-desktop_<ver>_amd64.pkg.tar.zst`).

This design is constrained by root `AGENTS.md` (no compatibility shims when deleting replaced code, never log secrets or tokens, pinned tools, English repository artifacts), `.agents/skills/code-shape/SKILL.md` (domain naming, typed Python functions, blank-line grouping), and `docs/testing.md` ("Which tests to keep", real application behavior, isolation without fixed shared names). No Go application architecture changes, so `docs/architecture.md` needs no update.

## Goals / Non-Goals

**Goals:**
- Replace the synthetic `0.0.1` baseline rebuild with the latest published GitHub Release installers (`v*` with all six Desktop assets) and a strictly higher numeric candidate version across Linux, GNOME session and Windows checks.
- Exercise candidate Desktop workflows (sign-in, verifying workspace/storage/schedule/backup, local archive storage creation, archive creation/download, restore dialog, master key re-export on reinstall, onboarding recovery import) through visible UI interactions on both Linux and Windows via one shared driver (`desktop/tests/installed.mjs`).
- Exercise the installed server CLI (`--list-admins` and `--new-password` + login verification) on default profiles for Linux Desktop, Windows Desktop and Docker images.
- Give Windows x64 Desktop E2E the same lifecycle and cross-user S3 recovery proof as Linux without introducing Docker or WSL2 on Windows Server 2022.

**Non-Goals:**
- Rebuilding `ci-release.yml` job topology, names or parallelism (handled in `02-streamline-ci-workflow-and-critical-path`).
- Changing `e2e/browser/` black-box boundaries.

## Decisions

### 1. Discover and verify the latest published Desktop release instead of building `0.0.1`

- **Decision:** Add `scripts/desktop/release_baseline.py` to locate the newest GitHub Release (`vX.Y.Z`) carrying all six Desktop installer assets, with an optional `DATABASUS_DESKTOP_BASELINE_VERSION` override for offline or pinned runs. Resolve the tag's dereferenced commit SHA without requiring pre-fetched local tags (because CI checkouts use shallow `fetch-depth: 1`): query the GitHub Git Refs/Tags API (dereferencing annotated tag objects to their commit SHA) or `git ls-remote origin refs/tags/vX.Y.Z^{}` with fallback to `refs/tags/vX.Y.Z`. Download each required release asset using the existing `download_verified_artifact` helper in `scripts/release/artifact_download.py` against the release asset's SHA-256 digest from GitHub Releases. Compute the candidate test version as `<major + 1>.0.0` so `dpkg`, `rpm`, `pacman` and NSIS always perform a real upgrade. Write a small `versions.json` metadata file (`baseline_version`, `baseline_revision`, `candidate_version`, `candidate_revision`) into each package directory (`deb-*`, `rpm-*`, `pacman-*`, `windows-e2e`) so the 21 Linux package runners, `scripts/desktop_session_gnome.py` and the Windows runner consume exact versions and revisions without re-querying GitHub Releases or relying on lexicographical sorting (`min(packages)` breaks for `9.x.y` vs `10.0.0`). Delete `BASELINE_REVISION`, `BASELINE_VERSION` and `build_baseline`.
- **Alternatives rejected:**
  - *Keep `BASELINE_REVISION` and periodically bump it by hand:* Still rebuilds Desktop twice in CI, drifts behind real releases, and never validates the actual installers published to users.
  - *Keep `CANDIDATE_VERSION = "0.0.2"`:* Fails immediately because `0.0.2 < 3.85.0`, causing `apt`, `dnf`, `zypper` and `pacman` to reject or treat the upgrade as a downgrade.
  - *Resolve tag SHA with local `git rev-list -n 1 vX.Y.Z`:* Fails in CI where `actions/checkout` defaults to `fetch-depth: 1` without tags.

### 2. Drive candidate interactions through UI clicks while keeping pre-upgrade baseline seeding on API

- **Decision:** Delete `desktop/tests/windows.mjs` and remove the `isWindows` branch in `desktop/tests/installed.mjs`, passing platform inputs (PostgreSQL host/port, S3 endpoint, exchange directory, launcher executable path, installed server binary path, baseline/candidate versions and method) as JSON stdin to `desktop/tests/installed.mjs`. Refactor `desktop/tests/workspace.mjs` and `desktop/tests/installed.mjs` so all candidate stages (`upgrade`, `reinstall`, `recover`) drive visible Playwright UI controls instead of direct `/api/v1/...` writes: sign-up, sign-in, verifying workspace/storage/schedule/backup in the UI, opening and submitting the restore dialog, creating local storage for Databasus archives through the storage form, creating and downloading the `.dbbackup` archive, re-exporting the master key during `reinstall` to assert it matches the original exported key, and importing the archive + key on the onboarding recovery screen. Keep pre-upgrade seeding on the *previous* published release (`register` stage: creating the initial workspace, S3 storage, PostgreSQL database and scheduled backup, and exporting the initial master key) on HTTP API calls after UI sign-up so future UI wording changes on `HEAD` do not break against the older release.
- **Alternatives rejected:**
  - *Click through the full workspace/storage/database wizard on the previous published release too:* Breaks whenever a branch changes wizard labels or step order in `HEAD`, because the previous release renders the older UI until after merge.
  - *Keep `desktop/tests/windows.mjs` alongside `installed.mjs`:* Duplicates ~100 lines of UI automation once Windows runs the same four stages against PostgreSQL 17 and S3.

### 3. Run Desktop CLI checks inside `recover` while Desktop is running, and Docker CLI checks in `scripts/check_image.sh`

- **Decision:**
  - On **both Linux Desktop and Windows Desktop**, run the installed CLI verification **at the end of the `recover` stage**, inside `desktop/tests/installed.mjs` **while the installed Electron launcher and its embedded PostgreSQL server are running** (`backend/README.md:9` requires a live PostgreSQL server, which stops when Electron exits). After the recovered S3 backup restore succeeds, `installed.mjs` runs the installed server binary (`/opt/databasus/resources/databasus` on Linux, `<installDir>\resources\databasus.exe` on Windows) as the current ordinary user **without `--desktop-profile`** (testing default profile auto-discovery): assert `--list-admins` prints the original owner email, execute `--new-password=<rotated> --email=<owner>`, clear session cookies in the open window, and verify through the UI sign-in form that the old password is rejected and the rotated password succeeds. Running this at the end of `recover` keeps the saved `.dbbackup` archive at its unrotated password across `upgrade` and `reinstall` and proves CLI recovery on the clean recovered installation. Keep all passwords out of printed output.
  - On **Docker** (`scripts/check_image.sh`), after the existing healthcheck and `index.html` checks, create a temporary administrator via `POST /api/v1/users`, run `docker exec "$container_name" ./main --list-admins` asserting that email is printed, run `docker exec "$container_name" ./main --new-password=... --email=...`, and verify `POST /api/v1/sessions` returns HTTP 401 for the old password and HTTP 200 for the new password.
- **Alternatives rejected:**
  - *Run Desktop CLI commands after Playwright closes Electron:* Fails with PostgreSQL connection refused because Desktop stops its embedded PostgreSQL when the launcher exits.
  - *Rotate the password during `upgrade` (before `reinstall` and `recover`):* Forces `reinstall` and `recover` to track mismatched passwords between the live database and the saved `.dbbackup` archive.
  - *Add `docker exec` inside `e2e/browser/scenarios/`:* Violates `browser-e2e`'s black-box requirement (`openspec/specs/browser-e2e/spec.md:9-11`), which forbids reaching into the container outside HTTP and browser surfaces.

### 4. Use a minimal disk-backed Node.js S3 server and a second clean Windows user for Windows 1-to-1 parity

- **Decision:** Add `desktop/tests/local-s3.mjs`, a small filesystem-backed HTTP S3 server run by the already-staged `node.exe` on `127.0.0.1:<ephemeral-port>` with its root directory under `C:\<task>\s3\` outside both Windows user profiles. It verifies that incoming `Authorization` headers carry `Credential=<accessKey>/` for the generated test credentials (real AWS SigV4 HMAC signing is already tested by `test-backend-windows (storage-providers)`) and implements the path-style S3 operations Databasus uses (bucket head/location/versioning/list, object put/get/head/delete, multipart upload create/part/complete/abort). Verify `local-s3.mjs` against the real Databasus backend in `desktop/tests/local-s3.test.js` (using `withBackend` as in `desktop/tests/backend.test.js`, executed by `suite desktop`). `scripts/desktop_e2e_windows.ps1` orchestrates the exact Linux journey using `desktop/tests/installed.mjs`:
  1. Start the local PostgreSQL 17 fixture (seeded with `desktop/tests/orders.sql`, matching Linux) and `local-s3.mjs` under `C:\<task>`.
  2. Create ordinary User A, silently install latest release A (`Databasus-<prev>-x64.exe`), run `register` (UI sign-up, API seeding + S3 backup of `orders`, API export of the initial master key), and verify the encrypted object exists in `C:\<task>\s3\backups`.
  3. Start Desktop as User A, silently upgrade to candidate B (`Databasus-<cand>-x64.exe`) while running (with unrelated `postgres.exe` decoy untouched), and run `upgrade` (UI sign-in, UI catalog verification, UI restore into `upgraded`, full `orders.sql` snapshot comparison, UI local storage + Databasus archive creation/download).
  4. Start Desktop as User A, remove B via `Uninstall.exe /S` while running (decoy untouched), and verify User A's `desktop.json`, `secret.key`, local backup, neighboring file and `C:\<task>\s3\backups` objects are byte-identical.
  5. Reinstall B, verify retained files, and run `reinstall` UI stage (UI sign-in, catalog verification, UI master-key re-export verifying equality with the original key, and UI archive download check).
  6. Create clean ordinary User B (empty `%LOCALAPPDATA%\Databasus`), supply only the saved `.dbbackup` archive and master key, and run `recover` (UI temporary admin sign-up, UI onboarding archive + key import, UI sign-in as original owner, UI catalog verification, UI restore of S3 backup into `recovered`, full `orders.sql` snapshot comparison, and installed `databasus.exe` CLI `--list-admins` + `--new-password` + UI sign-in check while Desktop is running).
  7. Silently remove B (`/S /REMOVE`) and clean up both local accounts, profiles, scheduled task, and `C:\<task>`.
- **Alternatives rejected:**
  - *Enable WSL2 + Docker + MinIO on `test-desktop-windows`:* `test-desktop-windows` runs on Namespace `windows-2022` without WSL2; enabling WSL2 would drastically slow the job and duplicate the container setup already tested by `test-backend-windows (storage-providers)`.
  - *Bundle a third-party `minio.exe` binary:* MinIO no longer publishes free maintained Windows binaries, and adding another binary adds external pin/maintenance burden.
  - *Keep Windows recovery inside User A's profile with local storage:* Cannot verify clean-machine onboarding recovery of an existing backup, leaving a real gap between Linux and Windows.

## Risks / Trade-offs

- **[GitHub API rate limit or network blip when fetching latest release installers]** -> Use `GH_TOKEN` / `GITHUB_TOKEN` when present in CI, query GitHub Releases once during packaging (`build-desktop`) and propagate `versions.json` with the downloaded release packages so downstream runners do not re-query GitHub, and fail loudly on missing assets or SHA mismatch without silently substituting an old build.
- **[`local-s3.mjs` S3 protocol edge cases with `aws-sdk-go-v2`]** -> Exercise `local-s3.mjs` directly against the real Databasus backend in `desktop/tests/local-s3.test.js` under `suite desktop` on Linux so any `aws-sdk-go-v2` XML or header mismatch fails locally before hitting the Windows CI runner.
- **[Windows Server 2022 interactive session timeout with two users and upgrade]** -> `test-desktop-windows` currently has `timeout-minutes: 12`; adding upgrade and a second user adds ~3–4 minutes, so raise the Windows script deadline and CI timeout to 18 minutes while keeping cleanup unconditional in `finally`.

## Migration Plan

No production data migration is required. Once implemented:
1. Delete `BASELINE_REVISION`, `BASELINE_VERSION`, `build_baseline` and `desktop/tests/windows.mjs` completely (no fallback shims).
2. Update `docs/testing.md` sections for Linux Desktop packages and Windows Desktop installation to document the GitHub Release baseline, candidate version selection, installed CLI checks, and Windows local S3 + second-user recovery.
