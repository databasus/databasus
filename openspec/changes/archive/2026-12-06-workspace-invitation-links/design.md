# Design

## Context

The motivation is in proposal.md, section Why. This document collects only what determines the implementation.

Today an invited person is stored as an ordinary user with the status `INVITED`:

- `backend/internal/modules/users/internal/accounts/invitation_service.go` creates such a record with the email address and the name `"User"`.
- `backend/internal/modules/workspaces/internal/members/service.go:125` (`AddMember`) creates the invited user through `users.InviteUser` and the member row in one transaction. After the commit it sends the email (`service.go:189`, `sendInvitationEmail`).
- The invited user becomes active in three places. Sign-up with their email address activates the record and does not check whether registration is open (`signin/sign_up_service.go:47–58`). Sign-in through a provider does the same (`signin/oauth_service.go:128`). Password sign-in answers `registration_incomplete` (`signin/password_sign_in_service.go:152`).
- The member list computes the "invited" mark from the user status (`members/service.go:165`, `:426`).

Registration is open by default:

- `DefaultSwitches` in `users/internal/settings/settings.go:65–70` sets `IsAllowExternalRegistrations: true`.
- `settings_repository.go:42` creates the settings row lazily from these values.
- The database column has `DEFAULT TRUE` (`backend/migrations/20251031143019_add_many_users_and_settings.sql:7`).
- `users/internal/instancerecovery/service.go:32` treats the settings row as "automatic" if it matches `DefaultSwitches`.

The sign-in screen gets its options from the public `GET /sign-in-options`. The response carries only `hasAnyUser` (`users/internal/signin/service.go:99–103`). So the way to sign up is always shown (`frontend/src/pages/auth/ui/AuthPage.tsx:84–90`).

Architecture constraints (`docs/architecture.md`, "Modules", "How modules talk", "Data"):

- `workspaces` sits above `users` and imports it, but not the other way round.
- A lower-level module asks a higher one for an action through an event from its `module.go`. Handlers run synchronously in the publisher's transaction, and a handler error rolls it back. `SubscribeToWorkspaceDeleting` and `internal/app/wiring.go:23–25` already work this way.
- A module's tables start with its name. `CASCADE` is allowed only inside a module.
- Secrets that an operation issues are returned once. The database stores only hashes of passwords and tokens.

API rules from the `api-design` skill: every list is returned page by page with a cursor, a workspace resource is filtered by the `workspaceId` parameter, and a new error code goes into the contract enum and the frontend dictionary.

The test helper `backend/internal/app/apptest/users.go:39` (`SignUp`) signs up users through `POST /users`. It relies on open registration for every user except the first. Hundreds of module tests use it.

The change answers to the rules of the root `AGENTS.md`, `backend/AGENTS.md` (the handler, service and repository roles, errors in `errors.go`, migrations through goose), `frontend/AGENTS.md` and `website/AGENTS.md` (synchronization of translated pages).

## Goals / Non-Goals

**Goals:**

- An invitation is a separate entity of the `workspaces` module, not tied to the users table.
- Sign-up by invitation goes through the same `POST /users` as ordinary sign-up: with the same Turnstile check, validation and session issuance.
- The account, the membership and the destruction of the invitation happen in one transaction.
- The `INVITED` status and all the code around it are deleted without an intermediate compatibility layer.

**Non-Goals:**

- Rate limiting for the link check. The token holds 256 random bits, so guessing it is impossible, and Turnstile already protects sign-up when it is configured.
- Rechecking the invitation creator's permissions at sign-up time. The invitation grants a role that the creator was allowed to grant when creating it.

## Decisions

### 1. An invitation is stored in a separate table `workspaces_invitations`

Columns: `id`, `workspace_id` (a foreign key to `workspaces` with `ON DELETE CASCADE`; both tables belong to one module), `role`, `temporary_name`, `token_hash` (unique), `created_at`, `expires_at`. The table does not store the creator: the audit log records the author.

Rejected alternatives:

