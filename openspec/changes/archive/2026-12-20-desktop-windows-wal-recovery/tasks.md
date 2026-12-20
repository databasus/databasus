# Tasks

## 1. Recover the internal Windows cluster

- [x] 1.1 Observe the bundled Windows probe on missing WAL and interruption before deciding whether diagnostics are needed. Adapt the existing Windows cluster journey to require one logged reset for missing WAL, successful reopening and zero resets on ordinary recovery or ownership conflict. Confirm the missing-WAL expectation fails on the original package with `pnpm --dir desktop test` on Windows.
- [x] 1.2 Extend the existing guarded recovery path to Windows, including lock inheritance, Windows process outcomes and PID handling. Update `docs/architecture.md`. Run `mise run desktop:lint`, rebuild with `mise run desktop:build` and pass the native Windows and Linux Desktop commands in tests.md.
