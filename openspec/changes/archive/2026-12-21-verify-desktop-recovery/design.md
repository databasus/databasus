# Design

## Decisions

Share the native window actions in desktop/tests/window.test.js:201–248. Use the UI for registration, sign-in and import because API calls alone cannot establish that an owner can recover through the window. Keep setup and polling on the authenticated API.

Restore the baseline version’s database backup twice. Create and import the installation archive on the candidate version because import requires matching versions and schemas (openspec/specs/databasus-recovery/spec.md:8–26). Follow the requested archive ID because an automatic backup can overlap the request.
