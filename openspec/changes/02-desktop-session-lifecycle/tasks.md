# Tasks

## 1. Launch Desktop in the background

- [ ] 1.1 Have Electron create a missing startup entry on Windows and Linux and preserve existing entries. Isolate development and tests, log failures and distinguish login from manual launches throughout startup. Preserve early requests to show the window and ordinary Quit. Document startup in `desktop/README.md`. Run `mise run desktop:lint`, build once with `mise run desktop:build` and use that build for the existing platform, relaunch and hidden-window checks in tests.md.
