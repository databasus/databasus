# Tasks

## 1. Resume a Windows installation recovery

- [ ] 1.1 Add a packaged Windows x64 test for interrupted key replacement, two launches, sign-in, cleanup and webhook delivery. Document host selection in `docs/testing.md`. Run `pnpm --dir desktop lint` and the current host's `pnpm --dir desktop test` command from `tests.md`. Ubuntu skips the new case without contacting or waiting for Windows. The native Windows runner must execute and pass it. Record the host and outcome separately in `tests.md`.
