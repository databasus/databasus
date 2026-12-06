# Proposal

## Why

Today a person can be invited to a workspace only by email. The admin has to know the address in advance, and the invited person has to sign up with exactly that address. Inviting by link is more convenient: the link can be sent through any messenger, and the person enters their address themselves when signing up.

Besides, most users run Databasus for themselves and do not need open registration. So it will be off by default, and new people will be brought in by links.

## What Changes

- External registration is off by default on a new instance. A migration turns it off on running instances too. **BREAKING** for operators who relied on open registration: after the upgrade they need to turn it on again in the instance settings.
- The first sign-up on an instance without accounts stays available whatever the setting is, and the first account still administers the instance.
- While registration is closed and the instance already has accounts, the sign-in screen does not offer to sign up. The sign-up form opens only through an invitation link.
- New: a single-use invitation link to a workspace.
  - The workspace admin sets the role and a temporary name. The admin sees the link once, right after creating it.
  - The link is valid for 3 days. An expired invitation is deleted.
  - While the invitation is live, it appears in the workspace member list as an "Invitation" row with the temporary name, the role and the expiry. The invitation can be revoked.
  - The person who follows the link signs up with a password and enters their email address and name themselves. Their name replaces the temporary one. After signing up, they become a member of the workspace with the role from the invitation. This also works while registration is closed.
  - The invitation page offers no sign-up through Google or GitHub.
  - If the mail server and `DATABASUS_URL` are configured, the link can be sent by email right away: the creation dialog has a checkbox and an address field. The address only says where to send the email, and anyone can sign up by the link with any address. If the email was not sent, the invitation stays, and the screen suggests forwarding the link manually.
  - Expired, used, revoked and non-existent links give the warning "Invitation not found or expired".
- **BREAKING**: the email invitation is removed entirely.
  - Adding an address that has no account to a workspace answers with an error. Existing users are still added by email.
  - Removed: binding an invitation to an address, the user status `INVITED`, the sign-in error code `registration_incomplete`, the `outcome` field (the outcomes `ADDED` and `INVITED`) in the response to adding a member and the member's `isInvited` field in the API.
  - Signing up with an invited address no longer completes anything. While registration is closed, `POST /users` signs up only the instance's first account or a person with a live invitation link.
  - A migration deletes unfinished email invitations together with their workspace memberships. Admins invite these people again by link if needed.
- New in the API:
  - `GET /sign-in-options` reports whether registration is open;
  - creating, listing page by page and revoking workspace invitations;
  - a public link check that returns the workspace and the temporary name;
  - `POST /users` accepts an invitation token;
  - creating an invitation accepts an optional `email`, answers with the `emailDelivery` field and refuses with `409 email_not_configured` and `409 public_url_not_configured`;
  - `GET /instance-settings` reports `isPublicUrlConfigured`.

## Capabilities

### New Capabilities

- `account-registration`: who may create an account and when: the setting's default value and its migration, closed registration, the way to sign up on the sign-in screen.

### Modified Capabilities

- `workspace-invitations`: the email invitation with its email is replaced by a single-use link: creation, expiry, revocation, the invitation page, sign-up by the link, deletion of old email invitations on upgrade.
- `workspace-members`: adding an address without an account no longer invites but answers with an error. The member list no longer marks invited users.
- `root-admin-account`: the invited account with unfinished sign-up leaves the sign-in refusals, the attempt limit and creating an account from the console.
- `two-factor-authentication`: unfinished sign-up leaves the refusals that send no code.
- `frontend-session`: the sign-in form no longer explains unfinished sign-up.
- `outgoing-email`: without a mail server, an invitation with an address is refused rather than skipped with a log entry.

## Impact

- Backend, the `users` module: the setting's default value, sign-up by invitation token, removal of the `INVITED` status, `InviteUser`, `ActivateInvitedUser` and the `registration_incomplete` code, a field in the `GET /sign-in-options` response. The module contract gets `CanInviteUsers` instead of `InviteUser`. The instance settings report whether `DATABASUS_URL` is set.
- Backend, the `workspaces` module: a new invitations table, operations on it, accepting the invitation on sign-up, an invitation email with the link instead of the old one. The `Mailer` and `PublicURL` dependencies stay.
- Migrations: the default value and turning registration off, deletion of `INVITED` users and their memberships, the invitations table.
- The `backend/api/openapi.yaml` contract and the generated clients and types.
- The backend test application: the helper that signs up users in tests relies on open registration.
- Frontend: the sign-in screen, a new invitation page, the workspace member list, the dictionaries of all languages.
- Documentation: `docs/glossary.md`, the website pages `access-management`, `password` and `advanced-config` in all languages.
- The change answers to the rules of the root `AGENTS.md`, `backend/AGENTS.md`, `frontend/AGENTS.md` and `website/AGENTS.md`.

### Out of scope

- Accepting a link with an existing account. Existing users are added by email, as now.
- Sign-up through Google or GitHub by link. Later such a user can sign in through Google or GitHub with the same email address, and the provider gets linked to the account.
- Showing the link again after creation and changing the role or the name of a created invitation. Instead, the invitation is revoked and a new one is created.
- The default values of other instance settings: workspace creation by members, member invitations, 2FA.
- The order of creating the first account on an empty instance.
