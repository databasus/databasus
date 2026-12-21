# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Installed A, upgrade to B and reinstallation | Debian scenario, first machine | An unpacked build hides missing dependencies, incorrect metadata and owner data lost on upgrade or removal. |
| Direct B installation and recovery | Debian scenario, second machine | Access to the old home or a stale archive can conceal missing credentials and catalog entries. |
| Packaging, version injection and application staging | Script build checks, native Desktop, real DEBs | A stale or wrong-target build can pass packaging or trigger repeated UI reloads. |
| Shared window actions and frontend preparation | Native Desktop, browser UI, runner fixtures and the installed scenario | Sign-in, archive import, restoring a scheduled backup or shared dependency ordering can regress. |
| Selector, platform row, generated table and reports | Backend platform checks, script and review-hook suites | Local selection can diverge from CI or accidentally expand the full run. Both plan readers use the same grammar. |
| Docker resources, lock, diagnostics and interruption | Script runner checks and a live interrupted group | Empty results can pass or a failed run can leave private data and services behind. |
| Release workflow and guides | Workflow lint, script release checks, table check and documented group command | A missing prerequisite can permit release without Debian coverage or rebuild a different B. |

### Installed journey

Use a native Linux x64 host with Docker, Xvfb, xauth and the pinned tools. Run `mise run test-group desktop-smoke-debian-12` through the shared runner. During implementation inspect the last completed stage. No partial run can satisfy the group. For standalone packaging, run `VITE_APP_VERSION=0.0.2 mise run desktop:build linux-x64` and `mise run desktop:deb`. Verify one matching package is produced without preparing A or starting services. Inspect its metadata and installed paths. Keep the task hidden in the development command inventory.

1. Inspect both real packages. Require two different application revisions, the same package name, amd64, increasing versions and matching embedded identities. Verify that minimal Debian accepts each clean installation through apt with declared dependencies. Verify no system database clients or checkout are available. Confirm that the installed executable, icon and menu entry belong to the package. Verify the menu targets the renamed executable at `/opt/databasus/databasus-desktop` and the unpacked executable stays named `electron`. Launch that installed path for both versions without version, method or `ELECTRON_FORCE_IS_PACKAGED` overrides. Require `app.isPackaged` to be true. Require a visible sandboxed window under the ordinary account and verify the renderer isolation in design.md.
2. Register A's first owner through the UI. Export the key to private storage outside the home. Record the workspace, MinIO destination, source and schedule. Capture the source structure and values, enable encrypted scheduled backups and wait for a completed remote copy. Assert `backup.encryption === "ENCRYPTED"` on the completed logical backup before using its ID for either restore. Preserve the exact ID and confirm the object exists. Do not trigger this backup manually.
3. Quit completely. Upgrade in the same container and confirm the installed and displayed B version, backend version and installation type. Check A's identity before upgrade too. Require the previous account to sign in and retain the workspace, storage, schedule and backup. Restore by ID to the first empty target. Compare schema, rows ordered by key, view and function definitions and results, indexes and sequence state with the original snapshot.
4. Trigger a new Databasus backup on B after the A copy appears in the catalog. Require a completed local copy of that specific archive. Download it separately from the key. Place an unrelated file beside the local copy. With the window and services stopped, remove the package. Check that executable and menu entry disappeared, and compare the profile, key, local copy, neighboring file and existing MinIO objects before reinstalling. Reinstall B and verify the owner can still open the workspace, access the catalog and download the retained copy. Export the active master key again through the API and require byte equality with the separately saved A key. Compare in memory and report only a generic failure on mismatch. Never print either key. Stop the first Desktop installation completely.
5. On a clean second Debian, install B directly from the same temporary file. Complete first registration through the window with different credentials. Import through the UI using only the archive and separately saved key. Sign in as the original owner. Verify the workspace, storage, schedule and original ID. Restore from MinIO to the second empty target using recovered settings. Repeat the complete data comparison. Verify that no first-machine home or service is required.
6. Verify cleanup on completion, on a stopped application before the last stage and on an interrupt while the first window and services are live. Check the nonzero results for failure and interruption, safe diagnostics, lock ordering, absence of owned processes, display, containers, networks and private files, and preservation of any supplied unpacked application, a neighboring resource and the shared test database.

### Selection and release checks

Extend existing runner fixtures for the opt-in selection and saved CI group. Check native Linux x64 inclusion, exclusions elsewhere, no implicit full-run membership and independent native and packaged groups. Extend the supplied-build fixture in scripts/testing/tests/runner_linux_test.py:474-495 with a candidate having the current revision, correct target and launch files but no recorded version. Run the Debian group with this candidate and separately with missing CI input. In both cases require a nonzero preparation result naming the cause, no B rebuild and no package installation. Reuse existing supplied-build checks for the native target and revision. Require empty and incomplete runs to fail even when a child exits successfully. Use the live journey for the package lifecycle and cleanup checks.

Reproduce CI locally with `VITE_APP_VERSION=0.0.2 mise run desktop:build` followed by `DATABASUS_DESKTOP_APP="$PWD/temp/desktop/linux-x64" mise run test-group desktop-smoke-debian-12`. For all three versioned unpacked targets, exercise the staged entry up to backend handoff in the packaging tests. Check that the recorded version reaches Electron and the backend environment with no injected DEB marker. Check the ordinary unversioned build retains its original startup. Launch the supplied versioned unpacked Linux x64 application via `DATABASUS_DESKTOP_APP="$PWD/temp/desktop/linux-x64" mise run test-group desktop` and verify matching displayed and API versions and the development installation type in the window test.

Check that the job supplies its x64 output to one required group invocation. Verify the scenario packages B once and uses that output for all three installations. Check the release prerequisites, unchanged branch and manual-run rules and absence of test package uploads. Require native amd64 only for Debian on both events. Verify the workflow checks reject a missing Debian dependency, a wrong runner and any missing architecture from a previously dual-architecture suite. A local workflow check does not establish a hosted CI result.

Task 2.1 adds `suite desktop-smoke-debian-12` to Selection alongside the existing selectors when scripts/test_plan.py accepts it. Until then the proposal must parse against the existing grammar. Require the new selector before the final `mise run test-change verify-desktop-deb`. Leave `DATABASUS_DESKTOP_APP` unset to exercise fresh local preparation and record the actual hosts, packages, verification and remaining limits.

## Not selected

- Other distributions, Windows and arm64 installed applications have no package in this change. Check the existing full build and platform decisions without claiming native execution there.
- The package journey uses PostgreSQL 17 and MinIO. No engine implementation, tool inventory or storage protocol changes. Other engine versions and cloud provider suites cannot exercise package replacement.
- No server image, backend module behavior, browser E2E controller, UI source or frontend test tooling changes. Server upgrade, browser E2E, lifecycle and frontend unit suites do not run the installed application. The selected browser UI checks exercise shared dependency preparation.
- Session integration, release downloads and publication remain separate work. The workflow tests cover the release dependency without pushing.

## Selection

```tests
backend ./internal/lib/testplatform
suite desktop
suite browser-ui
suite scripts
suite review-hooks
```
