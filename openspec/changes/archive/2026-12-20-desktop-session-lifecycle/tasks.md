# Tasks

## 1. Launch Desktop in the background

- [x] 1.1 Claim the Electron instance before locking the profile and document the order in `docs/architecture.md`. Enable sign-in startup on each packaged primary launch on Windows and Linux. Write the Linux entry directly after safety checks. Protect unrelated files, isolate development and tests, and warn on reported failures. Start hidden at sign-in and honor manual launches throughout startup. Document re-enabling and manual recovery in `desktop/README.md`. Extend the hidden startup and relaunch checks in `desktop/tests/window.test.js`. Run `mise run desktop:lint`, build once with `mise run desktop:build` and run the direct checks in `tests.md`.
