# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Desktop Apply, journal and restart guide | TestDesktopProfile and test:window | A drained exit must finish publication exactly once on reopen |
| Pending publication and compatibility | TestInterruptedPublication, TestPublishedState and TestPublishAccepted | Another build must not publish the wrong snapshot |
| Apply retries and deliberate reimport | TestApplyInstanceRecovery and TestRecoveryCycle | Distinguish retries from a new recovery of the same archive |
| Shared drain and Docker publication | command recovery tests, TestServe and TestServerLifecycle | Failure must preserve the previous installation and Docker must return live |

Use a real accepted operation instead of editing the journal to simulate acceptance. In `pnpm --dir desktop test:window` upload one valid archive and key, accept once and verify the notice. Reopen on a different release and verify that the refusal identifies the backup's source release and the running release and directs the owner to finish recovery on the source build before upgrading. Reopen on the matching build and check rejection of old sessions, the exact restored key and the original workspace after signing in.

In Go reopen an accepted operation on the wrong release, then with only the bundle digest changed. Check guidance and unchanged journal, database and key before successful publication on the matching build. Verify restart idempotence. Overlap Quit and acceptance with a held request that exceeds the drain deadline. Check failed status and the original pair after reopening.

## Not selected

No archive, normalization, frontend or engine changes. Run the window suite separately on Linux x64.

## Selection

```tests
backend ./cmd/databasus
backend ./internal/app -run '^(TestServerLifecycle|TestServe)$'
backend ./internal/lib/shutdown
backend ./internal/modules/instancebackups -run '^TestApplyInstanceRecovery$'
backend ./internal/modules/instancebackups/internal/recovery -run '^(TestInterruptedPublication|TestPublishedState|TestPublishAccepted|TestJournalStatus|TestStartupRecovery)$'
backend ./internal/modules/instancebackups/e2e -run '^TestRecoveryCycle$/^recovers_a_fresh_named_volume'
```
