# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Recovery journal store and its callers | Recovery package upload, cancellation, expiry and publication tests | A shared mutex must serialize complete updates without deadlocks. Durable replacement and directory privacy must survive removal of file-lock setup. |
| Installation wiring and application rebuild | TestServerLifecycle, TestRunConsoleCommand, TestServeUntilStopped | Startup, HTTP services, publication and rebuild must share the same journal store. Removing lock handles changes their entry points. |
| Console and server entry points | TestBinary, TestStartupRecoveryRefusal, TestRun | Journal and published-key checks must still precede initialization. Ordinary commands, startup refusal and argument handling must retain their behavior. |
| Recovery API and published application | Selected instance recovery API tests, recovered-installation tests and TestRecoveryCycle | Upload, cancellation, confirmation, Apply and startup/UI publication use the changed coordination paths. |
| Architecture guide, README and six translations, seven website password guides and home-page FAQs | Documentation content checks, website lint and export | Timing instructions must replace exclusion claims, and provisioning must wait until mounted-file recovery succeeds. |

Run the selection with `mise run test-change simplify-recovery-locking` after implementation. Run `go -C backend test -race -count=1 -run '^TestUpload(Preparation|Cancellation|Receiving)$' ./internal/modules/instancebackups/internal/recovery` separately. Verify that cancelling a running preparation releases its staging. Keep the existing API check for a subsequent upload while an import is pending.

Update existing lock-dependent fixtures to use the shared store. Remove lifecycle contention and lock-lifetime assertions rather than introducing a replacement coordination mechanism. Cover ordinary server startup from a fresh private directory and startup with obsolete lifecycle and journal lock files present. Keep the existing journal format, restart-publication cases, consumed-archive behavior, published-key checks, successful same-process rebuild and drain-failure cases. After a successful Apply, verify that the same completed operation is visible after rebuild and after restart.

In `TestServeUntilStopped` replace console contention with a drain timeout. Hold a real request open through the drain deadline using an explicit signal that the handler has started. Release it after observing the timeout. Verify the same server resumes without an external restart. Sign in again with the original target credentials, check the unchanged key bytes and require `QUIESCENCE_FAILED` for the accepted ID. Retry Apply with replacement confirmed and require 409 `recovery_not_ready` and no new publication. Retain the successful retry cases for an applying operation and the latest completion.

In `TestServerLifecycle` exercise the console check alone with a real temporary journal and key. After environment setup, supply an invalid database connection string to the environment. The check must pass for a matching key and return the recovery diagnostic for an unfinished publication. This isolates the check from database parsing. Keep the binary's existing configuration validation and normal migrations after admission.

In `TestBinary` use journal fixtures without a concurrent server. Verify normal initialization with an absent journal. Cover an unreadable journal, a malformed journal, accepted Apply before publication, publication in progress and a completed operation pending cleanup. Each must exit nonzero before application initialization, migrations, key creation or account changes. Require a journal error for both read and decoding failures. The three unfinished states must direct the operator to start the server. With an unfinished publication and a changed key, require the unfinished-publication diagnostic first. With only an unaccepted UI preparation and a matching recorded key, require a successful ordinary command such as `--list-admins`. Compare journal contents and staged archive and key bytes before and after the successful command and each refusal, including the unaccepted preparation. Use an access failure that allows independent fixture inspection. With no unfinished publication, check missing, unreadable and changed published keys and successful startup with no recorded digest. Keep successful password reset beside a running server outside recovery, argument validation and database-independent healthcheck/storage-probe behavior. Do not test command overlap as a supported safe scenario.

During implementation, run `mise run backend:format` and `mise run backend:lint`. Run `pnpm --dir website lint` and `pnpm --dir website build`. Check the architecture guide and touched comments for stale lock-exclusion claims. Automate the following checks on the README and exported HTML and Markdown in English and all six translations.

- In each README and password guide check the recovery timing restriction and the instruction beside `--create-user` to defer account creation until mounted recovery succeeds. Verify the command parameters, first-account administrator role, unchanged password and account on repeat provisioning with the same address and role, and rotation through password reset.
- For each of the seven home pages, check the rendered FAQ answer separately from the parsed JSON-LD answer. Both must warn the reader to wait for recovery before `--list-admins`, `--new-password` and `--disable-2fa`. Follow the link from each home page's lost-credentials answer to its localized password guide and verify password reset and administrator address listing instructions. Check those instructions in each README too.
- Check every access-management guide identifies the first account as administrator. Ensure examples and guidance never present `admin` as the expected administrator address.

## Not selected

- PostgreSQL switch-engine changes, lost-COMMIT-response reconciliation, legacy repair, new verifiers, new cleanup protocols and same-process service resumption after switch rejection are outside scope. Existing recovery regression cases remain selected without expanding their guarantees.
- The Apply contract, generated clients and recovery dialog do not change. No frontend screen tests are needed.
- Simultaneous operator actions and console commands overlapping recovery are unsupported. Ordinary commands and existing journal admission remain covered.
- Customer database engine behavior and version selection do not change. This work coordinates the installation's internal database.
- Native Windows/NTFS, desktop tooling and filesystem replacement changes belong to a separate change. The selected checks run on Linux.
- Installer and verification-agent locking have independent code and contracts.
- No Dockerfile, browser end-to-end code or upgrade procedure changes are planned. The existing recovery-cycle test covers installed startup/UI recovery integration.

## Selection

```tests
backend ./internal/modules/instancebackups/internal/recovery
backend ./internal/app -run ^(TestServerLifecycle|TestRunConsoleCommand)$
backend ./cmd/databasus -run ^(TestBinary|TestStartupRecoveryRefusal|TestServeUntilStopped|TestRun)$
backend ./internal/modules/instancebackups -run ^(TestCreateInstanceRecovery|TestCancelInstanceRecovery|TestApplyInstanceRecovery|TestRequestInstanceRecoveryConfirmation|TestRecoveredInstallation|TestInstanceBackupsAfterRecovery)$
backend ./internal/modules/instancebackups/e2e -run ^TestRecoveryCycle$
```
