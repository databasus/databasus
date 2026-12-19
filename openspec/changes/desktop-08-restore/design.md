# Design

## Context

The backend already rebuilds the application in the same process (backend/cmd/databasus/main.go:162, docs/architecture.md:301). The browser test covers recovery between installations (e2e/browser/scenarios/test_databasus_recovery.py:162). The packaged window test checks isolation (desktop/window.test.js:9).

## Goals / Non-Goals

Exercise the existing recovery form in Electron under root `AGENTS.md`. Keep the test independent of the window isolation scenario.

## Decisions

Use one disposable profile. Create a workspace, save a real Databasus backup and export its master key through the authenticated API. Rename the workspace after the backup completes. Restoring its original name proves that the snapshot took effect without needing a second installation.

Use the window for upload, confirmation and sign-in. An API-only test would miss a window that fails to return to sign-in while the backend rebuilds.

## Risks / Trade-offs

The profile keeps the same master key. The existing Go test covers replacement with a different key (backend/cmd/databasus/main_test.go:33).
