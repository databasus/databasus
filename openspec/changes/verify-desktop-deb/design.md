# Design

## Context

The Ubuntu builder selects one or all targets and writes a completion record last (scripts/desktop_build.py:13-49, desktop/build.js:27-86). The existing CI build sits inside the x64 script job (.github/workflows/ci-release.yml:459-509). Native Desktop tests launch unpacked Electron, create accounts through the API and use local storage (desktop/tests/window.test.js:44-59,207-241,331-433).

The separation of replaceable files from the private profile, sandboxed window and managed services stays as described in docs/architecture.md:31,332-344. Root AGENTS.md applies throughout. backend/AGENTS.md applies to the platform inventory and its checks. The existing frontend, API, database tools and recovery protocol need no changes.

## Goals / Non-Goals

Prove upgrade and disaster recovery with one group command. Keep revision selection and temporary artifacts inside the runner. Limit new infrastructure to the current Debian target. No read-only container root, system-wide Docker policy change, nested VM, user profile switcher, package publication or release version allocation.

## Decisions

### Package one completed application

The hidden `mise run desktop:deb` task takes the current versioned `temp/desktop/linux-x64` build and writes one versioned amd64 DEB under `temp/desktop`. For example, run `VITE_APP_VERSION=0.0.2 mise run desktop:build linux-x64` before packaging. The task checks the current revision, target, recorded version and required launch files. Its packaging function takes one verified application and a destination. It knows nothing about test versions, Git history or Docker. This lets a developer produce a single installer without preparing an upgrade test.

### Prepare A and B in the runner

Use `ccc02560c1b6b6370fb15815dc5c53eeacbbf44c` (the native Desktop runner merge) for A, version `0.0.1`. Build B from the candidate sources as `0.0.2`. These numbers belong only to tests. The pinned revision already has the required backup and recovery operations. A commit containing this new packager cannot serve as its own fixed baseline. Merely renumbering B twice would miss changes to the application.

Prepare A from a temporary export of that exact Git tree including locked dependencies and bundled assets. Ensure the object is available, fetching only the pinned commit for shallow CI if needed. Fail clearly if unavailable. Reuse the target build steps with an explicit source root and known revision for the export. Keep the candidate checkout and its Git identity separate. Apply the same DEB packaging logic to both outputs. A exercises older application code with today's packaging rules until a real previous release exists.

For B, reuse the native Desktop preparation and validation in scripts/testing/desktop_runs.py:21-68. Accept the existing absolute `DATABASUS_DESKTOP_APP` path to the completed Linux x64 application. Require the candidate revision, target, launch files and recorded B version before packaging. A missing CI input or invalid supplied build fails before installation. Only a local run with no supplied build prepares B from the current checkout. Scope the requested version to this build. Leave ordinary native runs and unversioned builds unchanged.

Preserve the existing all-target and single-target build commands. Set `VITE_APP_VERSION` during versioned UI builds and record the version with target and revision. The footer reads this at build time and a version mismatch triggers reloads (frontend/src/shared/config/deploymentConfig.ts:24, frontend/src/app/ui/ApplicationScreen.tsx:227-237, frontend/src/app/model/useVersionCheck.ts:15-34).

For every explicitly versioned target, write the same build version to the staged Electron package metadata and completion record. Use a shared staged entry that sets `APP_VERSION` from that metadata before loading the original main entry, including for the exported A sources. Otherwise an unpacked backend defaults to `dev` (backend/internal/lib/config/config.go:53, backend/internal/lib/config/desktop.go:91-92). Leave unversioned builds on their original entry.

