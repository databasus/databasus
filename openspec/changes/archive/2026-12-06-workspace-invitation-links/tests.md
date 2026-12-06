# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `DefaultSwitches`, sign-up with an invitation token, removal of the `INVITED` status, `InviteUser`, `ActivateInvitedUser` and the `registration_incomplete` refusal, the `isRegistrationOpen` field in `GET /sign-in-options` | `./internal/modules/users` | The tests of sign-up, password and provider sign-in, instance settings, the attempt limit and creating an account from the console check exactly these paths |
| The `apptest.SignUp` helper opens registration after the first account, the `WithDefaultInstanceSettings()` option; `instancerecovery.Inspect` accepts a settings row from the previous release | `TestNew` in `./internal/app/apptest`; the recovery tests in `./internal/modules/instancebackups` and `./internal/modules/instancebackups/internal/recovery` | The helper signs up users in every module test. Recovery checks that the target instance's settings match the defaults, and the defaults change; the startup tests with a recovery archive create the target's settings row themselves |
| Creating an account from the console no longer knows the `INVITED` status; while an invitation is live, the account is created | `TestRunConsoleCommand` in `./internal/app` | The test creates a live invitation link, creates an account from the console, signs in with it and checks that the invitation stays live |
| Adding a member by an address without an account, removal of `outcome` and `isInvited`, the invitation email with the link, the invitation operations, the sign-up-by-invitation handler, the cleanup job, the subscription in `internal/app/wiring.go`, `GetJobs` in `internal/app/app.go` | `./internal/modules/workspaces` | The tests of members, roles, audit and workspace deletion work with the same services; deleting a workspace now deletes its invitations by cascade |
| Migrations: closed registration, deletion of `INVITED` users with their memberships, the `workspaces_invitations` table | `TestInvitationLinksMigration` and `TestForeignKeyIndexesMigration` in `./migrations`; `suite upgrade` | The new test checks all three steps of the migration; `TestForeignKeyIndexesMigration` requires an index under every foreign key, and the new table adds a foreign key. The upgrade test runs the new migrations on data from the previous release, which may hold invited users |
| The `openapi.yaml` contract and the generated clients and types | the backend packages above; the frontend below | The `apptest` client checks every response against the contract; the frontend takes its types from `schema.gen.ts` |
| Error codes: `registration_incomplete` removed; `user_not_found`, `invitation_not_found` and `public_url_not_configured` added with their statuses | `./internal/lib/apierror` | `code_test.go` checks the status of every code in a table |
| The sign-in screen with the "Forgot your email?" link on `email_not_found`, the `passwordListAdmins` website page, the `/invite` route, the invitation page in the `pages/auth` slice | `src/pages/auth`, `src/app/ui/App.test.tsx`, `src/app/ui/UrlNavigation.test.tsx`, `src/app/ui/ApplicationStartup.test.tsx`, `src/app/ui/ApplicationSession.test.tsx` | These tests answer `/sign-in-options`, which gained a required field, and check the app's routes and the redirect from an unknown address |
| The members screen, the invite-by-link dialog with the optional email, the `user_not_found` refusal, the removed `isInvited` field, the instance settings passed to the members screen, the `isPublicUrlConfigured` field | `src/pages/workspace-settings`, `src/app/ui/WorkspaceNavigation.test.tsx`, `src/app/ui/ApplicationScreen.test.tsx`, `src/app/ui/ApplicationStartup.test.tsx` | The workspace settings screen tests answer the member requests and `/sign-in-options`; the member fixture in `WorkspaceNavigation.test.tsx` contains `isInvited` |
| The descriptions of the instance settings and the mail server in the dictionaries | `src/pages/instance-settings` | The page tests find elements by their translated labels |
| The dictionaries and error code translation: the new `invitation_not_found` and `user_not_found`, the removed `registration_incomplete` | `src/shared/i18n` | `dictionaries.test.ts` requires the same keys in all seven dictionaries; `translateApiError.test.ts` goes through the contract codes |
| The `browser-ui` scenarios and fixtures: the `/sign-in-options` fixture in `applicationFixtures.ts`, `instanceBackupFixtures.ts`, `auth.spec.ts`, `startupSurfaces.spec.ts`, `workspaceSettings.spec.ts`, and the sign-in email field and the add-member dialog at 320 px | `suite browser-ui` | The scenarios render the sign-in screen and the members screen and use the removed fields and codes |
| The sign-in screen without the way to sign up when registration is closed; closed registration and the removed email invitation | `suite e2e-browser` | `test_two_factor.py` turns registration on in the settings and then signs up a member through the sign-in screen; `test_first_admin.py` signs up the first account; `test_url_navigation.py` used to invite an address without an account and then sign it up, and now opens registration for the sign-up and adds the existing user |

## Not selected

- **Tests of the other backend modules** (`databases`, `storages`, `notifiers`, `backups`, `verification`, `healthcheck`, `telemetry`). They create users through `apptest.SignUp`, and the helper keeps their old conditions: registration is open after the first account. The `users` and `workspaces` tests cover the helper itself.
- **`internal/lib/mailer`.** The email sending code does not change. The invitation email is rewritten inside the `workspaces` module, and `message_test.go` checks header protection at the sender level.
- **The `notifiers` module.** Its `PublicURL` and its emails do not change.
- **The `go run ./cmd/seed_dev` command.** On an empty dev database it signs up the first account, which succeeds whatever the setting is. The behavior on a database where registration is closed is already described in the `local-development-workflow` spec.
- **The verification agent** (`./internal/agent/e2e/...`). Neither the agent code nor the Agent API changes.
- **Filesystem and Podman.** Storages and containers are not affected.
- **The website.** The `access-management` and `password` pages have no tests; `pnpm lint` and `pnpm build` in `website/` check them.
- **Engine versions.** The change touches no path that depends on the database engine.

## Selection

```tests
backend ./internal/modules/users
backend ./internal/modules/workspaces
backend ./internal/app/apptest -run TestNew
backend ./internal/lib/apierror
backend ./internal/modules/instancebackups -run Recover
backend ./internal/modules/instancebackups/internal/recovery
backend ./internal/app -run TestRunConsoleCommand
backend ./migrations -run 'TestInvitationLinksMigration|TestForeignKeyIndexesMigration'
frontend src/pages/auth
frontend src/pages/workspace-settings
frontend src/pages/instance-settings
frontend src/shared/i18n
frontend src/app/ui/App.test.tsx
frontend src/app/ui/UrlNavigation.test.tsx
frontend src/app/ui/ApplicationStartup.test.tsx
frontend src/app/ui/ApplicationSession.test.tsx
frontend src/app/ui/ApplicationScreen.test.tsx
frontend src/app/ui/WorkspaceNavigation.test.tsx
suite browser-ui
suite e2e-browser
suite upgrade
```
