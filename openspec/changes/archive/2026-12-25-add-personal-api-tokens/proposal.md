# Proposal

## Why

Today a script must sign in and maintain a browser session to manage Databasus. A user who wants an AI agent to configure backups, invite a colleague or investigate a failed restore needs a way to give it access independently of a browser.

The goal is full control of Databasus through its existing HTTP API. Databasus still owns scheduling, retention and recovery. Building an external backup pipeline around command-line tools such as WAL-G or pgBackRest is a different use case. Document this distinction for API users.

## What Changes

- Users can create several named personal API tokens in their profile or through the API. Each secret appears once. Tokens have no expiry. Users can see each token's name and creation time and delete it individually.
- `Authorization: Bearer <token>` identifies the owner. Every request uses the owner's current instance and workspace roles, including later changes. Audit events identify the user exactly as they do today.
- The same permissions and confirmations apply to every operation, including account administration, token issuance and master key export. If an operation requires a second factor, an agent can ask the person for the one-time code and continue the same operation.
- Deactivating an account temporarily blocks its tokens. Reactivating it lets anyone who still holds a token use it again with the owner's current permissions. Deleting the account deletes all its tokens. Signing out of a browser leaves tokens active.
- Recovery restores personal API tokens with the accounts in the snapshot. An agent holding a token from that snapshot can immediately check the latest recorded backups without signing in again. Tokens deleted after the snapshot work again. Tokens issued after the snapshot are absent.
- **BREAKING**: Clients sending both a session cookie and Bearer credentials to the user API must send only one. Remove the behavior that silently ignores Bearer in this case. Return `400 invalid_request` even if one credential is invalid.

Out of scope: token scopes, expiry controls, privileged-operation exclusions, token attribution in audit events, special token cleanup or reissuance on recovery, Docker bootstrap, MCP, publishing API documents or agent instructions, and changes to the backup engine or verification-agent protocol.

## Capabilities

### New Capabilities

- `personal-api-tokens`: Personal token ownership, secrecy, lifetime, access, audit and documentation.

### Modified Capabilities

- `api-http-server`: Accept either credential, reject ambiguous requests and specify which browser sessions a script can end.
- `frontend-user-screens`: Create, copy, list and delete personal tokens in the profile.
- `master-key-export`: Accept the root admin's personal token and bind emailed confirmation to the requesting credential.
- `databasus-recovery`: Preserve personal tokens from the snapshot on both recovery paths. Explain this in the existing replacement confirmation. Keep the existing root authorization and confirmation checks when applying an import through the API.
- `database-healthcheck`: Use shared user authentication for healthcheck settings and attempts.
- `physical-backups/wal-stream-monitoring`: Accept either credential for WAL statistics and current values.
- `backup-copies` and `physical-backup-copies`: Keep database visibility checks for both ways of authenticating.
- `backup-storage-assignment` and `backup-usage`: Apply the same rule to cleanup counts and storage usage.
- `physical-backups/operations`: Distinguish public downloads from operations requiring user authentication.
- `backup-verification`: Apply shared user authentication to agent administration and diagnostic reads.

## Impact

Change baseline: ba66217416e78c283d8e6fdca81fff3c172257cb

