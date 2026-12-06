# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| The `users_sessions` migration | `TestForeignKeyIndexesMigration` in `./migrations`; `suite upgrade` | The new table adds a foreign key to `users`, which needs an index. The upgrade test runs the migration on data from the previous release |
| The `sessions` package: token, digest, last-use update, device classification | `./internal/modules/users/internal/sessions`; `./internal/modules/users` | The unit test covers the classification; the API tests cover the rest through sign-in and authenticated requests |
| `signin` sessions, `Authenticate`, the access middleware reading and renewing the cookie, the cookie unit, `identity.WithSession` with the session ID | `./internal/modules/users`; `./internal/modules/users/internal/httpapi`; `./internal/modules/users/internal/signin`; `./internal/modules/users/internal/identity`; the master key tests in `./internal/modules/instancebackups` | Every users test signs in. The cookie unit gets its own unit test in `httpapi`. `signin/service_test.go` builds the service whose `Deps` lose the master key, and `identity/session_test.go` covers the context that now holds the session ID. Master-key export binds its emailed code to the session digest, which now comes from the stored session |
| The contract: cookie scheme, `SignedInUser`, the reduced `SignInCompleted` and `AuthenticatorAppSetupSession`, `Set-Cookie` headers, `listSessions`, `signOut`, `signOutEverywhere` | the backend packages in this table; the frontend rows below | The `apptest` client checks every response against the contract, and the frontend takes its types from `schema.gen.ts` |
| `RememberClient` in the renamed `client.go`, its getters, and the origin check middleware in `internal/lib/httpserver`, its mounting in `internal/app/routes.go`, removal of the development CORS middleware | `./internal/lib/httpserver`; `./internal/app`; `TestVerificationProtocol` in `./internal/modules/verification` | The middleware decides which changing requests reach any handler; `./internal/app` holds the cross-origin API tests, the console tests and the health tests that sign in; the agent protocol test shows the agent group stays unchecked |
| `apiclient.WithSessionCookie` and the `apptest` sign-in helpers | `./internal/lib/apiclient`; `./internal/app/apptest`; `./internal/modules/workspaces` | Every module test signs users in through these helpers. The workspaces tests also sign up by invitation, a completing sign-in that now sets the cookie |
| Test files outside users that read the token from a sign-in answer or send it | `TestDiskInspectionFailure`, `TestInstanceHealth` and the other health tests in `./internal/app`; `TestCancelVerification`, `TestVerificationFailureDiagnostic` and `TestVerificationProtocol` in `./internal/modules/verification`; `./internal/modules/backups/physicalapitests/catalog`, `./internal/modules/backups/physicalapitests/restoring` and `./internal/modules/backups/physicalapitests/streamstatistics`, whose shared fixtures now carry a session token instead of an `Authorization` value; `backup_usage_test.go` in `./internal/modules/backups`; `TestPhysicalHistoryPublicationAcrossStorages`, `TestHistoryReuseStorageGeneration`, `TestLateHistoryStoragePublication`, `TestPhysicalHistoryRepublication` and `TestLateWalStoragePublication` in `./internal/modules/backups/physicalapitests/walstreaming`; `TestTimescaleRestoreShutdown`, `TestTimescaleRestoreForcedShutdown` and `TestTimescaleArchiveFailure`, which share the blocked-restore fixture, in `./internal/modules/backups/e2e/postgresql`; `./cmd/databasus`; `./internal/modules/instancebackups/e2e` | These files change from `Authorization` to the session cookie. The walstreaming tests reuse one session on a second instance over the same database, which still works because sessions live in that database. `./cmd/databasus` and the instancebackups end-to-end tests sign in on a recovered installation, where every earlier session must now be gone |
| Issuing a password-proven session under a shared lock on the user row, with the password version checked again | `./internal/modules/users` | `TestSignInRacingPasswordChange` holds an uncommitted password change while the sign-in waits for the row, then checks that the sign-in is refused and issues no session |
| Ending sessions in `ReplacePassword`, `DeactivateUser` and `authenticator.ResetApp` | `./internal/modules/users`; `TestRunConsoleCommand` in `./internal/app` | The users tests cover the profile change, the emailed reset, deactivation and both app resets; the console test covers the host password change and the host app reset |
| Recovery deletes sessions instead of rotating password versions | `./internal/modules/instancebackups/internal/recovery`; `Recover` tests in `./internal/modules/instancebackups`; `./cmd/databasus`; `./internal/modules/instancebackups/e2e` | The startup test checked the rotation and now checks that no session survives. The end-to-end tests sign in again after a recovery |
| The development seed client | `./cmd/seed_dev` | The seed's tests sign in and transfer bootstrap privileges with the session |
| The upgrade test's two clients and the check that the previous release's token is refused | `suite upgrade` | The test signs in on the old release with a bearer token and on the new one with the cookie |
| Frontend session store, API client, `getApplicationServer`, the sign-in, OAuth callback and sign-up flows | `src/shared/auth`, `src/shared/api`, `src/app/ui`, `src/pages/auth`, `src/pages/auth-callback` | These tests seed the session, check the generation logic, answer the sign-in operations and assert request headers |
| Screen tests that seed a stored token | `src/entities/notifiers`, `src/features/database-connection`, `src/features/edit-notifier`, `src/features/edit-storage`, `src/widgets/instance-backup-status`, `src/pages/instance-settings`, `src/pages/master-key-onboarding`, `src/pages/workspace-settings` | They write `databasus_user_token` to start signed in and change to the user ID alone |
| Screen tests of databases and storages that seeded a token or asserted it | `src/pages/databases`; `src/pages/storages` | These tests seeded `databasus_user_token` or compared the session token and now seed and compare the user ID |
| The profile: the Devices block, the moved "Sign out" button, the confirmation dialog | `src/pages/profile`; `src/app/ui` | The profile tests find the sign-out button and render every block of the page. The application tests open the profile, so their seeds answer the list of sessions |
| The dictionaries: device labels, the Devices block, the renamed sign-out key | `src/shared/i18n` | `dictionaries.test.ts` requires the same keys in all seven dictionaries |
| Playwright fixtures and scenarios that seed a token, the profile at 320 px | `suite browser-ui` | `openAccount.ts` and the scenarios wrote the token; the account fixtures now answer the list of sessions, so the sign-in scenarios look up the `POST /sessions` fixture by its method too; the account reflow checks render the profile |
| The Python suite calling the API from the page, the sign-in and sign-out scenarios | `suite e2e-browser`; `suite lifecycle` | The scenario helpers read the token from `localStorage`. A sign-up that a signed-in page sends for another account now sets that account's cookie, so the URL navigation scenario sends it without cookies. The lifecycle runs start the whole suite |
| Output masking of the session cookie value, the synthetic cookie marker in the probes | `suite e2e-unit`; `suite lifecycle` | The unit test checks the masking patterns; the failing-run lifecycle probes plant the markers and assert they never reach the output |
| Database reconciliation in `src/pages/databases/ui/DatabasesComponent.tsx` ignores an attempt that a retry superseded | `src/app/ui`; `src/pages/databases` | Under the full run a cancelled reconciliation finished after the retry started and moved the address before the retry's read settled. `UrlNavigation.test.tsx` now waits for the cancelled read and checks the address |
| The TimescaleDB forced-shutdown test waits for `pg_restore` before it stops the server | `TestTimescaleRestoreForcedShutdown` in `./internal/modules/backups/e2e/postgresql` | Under load the stop could arrive before the archive read began, so the restore ended cleanly and nothing remained to recover |
| The upgrade test's agent gateway holds claims after the checked verification | `suite upgrade` | Scheduled verification from the previous release's data could hand the agent a second verification, and stopping the agent during it left a restore container |