Stage each completed x64 tree privately under `/opt/databasus`. In both DEBs rename the actual staged `electron` executable to `databasus-desktop`. Point the menu entry and all installed Playwright launches at `/opt/databasus/databasus-desktop`. [Electron 45.7.0 checks the executable basename](https://github.com/electron/electron/blob/v45.7.0/shell/browser/api/electron_api_app.cc#L904-L932). Keeping the original binary name behind a wrapper would make both versions clear the installation marker at desktop/src/main.cjs:46. Keep the unpacked executable name and development guard intact.

Add the method only to the DEB copy of the metadata. The staged entry sets `DATABASUS_INSTALLATION_METHOD=deb` only for that copy. Autostart uses the same executable path (desktop/src/autostart.js:3-16). The backend already derives architecture and accepts the method (backend/internal/lib/config/installation.go:16-47).

Use `dpkg-deb --root-owner-group`, one package name, amd64 metadata, icon and desktop entry. Derive dependencies from the installed binaries, including the system requirements in assets/tools/README.md:46-53, Electron and flock. Check them with apt on minimal Debian before adding test-only prerequisites. Avoid maintainer scripts that touch home directories. Verify installed paths, version and removal with dpkg. No extra packaging framework or system DB client.

Invoke the same one-application packager twice in the run's private directory, once for each verified build. Keep the two returned paths and copy the same B file for upgrade, reinstall and direct installation. Verify package metadata and the identity shown by each installed application. No installer exchange, checksum file or external DEB input is needed within one job. Leave dependency integrity checks intact.

### Keep the two machines independent

Use the existing bookworm-slim pin (backend/internal/lib/testimages/images.json:94-99) for two disposable Debian 12 amd64 containers, each with a normal writable root and one ordinary user's home. Use the same first container through install, upgrade, removal and reinstall. Separate [Docker exec users](https://docs.docker.com/reference/cli/docker/container/exec/) for root package operations and unprivileged window runs. A second clean installation proves apt can install B directly and that recovery cannot accidentally read the old profile. Copy only the needed DEB into each system. Never mount a checkout, previous home or Docker socket. No intermediate images or profile volumes.

Start with a live feasibility check. Use a dedicated Xvfb display with private Xauthority and D-Bus session, UTF-8 locale and the pinned Node and Playwright driver. Provision display and driver separately from runtime libraries so they cannot conceal missing dependencies. Restrict the container-specific [seccomp policy](https://docs.docker.com/engine/security/seccomp/) to the verified Moby seccomp/v0.3.0 base (SHA-256 `6416b47770785a41ac59073cdc77d9fe98517df2799dc83ef207e622de3053f6`) plus the four tested argument matches. Allow unshare with NEWUSER and clone with SIGCHLD plus NEWUSER, NEWUSER|NEWPID|NEWNET or NEWPID. Keep host protections. Never use privileged mode, SYS_ADMIN or a sandbox bypass. Check ordinary UID, zero effective capabilities and no new privileges for the app. Check window sandbox settings and verify the renderer has a nested PID namespace and more seccomp filters than the driver. A filter count alone can reflect Docker. Confirm both apt and sandboxed restarts in this configuration before extending the journey.

Use a run-private network for the clients and a separate PostgreSQL 17 and MinIO pair from backend/internal/lib/testimages/images.json:335,384. Allow apt its signed repository access during preparation. Keep the test services private, avoid host ports and disable anonymous reporting. Use unique credentials and an empty bucket. Wait for actual readiness. Run control SQL on the external server, never via an installed system client or the private Databasus cluster.

### Exercise the installed window and verify the data

Use Playwright for visible registration on both machines, original-owner sign-in, displayed identity and archive import. Use the signed-in page's real API for setup and operations as in desktop/tests/window.test.js:207-260,331-433. Share only repeated actions with native tests. Their API-created user cannot prove first registration works. Keep test login entries disabled. Wait for observable states and a clean application exit before every package operation.

1. Save A's exported key outside both homes. Connect MinIO and PostgreSQL. Record a small source snapshot before enabling the encrypted schedule. Use a view calling a function over related tables, a nontrivial index and advanced sequences. Compare explicit schema and object definitions, sorted rows, view and function results, index definitions and sequence state in both restores. Require the completed scheduled logical backup itself to report `encryption: ENCRYPTED` before using its ID for either restore (desktop/tests/window.test.js:380). Verify the remote copy. A manual backup cannot prove scheduling.
2. Upgrade in place. Require a real sign-in even if a session persisted. Compare workspace and storage identity, endpoint, bucket, schedule, encryption and backup ID. Restore by that ID to the first empty target. Create local storage for the installation archive. Start a fresh B archive after the original backup is catalogued. If an automatic archive is active, wait for it to finish. Follow the accepted ID through completion and download (backend/api/openapi.yaml:4188-4240). Selecting the latest archive risks an older snapshot.
3. Save the archive separately. Compare the retained local copy, unrelated neighboring file, key, profile and remote objects across actual removal. Reopen B after reinstall and verify access. Export the active master key through the API and compare its bytes privately with the original A export. Fail with a generic mismatch message so neither key enters assertion output. Stop the first Desktop installation completely. The second machine receives the downloaded archive and separately saved key, with no source profile or injected storage credentials. Register a distinct temporary administrator and import through onboarding. Sign in as the original owner. Compare recovered settings and restore the exact A copy to the second empty target. Import the archive created by B into a fresh installation of B because the release and schema must match (openspec/specs/databasus-recovery/spec.md:8-26).

### Reuse selection, cleanup and release checks

Register the Linux x64 group in the platform inventory (backend/internal/lib/testplatform/groups.json:38-42) and the plan grammar (scripts/test_plan.py:22-33). Separate opt-in suites from the default list in scripts/testing/test_selection.py:181-205. Otherwise every full local run starts Debian. Use existing saved CI selection, dependency setup and locking (scripts/ci/ci_selection.py:26-66, scripts/run_tests.py:24-50,107-145). Share the frozen frontend install and avoid concurrent writes to Desktop dependencies or build output when native and packaged groups are both selected.

Invoke the scenario only through the shared runner. Mark Docker use before creating resources. Label containers, networks and any data volumes with the existing run identifier for cleanup by scripts/testing/test_execution.py:220-254. Mount labeled volumes at service data paths that would otherwise create anonymous volumes. Keep the display under process supervision and put private builds, test packages and recovery materials under the runner's temporary directory. Remove private data before unlocking. A separate driver command would need a second cleanup path. Report safe stage names, identities and timing. Require positive completion of both comparisons and every package stage. An empty successful subprocess is insufficient. Propagate failures and clean up before unlocking even on interruption.

Move the all-target build from the x64 script step to a dedicated required x64 job in the same workflow. Keep every existing dual-architecture suite on both runners. Test the new amd64-only job separately from the dual-architecture inventory in scripts/release/tests/native_release_test.py:25-39,66-85. Run the existing preflight first, then `VITE_APP_VERSION=0.0.2 mise run desktop:build`. Run `DATABASUS_DESKTOP_APP="$PWD/temp/desktop/linux-x64" mise run test-group desktop-smoke-debian-12` in that job. This reuses B without compiling it again or transferring any installers. Include this job directly in `determine-version` (.github/workflows/ci-release.yml:1276-1302). Keep event filters, read permissions, existing checks and manual publication restrictions. Extend the exact prerequisites in scripts/ci/tests/frontend_ci_test.py:107-135 and scripts/release/tests/release_gate_test.py:22-44.

## Risks / Trade-offs

- Docker and Chromium policies vary. Fail with the affected stage if the sandbox cannot be verified. Container evidence covers Debian user space on the host kernel, not real desktop session policies.
- Local reproduction uses the recorded source revisions, architecture and Debian release. Rebuilding cannot guarantee byte-identical packages. CI logs versions, revisions and safe diagnostics and discards both DEBs. Local edits require rebuilding a supplied application even when the commit is unchanged.
- The owner authorized one feature change over 500 additions. The current implementation budget check still rejects that size (.agent-hooks/change_budget.py:107-114). Measure during apply and report any remaining conflict. Do not label this feature a refactor or weaken checks.

## Migration Plan

No existing installation format, account data or API migrates in this change. Test packages stay private. Existing unpacked commands and release numbering continue unchanged.