Owned paths:
- .agents/skills/api-design/SKILL.md
- backend/api/openapi.yaml
- backend/internal/app/cross_origin_test.go
- backend/internal/lib/apiclient/api_token.go
- backend/internal/lib/apiclient/client.gen.go
- backend/internal/modules/healthcheck/internal/httpapi/api.gen.go
- backend/internal/modules/instancebackups/e2e/recovered_installation_linux_test.go
- backend/internal/modules/instancebackups/e2e/source_installation_linux_test.go
- backend/internal/modules/instancebackups/internal/httpapi/api.gen.go
- backend/internal/modules/instancebackups/master_key_test.go
- backend/internal/modules/instancebackups/recovery_apply_test.go
- backend/internal/modules/storages/internal/httpapi/api.gen.go
- backend/internal/modules/users/administration_test.go
- backend/internal/modules/users/api_tokens_test.go
- backend/internal/modules/users/internal/accounts/administration_service.go
- backend/internal/modules/users/internal/accounts/api_token.go
- backend/internal/modules/users/internal/accounts/api_token_repository.go
- backend/internal/modules/users/internal/accounts/api_token_service.go
- backend/internal/modules/users/internal/accounts/errors.go
- backend/internal/modules/users/internal/accounts/user_page.go
- backend/internal/modules/users/internal/httpapi/access.go
- backend/internal/modules/users/internal/httpapi/api.gen.go
- backend/internal/modules/users/internal/httpapi/api_token_handler.go
- backend/internal/modules/users/internal/httpapi/errors.go
- backend/internal/modules/users/internal/identity/session.go
- backend/internal/modules/users/internal/identity/session_test.go
- backend/internal/modules/users/internal/identityproof/errors.go
- backend/internal/modules/users/internal/identityproof/service.go
- backend/internal/modules/users/internal/sessions/errors.go
- backend/internal/modules/users/internal/sessions/service.go
- backend/internal/modules/users/internal/sessions/token.go
- backend/internal/modules/users/internal/sessions/token_test.go
- backend/internal/modules/users/internal/signin/authentication_service.go
- backend/internal/modules/users/internal/signin/errors.go
- backend/internal/modules/users/sessions_test.go
- backend/internal/modules/verification/agent_contract_linux_test.go
- backend/internal/modules/workspaces/audit_event_test.go
- backend/migrations/20261225130456_users_api_tokens.sql
- docs/architecture.md
- docs/glossary.md
- frontend/src/app/ui/App.test.tsx
- frontend/src/app/ui/ApplicationScreen.test.tsx
- frontend/src/app/ui/ApplicationSession.test.tsx
- frontend/src/app/ui/ApplicationStartup.test.tsx
- frontend/src/app/ui/UrlNavigation.test.tsx
- frontend/src/pages/master-key-onboarding/ui/MasterKeyOnboardingPage.test.tsx
- frontend/src/pages/profile/api/apiTokens.ts
- frontend/src/pages/profile/ui/ApiTokensSection.test.tsx
- frontend/src/pages/profile/ui/ApiTokensSection.tsx
- frontend/src/pages/profile/ui/CreateTokenDialog.tsx
- frontend/src/pages/profile/ui/ProfilePage.test.tsx
- frontend/src/pages/profile/ui/ProfilePage.tsx
- frontend/src/shared/api/schema.gen.ts
- frontend/src/shared/auth/session.test.ts
- frontend/src/shared/auth/session.ts
- frontend/src/shared/i18n/locales/en.ts
- frontend/src/shared/i18n/locales/es.ts
- frontend/src/shared/i18n/locales/fr.ts
- frontend/src/shared/i18n/locales/id.ts
- frontend/src/shared/i18n/locales/pt.ts
- frontend/src/shared/i18n/locales/ru.ts
- frontend/src/shared/i18n/locales/zh.ts
- openspec/changes/add-personal-api-tokens/design.md
- openspec/changes/add-personal-api-tokens/proposal.md
- openspec/changes/add-personal-api-tokens/specs/frontend-user-screens/spec.md
- openspec/changes/add-personal-api-tokens/tasks.md
- openspec/changes/add-personal-api-tokens/tests.md

The user API contract, generated clients, `users` module, internal database migration, profile, recovery description and seven translations change together. Update `docs/architecture.md`, `docs/glossary.md` and the API design guide. Follow root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`. No new dependencies.

The backup, storage, verification and healthcheck deltas remove cookie-only wording from existing consumers of the shared access check. Their workspace and administrator permissions stay the same.

Estimated handwritten additions: 900 lines (335 backend and migration, 155 frontend and client, 95 translations, 285 tests, 30 guidance). Excludes OpenSpec, `backend/api/openapi.yaml`, generated files and locks.

Size rationale: Reuse the current access checks, identity confirmation, audit events, list controls and deletion prompt. One profile dialog handles creation and copying. The existing recovery cycle checks that an agent can read backup history immediately after recovery. Splitting out identity confirmation would leave root operations broken for token users. Splitting out the profile would leave users without a way to issue their first token and delete it in the UI.
