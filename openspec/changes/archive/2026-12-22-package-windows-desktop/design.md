# Design

## Context

The Ubuntu job already builds all three targets before running Debian (.github/workflows/ci-release.yml:506–542). The Windows launcher selects a private profile under LOCALAPPDATA (desktop/src/platform/windows.js:55–62). Keep program files separate from that profile and preserve account and process checks per docs/architecture.md:334–344. Root AGENTS.md and backend/AGENTS.md apply.

## Goals / Non-Goals

Prove that one ordinary user can recover the catalog and restore a local backup after removing and reinstalling Desktop on the same host. Debian retains the separate test for loss of the original computer.

## Decisions

### Package the existing build

Reuse check_application from scripts/desktop_build.py:49–68, the numeric version check and staging in scripts/desktop_package.py and check_programs from scripts/desktop_tools.py:45–59 on the Windows tools in the build. The builder writes its completion record last (desktop/build.js:95). Avoid duplicating its resource list in NSIS. Damage to the UI after the build may surface only when the installed window opens.

Stage a copy, rename electron.exe to Databasus.exe and set installationMethod to windows for desktop/version.cjs:1–7. Publish the EXE by replacement after successful compilation. Editing the unpacked application would change the identity observed by native tests.

Use the same NSIS sections for interactive and silent operation. Require x64 and elevation, install to a fixed 64-bit Program Files directory and register one common shortcut and uninstall entry. Never start Desktop from setup. Refuse a conflicting uninstall key or Start menu shortcut. Before removal, use Windows PowerShell to check the shortcut target. After checking directory paths, delete the launcher first. If Windows refuses deletion, stop before touching any other file. This also covers a launch during the path checks. Generate removal instructions from the packaged tree. Use the installed uninstaller for both same-version replacement and upgrades. Wait for removal to finish and propagate errors. Never recursively delete an arbitrary directory or follow redirected paths. Refuse an unrecognized occupied destination. Retain the user's entire profile. A per-user installer would duplicate binaries and change the installation model.

### Use the configured PostgreSQL password

Exclude PGPASSWORD via the existing process setting at the shared logical launcher (backend/internal/engines/postgresql/logical/client_tool.go:35–85, backend/internal/lib/process/process.go:51–62). The engine owns credential policy under docs/architecture.md:128–132,169–177. Clearing only the CI environment would leave users exposed.

### Test one Windows profile

Package the existing win32-x64 build once. CI opens Desktop twice, first after installation and again after removal and reinstallation with the same EXE. Check in-place setup once during implementation. Running the same version over itself cannot establish migration compatibility. Add a CI upgrade check when the first published Windows installer is available.

The administrator runs silent NSIS operations and launches the driver in the Explorer session under one temporary ordinary account with its profile loaded. A limited task under an administrator retained elevation in the Windows trial. Check the session and token, keep the sandbox enabled and launch the installed shortcut target without system database clients on PATH. Refuse an existing installation at the start of the test. On success or error, stop Desktop and test PostgreSQL, uninstall the test installation and remove the temporary task, account and files. Forced cancellation relies on disposal of the runner.

Reuse the helpers in desktop/tests/window.test.js:201–326, desktop/tests/backend-cluster.js:8–31 and desktop/tests/workspace.mjs:40–203. Run PostgreSQL 17 on loopback with the installed tools. Once the scheduled database backup completes, create a local Databasus archive and wait for that archive ID to complete. An earlier automatic archive could lack the catalog entry. Pass only identifiers and expected test rows between launches. Stop Desktop and test PostgreSQL before uninstalling.

After reinstallation, download the original archive by ID and export the key from the retained profile. Keep both in memory for import and out of logs. An external copy could hide loss of the local archive or key. Rename the workspace, confirm the change and import through Settings. The original name must return. Restore the recorded database backup once to an empty database in a fresh test cluster and compare its rows with the source.

### Require the installed result

Keep the existing Ubuntu build and Debian test together. After Debian succeeds, package the Windows build and upload one ordinary workflow artifact with the installer, pinned Windows Node runtime, matching Playwright, PowerShell entry point and driver dependencies. The Windows job depends on successful completion of this Ubuntu job. This avoids separate build and failure handling. A Debian failure delays Windows diagnostics until the next successful Ubuntu run.

Use a fixed non-matrix job on a disposable Namespace Windows x64 runner. Check the platform, download the artifact from this run and invoke its PowerShell script without a checkout. Check the installed build.json against the workflow commit and target on first launch. Require successful child exits and explicit completion through the row comparison. The script runs one mandatory scenario without selection or filtering. Keep the existing Debian dependency and require Windows directly in determine-version (.github/workflows/ci-release.yml:1308–1319).

## Screens

Use the Windows elevation prompt and native NSIS controls. Defer interactive checks to Windows 11 acceptance in stage 18. Close progress on success. Silent failures exit nonzero without prompts.

```text
Databasus Setup                  Databasus Uninstall
Installing Databasus...          Remove Databasus?
[progress]                       Your profile and backups will be kept.
                                 [Cancel] [Uninstall]

Databasus Uninstall              Databasus Setup / Uninstall
Uninstalling Databasus...        Quit Databasus and check the installation before trying again.
[progress]                       [Close]

Databasus Setup
Move the remaining files out of the Databasus
folder in Program Files and try again.
[Close]
```

## Risks / Trade-offs

- A failed replacement can require a manual reinstall. Preserve user data and report failure. No automatic rollback.
- The previous Namespace test profile was deleted. Before making the job mandatory, confirm or provision a Windows x64 profile available to this repository. Run the standalone script on a disposable host from that profile and record its runner label, actual OS, interactive session and ordinary user execution. A Windows Server run cannot establish Windows 11 behavior.