- **A user without an email address with the status `INVITED`.** The email address would become optional, which would break `NOT NULL` and address uniqueness, the instance admin's user list and sign-in. Besides, an entity of `workspaces` would end up in the `users` table.
- **A member row without a user.** The foreign key `workspaces_members.user_id` would have to become optional, and every reader of members would have to remember rows without a user.

### 2. Sign-up by invitation goes through an event of the `users` module

`SignUpRequest` gets the optional field `invitationToken`. If a token is passed, `users` skips the open registration check, creates the account and, in the same transaction, publishes the event `UserSigningUpByInvitation` with the token and the user. The `workspaces` module subscribes to it in `internal/app/wiring.go`. Its handler finds the live invitation by the token hash, deletes it, creates a member with the invitation's role and writes an audit entry to the workspace log. If the invitation is not found or has expired, the handler returns `invitation_not_found` (404), and the transaction rolls back together with the account.

Sign-up with a token is fail-closed: if no handler is subscribed to the event, `users` answers `invitation_not_found` and does not create the account. A mistake in the app's assembly therefore cannot open registration.

Rejected alternatives:

- **A separate accept operation in `workspaces` that creates the account and the session itself.** The `users` module would have to expose session issuance to other modules in `module.go`. Then any module could issue a session, and sign-in would stop belonging to one module.
- **A "redeem invitation" interface in the `users` module's `Deps`, implemented by the `workspaces` module.** This is a reverse dependency, which `docs/architecture.md` solves with events. During the app's assembly it also creates a cycle: `workspaces` needs a ready `users`.

### 3. Atomic deletion of the row ensures single use

The handler deletes the invitation with one query, `DELETE ... WHERE token_hash = ? AND expires_at > ? RETURNING ...`, where the time comes from the clock in `Deps`. Of two simultaneous sign-ups only one gets the row; the second sees zero rows and answers `invitation_not_found`. If the address is taken, `users` answers `email_taken` before the event is published, and a transaction rollback puts the invitation back in any case.

Rejected alternative: reading with `SELECT ... FOR UPDATE` and setting `used_at`. This is longer and leaves used rows that need cleanup later.

### 4. The database stores only the token's SHA-256

The token consists of 32 random bytes in base64url. The table stores its SHA-256, and the creation response returns the token once. A slow hash like bcrypt is not needed: the token has full entropy, there is nothing to guess, and the lookup by hash has to go through an index.

Rejected alternative: storing the token encrypted with the master key and allowing the link to be copied again. Then a leak of the database together with the key would expose live invitations. Besides, it would add one more exception to the rule "a secret does not leave the server". A lost link is easier to revoke and create anew.

### 5. The frontend builds the link, and the token goes in the fragment

The link has the form `<origin>/invite#<token>`. The frontend takes `origin` from the address it was opened at: configuring the instance's public address is optional, and the admin opens Databasus at the same address as the invited person. The browser does not send the URL fragment to the server, so the token does not end up in the access logs of a proxy in front of the instance or in the `Referer` header.

Rejected alternatives:

- **The token in the path or in a query parameter.** It settles in the logs of proxies and load balancers that Databasus does not control, and stays there for three days.
- **The backend builds the link from the public address.** Without a configured public address there would be no link.

### 6. API operations

- `POST /workspace-invitations` creates an invitation. Body: `workspaceId`, `role`, `temporaryName` and an optional `email`. Response `201`: the invitation, `token` (the writeOnly exception for a secret the operation issues) and, if `email` was passed, `emailDelivery` with the value `SENT` or `FAILED`. Refusals: `400`, `403`, `404`, `409 email_not_configured`, `409 public_url_not_configured`.
- `GET /instance-settings`: the required field `isPublicUrlConfigured`, next to `isEmailConfigured`.
- `GET /workspace-invitations?workspaceId=&limit=&after=` returns live invitations in ascending `createdAt`, then `id`, with a cursor.
- `DELETE /workspace-invitations/{workspaceInvitationId}` revokes an invitation. A non-existent, expired, used or revoked invitation gives `404 not_found`, like any missing resource; an invitation of another workspace gives `404` from `Authorize`.
- `POST /workspace-invitation-checks` (`x-access: public`) accepts `{token}` and answers with `workspaceName` and `temporaryName` or `404 invitation_not_found`. The token goes in the request body rather than in the query, for the same reason as in decision 5. The operation name follows the form the contract already uses, `limited-user-checks`, `storage-tests`.
- `POST /users`: an optional `invitationToken` in `SignUpRequest`.
- `GET /sign-in-options`: the required field `isRegistrationOpen`.
- `POST /workspace-members` with an address without an account answers `404 user_not_found`. `outcome` is removed from the response: there is now always one outcome. `isInvited` is removed from `WorkspaceMember`, `INVITED` is removed from `UserStatus`, and `registration_incomplete` is removed from the error enum.

