# Design

## Context

The backend already rebuilds the application in the same process (backend/cmd/databasus/main.go:162, docs/architecture.md:301). The browser test covers recovery between installations (e2e/browser/scenarios/test_databasus_recovery.py:162). The packaged window test checks isolation (desktop/window.test.js:33).

## Goals / Non-Goals

Exercise the existing recovery form in Electron under root `AGENTS.md`. Keep the test independent of the window isolation scenario.

## Decisions

Share Electron startup and shutdown, with a fresh profile per test. Set the browser locale to English so UI selectors work regardless of the host language. Register through the API and store the returned user ID where the UI reads it (frontend/src/shared/auth/session.ts:34). Export the master key, complete onboarding and create a workspace through the API.

The first local storage triggers a backup automatically (backend/internal/modules/instancebackups/every_storage_backup_test.go:21), so no schedule change or manual start is needed. Rename the workspace after the backup completes. Restoring its original name proves that the snapshot took effect without needing a second installation.

Use the window for upload, confirmation and sign-in. An API-only test would miss a window that fails to return to sign-in while the backend rebuilds.

## Risks / Trade-offs

The profile keeps the same master key. The existing Go test covers replacement with a different key (backend/cmd/databasus/main_test.go:33).
