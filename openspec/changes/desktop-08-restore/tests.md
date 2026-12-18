# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Desktop Apply, journal and restart guide | TestDesktopProfile and test:window | A drained exit must finish publication exactly once on reopen |
| Launcher exit handling | test:backend | Recovery exit handling can affect normal shutdown, launcher death, profile exclusion and startup cancellation |
| Pending publication and compatibility | TestInterruptedPublication, TestPublishedState and TestPublishAccepted | Another build must not publish the wrong snapshot |
| Apply retries and deliberate reimport | TestApplyInstanceRecovery and TestRecoveryCycle | Distinguish retries from a new recovery of the same archive |
| Shared drain and Docker publication | command recovery tests, TestServe and TestServerLifecycle | Failure must preserve the previous installation and Docker must return live |

Use a real accepted operation instead of editing the journal to simulate acceptance. In `pnpm --dir desktop test:window` upload one valid archive and key, accept once and verify the notice. Reopen on a different release and verify that the refusal identifies the backup's source release and the running release and directs the owner to finish recovery on the source build before upgrading. Reopen on the matching build and check rejection of old sessions, the exact restored key and the original workspace after signing in.

Run `pnpm --dir desktop test:backend` separately. In TestDesktopProfile reopen an accepted recovery with the wrong release. After publication starts but before the switch, reopen with only the bundle digest changed. Each refusal must give guidance and preserve the journal, database and key. Publish once on the matching build. Reopen the interrupted key replacement and cleanup cases with a different release. Require completion without repeating the swap or import.

Hold Apply's body after HTTP 100 Continue. Hold a second request through the drain deadline. Trigger Quit and wait for listener refusal before completing Apply. Require HTTP 202. At backend exit verify the journal already records QUIESCENCE_FAILED, with acceptance cleared and staging still pending cleanup. Reopen and require cleanup, retained failure status and the original database and key.

## Not selected

No archive, normalization, frontend or engine changes. Run both Desktop suites separately on Linux x64.

## Selection

```tests
backend ./cmd/databasus
backend ./internal/app -run '^(TestServerLifecycle|TestServe)$'
backend ./internal/lib/shutdown
backend ./internal/modules/instancebackups -run '^TestApplyInstanceRecovery$'
backend ./internal/modules/instancebackups/internal/recovery -run '^(TestInterruptedPublication|TestPublishedState|TestPublishAccepted|TestJournalStatus|TestStartupRecovery)$'
backend ./internal/modules/instancebackups/e2e -run '^TestRecoveryCycle$/^recovers_a_fresh_named_volume'
```
