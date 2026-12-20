# Design

## Context

At `2ad620ea`, `backend/cmd/databasus/desktop_recovery_test.go:131` models a database switch. The packaged journey at `desktop/tests/window.test.js:151` imports into the source profile. That profile already has the source key, so a missing key replacement could escape detection.

## Goals / Non-Goals

Under root `AGENTS.md`, test [recovery](../../../docs/architecture.md#recovery) with the packaged services and a real Windows filesystem. Leave common tests and application code unchanged.

## Decisions

- Use the Windows skip convention at `desktop/tests/windows.test.js:12` before importing native test dependencies or creating resources. Require Windows x64, an interactive ordinary account and NTFS. Ubuntu needs no Windows package, credentials or emulator.
- Prepare an archive with a saved webhook in one profile. Use a second profile with its own key. During confirmed Apply hold its live key open without delete sharing, as in `backend/internal/lib/privatefiles/access_windows_test.go:232`. Replacement follows the database switch at `backend/internal/modules/instancebackups/internal/recovery/publisher.go:68`. A timed process kill could miss that boundary.
- Use the existing managed backend fixture for the failing Apply so a native error dialog cannot stall the runner. Confirm the switch, old key and pending operation before releasing the handle. Reopen the target through packaged Electron twice. Reuse the sign-in steps in `desktop/tests/window.test.js:182-184`. Stage 09 explicitly requires the receiver to observe the saved Authorization header. An authenticator code would check a different credential and miss a lost header.

## Risks / Trade-offs

The test exercises a failed atomic replacement followed by restart. It makes no claim about power loss. Always release handles and remove the temporary profiles, listener and child processes, including on assertion failure.