New error codes: `invitation_not_found` (404), `user_not_found` (404) and `public_url_not_configured` (409).

The existing `email_not_found` does not fit adding a member. Each code has one status (`backend/internal/lib/apierror/code.go:83–84`), and `email_not_found` is a sign-in refusal with the status 401: "no session, the address was not found". Adding a member runs with a session and looks the user up as an object, which is 404. The general `not_found` does not fit either: the same request answers with it when the workspace itself is not found, and the form could not tell one from the other.

Rejected alternative: including invitations in the paged member list. The cursor over one table would have to become a cursor over a union of two tables. For a few rows that live three days, this is needless complexity.

### 7. The invitation list and revocation require the right to manage members

The service looks up the workspace and then calls `Authorize`. The list requires the action of managing members who are not admins. Creation and revocation require the action for the invitation's role, that is, managing admins for `WORKSPACE_ADMIN`. The existing `getActionToManage` (`members/service.go:484`) chooses the action.

For a user who is not an instance admin, creation also checks the member invitations setting. Today only the internal `settings.Service.CanInviteUsers` (`users/internal/settings/service.go:78`) reads it, through `InviteUser`, which is being deleted. So `CanInviteUsers(ctx, actor) (bool, error)` is added to the `users/module.go` contract instead of `InviteUser`, following the example of `CanCreateWorkspaces`. On `false`, the `workspaces` module refuses with its own error `ErrInvitationNotAllowed` with the code `permission_denied` from `workspaces/internal/invitations/errors.go`; the error with the same name in `users/internal/accounts` is deleted together with `invitation_service.go`. The frontend decides whether to show the invitation from the same data: the workspace role and `isAllowMemberInvitations` from `GET /instance-settings`, which any signed-in user can read.

Adding a member by email first calls `Authorize` and only then looks up the account, as it does now. So a member without the right to add does not learn whether the address has an account.

Rejected alternative: showing invitations to everyone who sees the members. A workspace viewer does not need invitations, and a list with temporary names and roles is better kept with those who manage them.

### 8. A background job deletes expired invitations, and queries do not see them

Every invitation query filters by `expires_at > now`, so an invitation stops working exactly after three days, regardless of the cleanup schedule. A job of the `workspaces` module in `background.Runner` deletes expired rows once an hour. The module gets a `GetJobs` method, like `users`, and `internal/app/app.go:335–339` adds its jobs to the others.

Rejected alternatives:

- **Deleting expired rows inside the list, creation and check queries.** Deletion would spread across read paths, and the rows of a workspace nobody opens would stay in the database.
- **Only the filter, without deletion.** Rows would pile up forever, and the user asked for an expired link to be deleted.

### 9. The default value and the migrations

One goose migration:

1. changes the `DEFAULT` of the `is_allow_external_registrations` column to `FALSE` and sets `FALSE` in every row of `users_settings`;
2. deletes the `workspaces_members` of users with the status `INVITED`, the rows of other tables that reference them with `RESTRICT`, and then the users themselves; the migration does not touch audit events with such an author: `lib_audit_events` has no foreign key to `users` (`fk_audit_logs_user_id` is dropped in the Up part of `backend/migrations/20261025095000_move_audit_logs_to_lib_audit_events.sql:12–14`), and an event stores a snapshot of the author, as the `audit-log` spec requires;
3. creates `workspaces_invitations` with indexes on `token_hash` (unique) and `(workspace_id, created_at, id)`.

