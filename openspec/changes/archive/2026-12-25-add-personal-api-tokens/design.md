# Design

## Context

See [Why](proposal.md#why). The user contract declares a session cookie (`backend/api/openapi.yaml:10`). The access middleware skips public operations, authenticates the cookie and checks the admin mark (`backend/internal/modules/users/internal/httpapi/access.go:28`). Authentication already loads the active account and its current role (`backend/internal/modules/users/internal/signin/authentication_service.go:22`). The resulting actor carries only user ID and role (`backend/internal/modules/users/internal/identity/actor.go:9`).

## Goals / Non-Goals

**Goals:** Resolve either credential to that actor and preserve the requesting credential only where an operation needs it. Make the first token available from the profile.

**Non-Goals:** No new authorization layer, client-specific routes, browser Bearer storage or second audit format. The separate verification-agent contract stays unchanged.

## Decisions

### Extend the user contract first

Follow `backend/AGENTS.md` (HTTP operations, handlers and services) and `docs/architecture.md:138-155`. Declare cookie and HTTP Bearer as alternative security requirements. Explain exclusivity in the contract description since OpenAPI alternatives also match a request carrying both. Keep public operations independent of user authentication, including downloads authorized by a one-use credential. Preserve the existing `Problem` codes and document mixed credentials centrally.

| User API operation | Result |
| --- | --- |
| `POST /api-tokens` | `201` with metadata and the secret once, `Cache-Control: no-store`; `400 invalid_request` for a missing or blank name |
| `GET /api-tokens` | `200` with `items` and optional `nextCursor`, ordered by `createdAt` then `id` descending; use `limit` and `after` with `database.TimeCursor` (`backend/internal/lib/database/time_cursor.go:11-24`) |
| `DELETE /api-tokens/{apiTokenId}` | `204` after deletion; `404 not_found` for an absent or foreign ID |

Use the `users` tag. Derive the owner from the caller. Return `id`, `name` and `createdAt` as metadata. Keep the issuance schema separate so the list cannot expose the secret. Regenerate clients and strict handlers. Explain the management use case and the full Viewer permissions from [the token spec](specs/personal-api-tokens/spec.md) in the contract's API introduction and creation description. Refer to it from `docs/architecture.md` and `.agents/skills/api-design/SKILL.md`.

### Keep tokens independent of devices

Follow `backend/AGENTS.md` (repositories, transactions, migrations and logging) and `docs/architecture.md:89-122`. Add `users_api_tokens` using the UUID, unique digest and cascading owner reference pattern from `backend/migrations/20261206131859_users_sessions.sql:2-23`. Index the owner and page order. Browser sessions have a device and are deleted on sign-out (`backend/internal/modules/users/internal/sessions/service.go:130-148`); sharing rows would conflate those lifetimes.

Add token operations to the existing `accounts.Service` and `userRepository`. Generate 32 cryptographically random bytes using the session format (`backend/internal/modules/users/internal/sessions/token.go:11-29`), add the `dbs_` prefix and store only the SHA-256 digest of the complete secret. Reuse the generation and digest logic across both credentials. Never include secret material in errors, request logs or test diagnostics. Retain logger-level redaction (`backend/internal/lib/logging/redaction.go:17-44`).

Use the existing active-account check on every Bearer request (`backend/internal/modules/users/internal/signin/authentication_service.go:22-35`). An inactive owner means `401 unauthenticated`. Reactivation lets the same token work again with the owner's current permissions. Deactivation still ends browser sessions (`backend/internal/modules/users/internal/accounts/administration_service.go:109-121`). Neither status change touches token rows. Deleting the owner removes those rows through `ON DELETE CASCADE`.

Delete an individual token by removing its row from `users_api_tokens`, matching both owner and token ID. An existing email confirmation can retain the digest in `users_identity_codes` until normal cleanup (`backend/internal/modules/users/internal/identityproof/service.go:184-188`). That record cannot authenticate a request. Deletion leaves confirmation retention and rate limits unchanged. Use the existing account audit writer for creation and deletion in their transactions, with the user as author and no calling credential details (`backend/internal/modules/users/internal/accounts/profile_service.go:194`).

Restore `users_api_tokens` as ordinary account data. The existing recovery hook clears an explicit list of tables (`backend/internal/modules/users/internal/instancerecovery/state_repository.go:95-103`); leave it unchanged. Startup recovery and UI import both restore the saved digests. An agent holding the original secret can query the backup catalog as soon as the server reopens. Update `docs/architecture.md:311` and the import description in `backend/api/openapi.yaml:4608` to distinguish personal tokens from browser sessions, temporary credentials and verification-agent tokens.

### Authenticate once

```text
user API access check
  both present  -> 400
  public        -> existing public operation
  cookie        -> owner by session      --+
  Bearer        -> owner by token digest --+-> active account -> actor -> existing checks
  neither       -> 401
```

Keep the origin check first. Check for both credentials before the public shortcut or any lookup, including malformed Bearer values. Use an unambiguous single Bearer value, case-insensitive scheme, with no fallback. Distinguish invalid credentials (`401`) from storage failures (`500`). Reuse active-account resolution for both paths. Never cache roles. Leave authorization and downstream audit unchanged.

For Bearer authentication, fetch the owner in one read using `userRepository.getWhere` (`backend/internal/modules/users/internal/accounts/user_repository.go:234-252`) with `id = (SELECT user_id FROM users_api_tokens WHERE token_sha256 = ?)`. Pass the digest as the parameter. Both paths use the same `IsActive` and `ToActor` checks. Only the cookie path renews a session.

Keep session ID exclusive to cookies. Document the Bearer behavior in `listSessions`, `signOut` and `signOutEverywhere` (`backend/api/openapi.yaml:542-615`). A script has no current device, so every `isCurrent` is false. Map the absence of a sending session to `401 unauthenticated` on current-session sign-out. Signing out everywhere still ends the owner's browser sessions by user ID (`backend/internal/modules/users/internal/sessions/service.go:81-147`). Both actions leave personal tokens intact. No Bearer lookup issues or renews a cookie.

### Preserve confirmation binding

Both sending and checking a proof currently require a session digest, even for an app code (`backend/internal/modules/users/internal/identityproof/service.go:74-139`). Generalize the existing request context value (`backend/internal/modules/users/internal/identity/session.go:11-32`). It already checks the ID and digest independently. Supply the credential digest for either method and a session ID only for cookies. The email lookup already matches user, digest, purpose and subject (`backend/internal/modules/users/internal/identityproof/identity_code_repository.go:47-50`); keep the stored column and existing session values. Matching the user alone would let one token spend another token's confirmation.

Keep root checks, archive binding, explicit replacement confirmation, single-use constraints, app and recovery codes, rate limits and download rules. Document the two-step exchange: if the operation asks for a code, the agent can ask the person for that one-time code and continue with the same token. No change to sign-in challenges.

### Keep secrets out of the browser session

Follow `frontend/AGENTS.md` (UI kit, clipboard, async state and slice boundaries), `docs/architecture.md:354-382` and the frontend design and localization guides. Use generated types in `frontend/src/pages/profile/api/apiTokens.ts` for profile-only requests following `frontend/src/entities/users/api/sessionApi.ts:6`. Keep the section and dialogs in `pages/profile`. Place API tokens immediately before two-factor authentication in `frontend/src/pages/profile/ui/ProfilePage.tsx`. Reuse session-scoped reads, cursor collection, localized dates and retry presentation from `frontend/src/pages/profile/ui/DevicesSection.tsx:12-48`.

Use the shared `Dialog` to restore focus. Notify session subscribers of account changes in other tabs and use the session guard before copying and after asynchronous requests. Keep only metadata in query state. In the creation dialog, replace the form with the secret on success. Keep the secret local to that dialog and discard it on close, unmount or account change. Never put it in a mutation cache or install it in the SPA client.

## Screens

Profile, in reading order. Existing sections are collapsed to their headings in this sketch. “Create token” opens the form. Let names and actions wrap at 320 CSS pixels and use all seven dictionaries.

```text
Profile
  Profile Information
  API tokens                      [+ Create token]
  A token lets an AI agent manage Databasus
  directly on your behalf.
  +----------------------------------------------+
  | Key  Monitoring                     [Delete] |
  |      Created on Dec 12, 2026 at 14:32        |
  +----------------------------------------------+
  | Key  Backup setup                   [Delete] |
  |      Created on Dec 10, 2026 at 09:11        |
  +----------------------------------------------+
  Two-factor authentication (2FA)
  Devices
  Change Password
```

Keep the explanation under the heading in muted text. Use a key icon beside each name. At narrow widths, show only the trash icon for Delete and keep its accessible name. Empty: “You have no tokens yet.” Show a loader while reading and the shared translated error with “Retry” on failure. Keep the rest of the profile usable. Refresh the list after creation and deletion using the existing query (`frontend/src/shared/api/useSessionQuery.ts:45-53`).

If the creation response is lost or a server or gateway failure leaves the outcome uncertain, refresh the list and show “We couldn't confirm token creation. Check the list before trying again.” in the form. Never retry the POST automatically.

### Create and copy

```text
+----------------------------------------------------+
| Create API token                               [x] |
| Name                                               |
| [ Monitoring                                     ] |
|                          [Cancel] [+ Create token] |
+----------------------------------------------------+

+----------------------------------------------------+
| API token created                              [x] |
|                     (key icon)                     |
|     Save this token now. You won't see it again.   |
| [                  <new secret>                  ] |
| [        Close         ] [       Copy token      ] |
+----------------------------------------------------+
```

Keep the name on validation errors and prevent duplicate submissions. Follow the master key dialog's layout with a centered icon and a monospace code block. Show the complete selectable token and wrap it on narrow screens. Focus the primary Copy token button when the result appears. On success, change the button to a check mark and “Copied”. Restore focus to an available control on close.

Use `BrowserClipboard` and the standard notification pattern (`frontend/src/pages/instance-settings/ui/verification-agents/VerificationAgentsComponent.tsx:68-75`). If copying fails, notify the user with “Could not copy the token. Copy it manually.” Keep the same secret selectable in the open dialog. Copying never requests another token.

### Delete a token

Reuse `AnchoredConfirmation` on the row's Delete button, as for invitations (`frontend/src/pages/workspace-settings/ui/WorkspaceInvitationEntry.tsx:57-80`). Show the name and localized creation time in the row and confirmation. Delete by ID. Keep the row and show the error if deletion fails.

```text
+------------------------------------------+
| Delete token "Monitoring"?               |
| Created on Dec 12, 2026 at 14:32         |
| Requests using this token will fail.     |
|                  [Cancel] [Delete token] |
+------------------------------------------+
```

### Recovery confirmation

Extend the existing description in `frontend/src/shared/i18n/locales/en.ts:2589` and its translations by one sentence. The same dialog serves onboarding and settings. The sketch shows the existing flow without 2FA. Keep any configured second-factor fields after the checkbox (`frontend/src/features/instance-recovery/ui/RecoveryReplacementStep.tsx:88-175`). No additional confirmation is required.

```text
+----------------------------------------------------------+
| Replace this installation                            [x] |
| Stop the old Databasus server before continuing.          |
| Otherwise both servers will run the same backups.         |
| Snapshot of {{time}}, made by Databasus {{version}}.     |
|                                                          |
| Current accounts, settings and backup history are         |
| replaced by the snapshot. Personal API tokens from the    |
| snapshot work again, even if you deleted them later.      |
| Your current session ends, and you sign in with an       |
| account from the Databasus backup.                       |
|                                                          |
| This also replaces your current master key. Save it      |
| first if you need to open backups from this installation.|
| [ ] I understand that the current state of this          |
|     installation is replaced                             |
|                     [Cancel] [Replace this installation] |
+----------------------------------------------------------+
```

## Risks / Trade-offs

- **Recovery rolls back token changes.** A token deleted after the snapshot works again with the restored account's rights. A token issued later is absent. Use the same snapshot boundary as the rest of the account data.
- **Mixed credentials break existing scripts that also send cookies.** Document the `400` response and instruct callers to send exactly one credential.

## Migration Plan

Use the standard embedded migration for a new empty table. Existing sessions and identity proofs keep their values. Deploy matching backend and frontend together. No conversion of previous-release session tokens. Follow the one-way upgrade procedure in `docs/architecture.md:112-118`: use a corrected compatible build after migration, never a binary older than the installed schema.
