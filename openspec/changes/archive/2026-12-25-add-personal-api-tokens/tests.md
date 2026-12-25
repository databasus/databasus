# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Profile to script and back | Profile screen tests and `TestPersonalAPITokens` through the contract-checking client | Enter only a name, create in a session, copy once, issue a second token via the first and list across pages. Check the localized creation time in the prompt and confirm “Delete token” for the second row, check the request uses its ID and observe `401` on reuse. The second token and browser still work. Check empty and pending states, list retry, duplicate submission and closing the result. On a lost response or gateway failure, check the prompt to inspect the list before retrying and the list refresh without a second POST. |
| Backup history after recovery | `TestRecoveryCycle` | Issue a personal token, capture the archive, delete the token and issue another. After startup recovery and UI import, use the original token alone before signing in to find the last logical backup in the snapshot and exclude the later backup. The later token and old browser session must get `401`. Retain the owner's fresh sign-in check. |
| Token table and account operations | `TestPersonalAPITokens` | Reject blank names and deletion of another owner's token. Check `no-store`, absence of secrets in lists, storage and logs, and removal of the deleted token's row. Inspect storage only for facts the API cannot expose. |
| User contract and access middleware | Access mark, session cookie/lifetime/list, password change, cross-origin and disk usage cases | Cover missing, invalid, swapped and mixed credentials, including both valid, one invalid and public operations. A refused write must have no effect. Preserve public access, origin precedence, session renewal, current-device semantics and no new session on Bearer calls. |
| Browser sessions managed via Bearer | One case in `TestSignOutEverywhere` | With one token, list two devices (neither current), try current-session sign-out (`401`, both sessions still work), then sign out everywhere (`204`, both cookies now fail). Advance the test clock by a year and use the same token to list sessions successfully with an empty result. Keep existing cookie and anonymous cases. |
| Temporary account deactivation | `TestDeactivateUser`, `TestActivateUser` | Extend the existing reactivation case. Create two tokens and delete one. Read the owner's account using the other token alone: expect `200` before deactivation, `401 unauthenticated` while inactive and `200` again after reactivation with the same secret. The deleted token and original browser cookie still get `401`. Keep the fresh sign-in check. |
| Account deletion | `TestPersonalAPITokens` | Use the API to create a non-admin user with no workspace memberships and issue two tokens. Since the API has no account deletion operation, delete that user directly in the isolated test database. Check that both token rows disappear and neither secret authenticates. |
| Role changes and audit | `TestPersonalAPITokenAccess`, workspace audit list and admin management | Use the same token before and after new membership, demotion, removal and loss of global admin. Compare actor and event content across both credentials. Check creation and deletion without secret disclosure. |
| Shared authentication in backup, healthcheck, WAL and verification specifications | Existing storage usage, healthcheck, backup config, physical catalog and verification access cases | Retain existing Viewer access and refusals for missing credentials and insufficient workspace access. `TestPersonalAPITokenAccess` covers role changes through the shared middleware. |
| Root authorization and confirmation binding | `TestCreateMasterKeyExport`, `TestApplyInstanceRecovery` | Exercise the shared email code lookup once on export: token A requests a code, token B of the same root account gets `400 identity_proof_invalid` with it, then A succeeds. For recovery, request and apply with the same token and explicit replacement confirmation. Keep existing refusals for another session, purpose or archive. |
| Shared credential helpers and diagnostics | Existing session randomness, request identity and Bearer redaction checks | Reusing generation or changing request context can affect browser values, cookie-only session IDs and credential binding. Keep the existing secret masking regression. |
| Verification-agent boundary | `TestVerificationAgentAuthentication` | Check that a personal token cannot authenticate an agent and its token cannot authenticate a user. |
| Upgraded installations | `upgrade` | The migration must apply to existing users. The previous release's session token must remain invalid in both transports even after reintroducing Bearer authentication. |
| App screens mounting Profile and browser client | App, startup, session, screen, URL navigation and API client tests | Profile adds a request. Explicitly serve it in affected fixtures. Exercise account changes during issuance and in another tab while the result is open and check the SPA continues using cookies only. |
| One-time copy failure | Profile screen tests | Refuse the clipboard write. Check that the same secret stays selectable, a notification suggests manual copying and no second creation request occurs. |
| Replacement description | Instance recovery dialog and master key onboarding tests | Check the existing confirmation mentions tokens deleted after the snapshot. Both entry points keep the same confirmation controls and configured second-factor checks. |
| Seven dictionaries | Dictionary and profile tests | Check key and placeholder parity, live language changes, literal names, and localized dates and errors. |
| API description, glossary, architecture and contributor guidance | Contract generation and backend lint in tasks | Validate the contract used by both clients. Review the purpose, confirmation guidance and compatibility warning against the specs. Check that the glossary distinguishes the reusable personal API token, restored with the account, from browser sessions and single-use download and restore tokens. |