All three steps live in one migration: they make up one data upgrade and roll back together.

`DefaultSwitches` changes to `IsAllowExternalRegistrations: false`. The recovery target check (`instancerecovery/service.go:32`) runs before the migrations and can see a settings row that the previous release created with open registration. So `Inspect` treats as "automatic" a row that matches either the new defaults or the previous release's values, which differ only in open registration. Without this, an empty instance of the previous release would be refused with `RefusalChangedSettings`.

Rejected alternative: changing the setting only on new instances. The user explicitly asked to turn registration off on running instances too.

### 10. The test helper opens registration after the first account

`apptest.SignUp` reads `GET /sign-in-options` before signing up. If the instance has no accounts yet, then after signing up the helper turns on external registration through `PUT /instance-settings` on behalf of the new admin and leaves the other settings at their defaults. So the other users of a test sign up under the same conditions as before, and data is still created through the API. Tests of the default values take the option `apptest.WithDefaultInstanceSettings()`, under which the helper does not open registration.

Rejected alternatives:

- **`apptest.New` writes a settings row with open registration before startup.** The target instance of the Databasus recovery tests would then have changed settings, and the target check (`instancebackups/internal/recovery/target_inspector.go:71`) would refuse with `RefusalChangedSettings`. Besides, this is direct SQL where the API is enough.
- **The helper opens registration on every call.** A test that closed registration itself would silently get it open again.
- **Creating users in the helpers through the console command and sign-in.** The helper would stop going through the real sign-up path, and on an instance with required 2FA, sign-in requires the second factor.

### 11. Frontend

- `AuthPage` hides the way to sign up when `hasAnyUser && !isRegistrationOpen`.
- With registration closed, a person who mistyped their address cannot fall back to signing up, so on `email_not_found` the email field error itself reads "No account was found with this email address. Check it or find your account.", with "find your account" as the link. One message under the field reads better than an error followed by a separate hint line. It links to the website's `password` page, section `list-admins`, which explains how to list the administrator accounts from the console.
- A new route `/invite` in `App.tsx`, next to `/auth/callback`, leads to the invitation page from the `pages/auth` slice. The page lives in this slice because it needs `SignUpComponent` and `CloudflareTurnstileWidget`, and slices of one layer do not import each other. The rejected alternative is moving the form and Turnstile to `features/`: that moves code for the sake of one second consumer. The page reads the token from the fragment, removes the fragment from the address bar right away through `history.replaceState`, checks the link and shows either the sign-up form without OAuth buttons or the warning "Invitation not found or expired". A successful sign-up replaces the current session, if there was one, under the existing session switch rules from `frontend-session`.
- The members screen, for users with the right to manage members, loads invitations with a separate request and shows them as rows after the members, with the mark, the role, the expiry and a revoke button. The header keeps two actions, "Transfer ownership" and "Add", so translated labels fit on one line. The invitation lives inside the "Add member" dialog: a user who can create invitations sees an "Existing user / Invite" switch at its top. "Existing user" adds an account by its address; "Invite" asks for the name and the role, then shows the link in the same dialog with a copy button and a warning that the link is shown once. The role chosen in one mode carries over to the other. The rejected alternative, a separate "Invite by link" button and dialog, made the header wrap in longer languages and split one task, bringing a person into the workspace, between two entry points.
- When no user matches the address, the dialog shows a quiet line under the field, "No user found. Invite by link", in place of the field hint. An instance admin sees it while typing, once the user search finds nothing; anyone else sees it after `user_not_found`. The link switches the dialog to "Invite" and, when email delivery is offered, fills in the address. A user who cannot create an invitation gets the field error on `user_not_found` instead. While no user is found, "Add member" stays disabled. The field is labelled "User" rather than "Email", and browser and password-manager autofill is off on it, because it picks a user of the instance rather than the admin's own address.
- The invitation form and the invitation rows live in the `pages/workspace-settings` slice next to the members screen. The texts are added to all seven dictionaries per the `frontend-localization` skill.