## Not selected

- **The other backend modules' API tests** (`databases`, `storages`, `notifiers`, `healthcheck`, `telemetry`, and the `backups` tests not named above). They sign in only through `apptest.SignUp` and the session client, which the selected `apptest`, `users` and `workspaces` tests cover. No test file of theirs reads or sends the token directly. Tests that move the clock far ahead keep their session, because a session has no time limit.
- **The verification agent and its end-to-end tests** (`./internal/agent/...`). The agent's API, token and client do not change; the `internal/agent` matches of the token search are an unrelated `psql` session client.
- **The single-use download and restore tokens.** Their operations are public reads, which the origin check skips and which never used the session.
- **Engine versions.** No changed path depends on the database engine or its version. The TimescaleDB and physical tests are selected only because their files change the way they authenticate.
- **Filesystem and Podman suites.** Storages and containers are not affected.
- **The website.** No page mentions user sessions.
- **The development proxy in `frontend/vite.config.ts`.** Only `mise run run` serves the page through the Vite development server; the browser suites run the built page against the backend, so no suite exercises the proxy. A browser check of the running app covered it.

## Selection

```tests
backend ./migrations -run TestForeignKeyIndexesMigration
backend ./internal/modules/users
backend ./internal/modules/users/internal/sessions
backend ./internal/modules/users/internal/httpapi
backend ./internal/modules/users/internal/signin
backend ./internal/modules/users/internal/identity
backend ./internal/modules/workspaces
backend ./internal/lib/apiclient
backend ./internal/lib/httpserver
backend ./internal/app
backend ./internal/app/apptest
backend ./internal/modules/instancebackups
backend ./internal/modules/backups -run 'BackupUsage'
backend ./internal/modules/instancebackups/internal/recovery
backend ./internal/modules/instancebackups/e2e
backend ./internal/modules/verification -run 'TestVerificationProtocol|TestCancelVerification|TestVerificationFailureDiagnostic'
backend ./internal/modules/backups/physicalapitests/catalog
backend ./internal/modules/backups/physicalapitests/restoring
backend ./internal/modules/backups/physicalapitests/streamstatistics
backend ./internal/modules/backups/physicalapitests/walstreaming -run 'TestPhysicalHistoryPublicationAcrossStorages|TestHistoryReuseStorageGeneration|TestLateHistoryStoragePublication|TestPhysicalHistoryRepublication|TestLateWalStoragePublication'
backend ./internal/modules/backups/e2e/postgresql -run 'TestTimescaleRestoreShutdown|TestTimescaleRestoreForcedShutdown|TestTimescaleArchiveFailure'
backend ./cmd/databasus
backend ./cmd/seed_dev
frontend src/shared/auth
frontend src/shared/api
frontend src/app/ui
frontend src/pages/auth
frontend src/pages/auth-callback
frontend src/entities/notifiers
frontend src/features/database-connection
frontend src/features/edit-notifier
frontend src/features/edit-storage
frontend src/widgets/instance-backup-status
frontend src/pages/instance-settings
frontend src/pages/master-key-onboarding
frontend src/pages/workspace-settings
frontend src/pages/profile
frontend src/pages/databases
frontend src/pages/storages
frontend src/shared/i18n
suite browser-ui
suite e2e-browser
suite e2e-unit
suite lifecycle
suite upgrade
```