## Not selected

- No new unit tests or custom test harness. The real API with the test clock and existing mail and authenticator fixtures, plus the profile with its HTTP boundary, cover the new behavior. Keep the existing helper tests for internal randomness and request state.
- No additional engine version matrix, storage provider suites or backup pipeline tests. Restoring account data is independent of database engines. Run the existing recovery cycle with its normal databases. No database client, storage or restore execution changes.
- No agent container or Desktop suites. The changed authorization runs before verification execution and platform integration. The selected HTTP tests exercise those boundaries.
- No new browser E2E scenario or shared browser UI suite. The profile uses existing controls, clipboard and localization infrastructure. The screen tests cover its interactions; the normal narrow-screen design check covers layout. No browser controller or shared layout changes.
- No standalone migration fixture: the new table has no backfill. Fresh module databases and the upgrade suite cover both starting states.

## Selection

```tests
backend ./internal/modules/users -run ^Test(ListUsers|PersonalAPITokens|AccessMark|SessionCookie|SecureSessionCookie|SessionLifetime|SignOut|SignOutEverywhere|ListSessions|DeactivateUser|ActivateUser|ManageAdmins|ChangeUserPassword)$
backend ./internal/modules/users/internal/identity
backend ./internal/modules/users/internal/sessions -run ^TestNewTokenEncodesOnlyRandomBytes$
backend ./internal/modules/workspaces -run ^Test(PersonalAPITokenAccess|ListAuditEvents)$
backend ./internal/modules/backups -run ^Test(GetStorageBackupUsage|BackupConfigAccess)$
backend ./internal/modules/backups/physicalapitests/catalog -run ^TestPhysicalBackupAccess$
backend ./internal/modules/healthcheck -run ^TestHealthcheckAccess$
backend ./internal/modules/instancebackups -run MasterKey|InstanceRecovery
backend ./internal/modules/instancebackups/e2e -run ^TestRecoveryCycle$
backend ./internal/modules/verification -run ^TestVerification(AgentAuthentication|Access)$
backend ./internal/app -run ^TestCrossOriginRequests$
backend ./internal/app/apptest -run ^TestSystemDiskUsage$
backend ./internal/lib/logging -run ^Test_RedactMessage_WithBearerHeader_RemovesCredential$
frontend src/pages/profile
frontend src/features/instance-recovery/ui/InstanceRecoveryDialog.test.tsx
frontend src/pages/master-key-onboarding/ui/MasterKeyOnboardingPage.test.tsx
frontend src/app/ui/App.test.tsx
frontend src/app/ui/ApplicationStartup.test.tsx
frontend src/app/ui/ApplicationSession.test.tsx
frontend src/app/ui/ApplicationScreen.test.tsx
frontend src/app/ui/UrlNavigation.test.tsx
frontend src/shared/auth/session.test.ts
frontend src/shared/api/apiClient.test.ts
frontend src/shared/i18n/dictionaries.test.ts
suite upgrade
```