### 12. The backend builds the email link from `DATABASUS_URL`

If `email` is passed on creation, the service sends the email synchronously through the module's `Mailer` after the commit. It builds the link in the email as `<DATABASUS_URL>/invite#<token>`. So the email is available only when both the mail server and `DATABASUS_URL` are configured; otherwise a request with an address is refused with `409` before the invitation is created. A delivery failure does not roll back the invitation: the service logs the address and the cause, without the token, and answers `emailDelivery: FAILED`. The operator needs the address in the failure entry to understand which email did not arrive. The email contains the inviter's name, the workspace name, the role, the link and the expiry date. Apart from this entry, the address appears only in the audit event about the creation. The link is built from `DATABASUS_URL` without the trailing `/`, so that an address with one does not produce a double slash.

The `workspaces` module keeps the `Mailer` and `PublicURL` dependencies: the invitation email is rewritten for the link and moves into the invitations package. The `users` module gets a flag in `Deps` that says whether `DATABASUS_URL` is configured and returns it in `GET /instance-settings` as `isPublicUrlConfigured`. From it and from `isEmailConfigured`, the frontend decides whether to show the "Send the invitation by email" checkbox.

Rejected alternatives:

- **The frontend sends the address for the link.** Then any workspace admin could use a script to make the organization's mail server send an email with a link to an arbitrary site.
- **An email without a link when `DATABASUS_URL` is not set.** The link is the invitation; without it the email is useless.
- **Sending in the background.** Then the response could not report whether the email was sent, and the admin needs to know right away whether to forward the link manually.

### 13. Documentation

- In `docs/glossary.md`, the definition of "Invitation" and the list of user statuses change.
- The website pages `access-management`, `password` and `advanced-config` change in the English version and in the six translations per the synchronization rule from `website/AGENTS.md`.
- The `workspaces` row in the module table of `docs/architecture.md` already names invitations and does not change.

### 14. Modified requirements keep their old scenario names

OpenSpec 1.17 rejects a MODIFIED block that has no scenario with an old name: both `openspec validate` and archiving treat that as a lost scenario. So the scenarios `Invited account that has not finished sign-up`, `The address belongs to an invited account`, `Incomplete registration or missing password`, `Registration is incomplete` and `Invited member in the list` keep their names, while their steps describe the new behavior. They can be renamed in a separate edit of the main spec after archiving.

Rejected alternative: replacing each such requirement with a REMOVED and ADDED pair. The long requirements about sign-in and 2FA would have to be rewritten in full, and their history in the spec would break off for the sake of scenario names.

## Risks / Trade-offs

- [An operator upgraded and did not notice that registration closed: new people cannot sign up] → This is a visible change for the release notes. The sign-in screen honestly does not offer sign-up, and the admin brings people in by link or turns registration on again.
- [The migration deletes unfinished email invitations, and the admin does not see it] → These invitations would no longer give anything: people have no email with a link. An audit of the deletion is not needed; the disappearance is described in the proposal and the release notes.
- [Another table references an `INVITED` user with `RESTRICT`, and the migration fails on an upgraded instance] → Before writing the migration, go through every foreign key to `users`. The migration test creates an invited user with a membership, and `suite upgrade` runs the migration on data from the previous release.
- [Hundreds of module tests rely on open registration] → Decision 10 keeps their old conditions with one edit in `apptest`, without touching the target instances of the recovery tests, which have no accounts.
- [The token is visible in the invited person's browser history until the page removes the fragment] → The page removes the fragment right on opening, and the link is single-use and lives three days.
- [A new session from the link replaces another user's session in the same browser] → This is an ordinary session switch, which the `frontend-session` rules already cover. There is no separate warning.

## Migration Plan

1. The migration is applied at server startup, like the others. Rolling back the schema with `goose down` restores `DEFAULT TRUE` and drops the invitations table. It does not restore the deleted email invitations or the setting's previous value.
2. The release notes say that registration is closed, email invitations are deleted, and new people are brought in by link. The release notes are written at release time, not in this change.
