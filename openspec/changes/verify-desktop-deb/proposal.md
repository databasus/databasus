# Proposal

## Why

Today CI builds an unpacked Desktop app. Its window tests can pass even if the Debian package omits a library, an upgrade loses access to encrypted backups or uninstall removes the owner's data. A user who loses a computer also needs proof that a saved Databasus archive, the separately exported master key and remote backups suffice to recover on a clean machine.

## What Changes

- Keep the interface and backend versions aligned for each versioned unpacked application. Package one completed Linux x64 build per invocation. The test runner builds the older application A from a pinned revision and uses the unpacked candidate B supplied by CI or built locally. It packages each once, then upgrades A to B through apt. Check the installed version and package type in the window.
- Run one end-to-end scenario on two disposable Debian 12 systems. On the first, register, schedule an encrypted PostgreSQL 17 backup to MinIO, upgrade, restore and verify the database, save a new Databasus archive, then remove and reinstall B. Check that the owner's data and unrelated files survive.
- On the second, install the same B directly and register through the interface. Recover the first installation using the archive and key. Restore the original remote backup again into a different empty database and compare both results with the source. Each system has one ordinary user's installation.
- Make this check selectable locally and mandatory in release CI. Use the same temporary B package for every installation in a run. Reproduce a failure by rebuilding the same revisions. CI retains no test DEBs. Keep the existing native Desktop tests separate.

## Capabilities

### New Capabilities

- `desktop-package-e2e` verifies the installed application through upgrade, reinstall and recovery on another machine.

### Modified Capabilities

- `desktop-distribution` adds a versioned Debian package with declared dependencies and persistent user data.
- `local-development-workflow` adds an explicit installed-package group and its preparation, reporting and cleanup.
- `change-test-plans` selects that group independently of native Desktop tests.
- `ci-pipeline` requires the native amd64 Debian result before release version selection and publication. Every existing two-architecture check remains required on both architectures.

## Impact

The root AGENTS.md governs Desktop, scripts, E2E and CI. The platform selection entry also follows backend/AGENTS.md. Use the existing frontend build, Playwright and public API. No new UI, HTTP operations, schema changes or breaks to existing callers, builds or selectors.

Estimate about 650 handwritten additions across packaging and version delivery (100), Debian setup (120), the window and database scenario (260), runner and CI integration (90), tests and guidance (80). This excludes OpenSpec, generated output and locks. The owner explicitly approved one change even above 500 additions for this feature.

Size rationale: Reuse the unpacked build checks, runner cleanup, window actions and CI checks. The group owns its temporary packages and needs no package exchange format. Two machines cover both fresh install and recovery. Removing either restore would leave upgrade or loss of the original computer untested. The scenario and release check must cover the same packaged build.

Out of scope are retaining or importing test DEBs, cross-run byte comparisons, public distribution, downloading past releases, update notifications, rollback, other platforms, desktop session integration, a generic installer framework, a distribution matrix and changes to review tooling.
