# Tasks

## 1. Build the unpacked application

- [x] 1.1 Add a locked Desktop package to the root mise installation, formatting and lint tasks. Define Desktop distribution in docs/glossary.md and document dependency refresh. Verify `mise run lint`.
- [x] 1.2 Use `mise run desktop:build` locally and in release CI to package the application entry, icon, frontend, Go backend and matching tool bundle with Electron for all three targets. Inspect each package once as described in [tests.md](tests.md).
