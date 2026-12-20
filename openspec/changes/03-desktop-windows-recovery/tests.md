# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Windows recovery journey and runner instructions | Packaged Windows suite | Wrong gating can load native dependencies on Ubuntu or silently skip on Windows |
| Shared window setup and cleanup | Window import, relaunch and offline restore | Fixture changes can leak listeners, profile handles or processes |

Use matching packages from `mise run desktop:build` and the setup in `docs/testing.md`.

- Ubuntu x64 runs `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test`. Confirm the Windows case skips before setup. Repeat with `test:offline` if its fixtures change. No Windows runtime or remote invocation.
- Only native Windows x64 runs the new case through `pnpm --dir desktop test` in an ordinary interactive NTFS session. Require actual execution. A missing package or failed setup must fail the Windows run.
- Archive a saved webhook with a unique test Authorization value. Confirm replacement in a different profile. Hold the destination key against rename. Observe backend failure, switched database, pending operation ID, staged inputs and unchanged old key. Release the handle.
- Reopen Desktop. Sign in with the source account, trigger the saved notifier and check the exact header at the local receiver without printing it. Require the source key, same completed ID, one generation increment, no pending operation, previous database or staged files. Reopen again and verify unchanged completion, key and generation.

## Not selected

Electron has no managed selector. Existing portable backend tests remain unchanged. No Linux substitute can establish this Windows result.

## Selection

```tests
none
```
