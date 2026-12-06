# Spec Delta

## ADDED Requirements

### Requirement: A workspace admin creates an invitation link

Only a user who may add a member with the chosen role SHALL create an invitation. A user who is not an instance admin SHALL create invitations only while the instance settings allow member invitations. An invitation SHALL carry the role `WORKSPACE_ADMIN`, `WORKSPACE_MEMBER` or `WORKSPACE_VIEWER` and a non-empty temporary name. Creation SHALL work whatever the external registration setting is.

#### Scenario: An admin invites a member while registration is closed

- **WHEN** external registration is off, and a workspace admin creates an invitation with the role `WORKSPACE_MEMBER` and the temporary name `Ivan`
- **THEN** the response contains the link token, the screen shows the ready link, and the workspace's invitation list holds `Ivan` with the role `WORKSPACE_MEMBER`

#### Scenario: An admin invites an admin

- **WHEN** a workspace admin who is not the owner creates an invitation with the role `WORKSPACE_ADMIN`
- **THEN** the response is `403` with the code `permission_denied`, and no invitation is created

#### Scenario: A member below the admin role

- **WHEN** a user with the role `WORKSPACE_MEMBER` creates an invitation
- **THEN** the response is `403` with the code `permission_denied`, and no invitation is created

#### Scenario: Member invitations are forbidden

- **WHEN** the instance settings forbid member invitations, and a workspace admin who is not an instance admin creates an invitation
- **THEN** the response is `403` with the code `permission_denied`, no invitation is created, and the members screen does not offer to invite by link

#### Scenario: Owner role or empty name

- **WHEN** an invitation is created with the role `WORKSPACE_OWNER` or with a temporary name made only of spaces
- **THEN** the response is `400` with the code `invalid_request`, and no invitation is created

### Requirement: The link is available only when the invitation is created

Only the response to creating an invitation and the invitation email, when one was requested, SHALL return the link token. The invitation list, the audit log and the server log SHALL NOT contain the link or its token. The internal database SHALL store only an irreversible hash instead of the token, so neither the database nor its backup lets anyone restore the link.

#### Scenario: Invitation list

- **WHEN** a workspace admin creates an invitation and then reads the invitation list
- **THEN** the invitation in the list contains neither the link nor its token

#### Scenario: Audit log

- **WHEN** a workspace admin creates an invitation
- **THEN** the workspace audit log records the creation of the invitation with the author, the temporary name and the role, but without the link or the token

#### Scenario: Server log

- **WHEN** a workspace admin creates an invitation, and a person checks the link and signs up by it
- **THEN** no server log entry contains the token

#### Scenario: Stored invitation

- **WHEN** a workspace admin creates an invitation
- **THEN** the invitation row in the internal database does not contain the token and stores only its SHA-256 hash

### Requirement: The link can be sent by email

Creating an invitation SHALL accept an optional email address to which the instance sends an email with a link of the form `<DATABASUS_URL without the trailing />/invite#<token>`. An address that is not an email address SHALL get `400` with the code `invalid_request`, and no invitation is created.

#### Scenario: The email is sent

- **WHEN** the mail server and `DATABASUS_URL` are configured, and a workspace admin creates an invitation with the address `ivan@example.com`
- **THEN** `ivan@example.com` receives an email with the inviter's name, the workspace name, the role, the expiry and a link that starts with `DATABASUS_URL`, and the response reports that the email was sent

#### Scenario: Instance address with a trailing slash

- **WHEN** `DATABASUS_URL` is `https://databasus.example.com/`, and a workspace admin creates an invitation with an address
- **THEN** the link in the email starts with `https://databasus.example.com/invite#` without a double slash

#### Scenario: The address is not an email address

- **WHEN** a workspace admin creates an invitation with the address `not-an-email`
- **THEN** the response is `400` with the code `invalid_request`, no invitation is created, and no email is sent

### Requirement: Email is available only when the mail server and the instance address are configured

Without a configured mail server, creating an invitation with an address SHALL get `409` with the code `email_not_configured`, and without `DATABASUS_URL` it SHALL get `409` with the code `public_url_not_configured`. In both cases no invitation is created. The screen SHALL offer sending by email only when both are configured.

#### Scenario: The mail server is not configured

- **WHEN** the mail server is not configured, and a workspace admin creates an invitation with an address
- **THEN** the response is `409` with the code `email_not_configured`, no invitation is created, and the creation dialog does not show sending by email

#### Scenario: The instance address is not configured

- **WHEN** the mail server is configured, `DATABASUS_URL` is not set, and a workspace admin creates an invitation with an address
- **THEN** the response is `409` with the code `public_url_not_configured`, no invitation is created, and the creation dialog does not show sending by email

### Requirement: The email address does not bind the sign-up

The address the email was sent to SHALL NOT restrict sign-up by the link: the person SHALL be able to sign up with any address. The address SHALL NOT be stored in the invitation or shown in the invitation list. It SHALL appear only in the audit entry about the invitation's creation and, if the email was not sent, in the log entry about the failure.

#### Scenario: Sign-up with a different address

- **WHEN** an invitation was sent to `ivan@example.com`, and a person signs up by the link with the address `ivan.petrov@example.org`
- **THEN** an account with the address `ivan.petrov@example.org` is created and has become a member of the workspace

#### Scenario: The address in the list and in the audit log

- **WHEN** a workspace admin creates an invitation with the address `ivan@example.com`
- **THEN** the invitation in the list does not contain this address, and the audit entry about the creation names it

### Requirement: An unsent email does not cancel the invitation

The email SHALL be sent only after the invitation is recorded. If the email could not be delivered, the invitation SHALL stay live, the failure SHALL be written to the server log with its cause, and the response SHALL report that the email was not sent. The screen SHALL show the link in any case and, on failure, SHALL suggest forwarding it manually.

#### Scenario: The mail server rejects the email

- **WHEN** the mail server rejects every email, and a workspace admin creates an invitation with an address
- **THEN** the invitation is in the list, the response contains the token and reports that the email was not sent, the server log records the failure with the cause and with the address masked like every address in the log, but without the token, and the screen shows the link and asks to forward it manually

### Requirement: Live invitations are visible to those who manage members

The workspace invitation list SHALL show every live invitation: the temporary name, the role and the time it expires. The list SHALL be ordered by creation, oldest first, and SHALL page with a cursor. Only a user who may add members SHALL read the list. Other members SHALL get `403` with the code `permission_denied`, and non-members SHALL get `404`. In the interface, live invitations SHALL appear in the member list as rows marked "Invitation".

#### Scenario: An invitation in the member list

- **WHEN** a workspace admin creates an invitation and opens the member list
- **THEN** the list has a row marked "Invitation" with the temporary name, the role and the expiry

#### Scenario: Workspace viewer

- **WHEN** a user with the role `WORKSPACE_VIEWER` reads the invitation list
- **THEN** the response is `403` with the code `permission_denied`

### Requirement: An invitation is valid for three days

An invitation SHALL expire three days after it is created. An expired invitation SHALL immediately disappear from the list and stop working, and then SHALL be deleted from the database.

#### Scenario: The invitation has expired

- **WHEN** more than three days have passed since the invitation was created, and expired invitations have not been deleted yet
- **THEN** the invitation is not in the list, and sign-up by its link is refused

#### Scenario: The invitation is still live

- **WHEN** less than three days have passed since the invitation was created
- **THEN** the invitation is in the list, and sign-up by its link works

#### Scenario: Deleting expired invitations

- **WHEN** expired invitations are deleted
- **THEN** the expired invitations are gone from the database, and the live ones remain

### Requirement: An invitation can be revoked

Only a user who may add a member with the invitation's role SHALL revoke the invitation. A revoked invitation SHALL disappear from the list, and its link SHALL stop working. Revoking an invitation that does not exist, has expired, has already been used or has already been revoked SHALL get `404` with the code `not_found`. Revocation SHALL be recorded in the workspace audit log.

#### Scenario: An admin revokes an invitation

- **WHEN** a workspace admin revokes an invitation with the role `WORKSPACE_MEMBER` and the temporary name `Ivan`
- **THEN** the invitation is not in the list, sign-up by its link is refused, and the workspace audit log records the revocation with this admin as the author, the temporary name `Ivan` and the role

#### Scenario: An admin revokes an admin invitation

- **WHEN** a workspace admin who is not the owner revokes an invitation with the role `WORKSPACE_ADMIN`
- **THEN** the response is `403` with the code `permission_denied`, and the invitation stays in the list

#### Scenario: The invitation is already gone

- **WHEN** a workspace admin revokes an invitation that has already been used, has expired or has been revoked
- **THEN** the response is `404` with the code `not_found`

### Requirement: The link opens sign-up by invitation

An opened link with a live invitation SHALL show the sign-up form with the workspace name and with the temporary name in the name field. The form SHALL ask for an email address and a password and SHALL NOT offer Google or GitHub. The page SHALL work whatever the external registration setting is.

#### Scenario: The link while registration is closed

- **WHEN** a person without a session opens a live invitation link on an instance with registration off
- **THEN** they see the sign-up form with the workspace name and the temporary name, without the Google and GitHub buttons

### Requirement: Signing up by the link makes the person a member

Sign-up with a live link SHALL create an account with the instance member role and a password, make it a member of the workspace with the invitation's role and sign in to the app. The account name SHALL be what the person entered in the form. The account, the membership and the destruction of the invitation SHALL happen together: all or nothing. Joining SHALL be recorded in the workspace audit log.

#### Scenario: The invited person signs up

- **WHEN** a person signs up by the link of an invitation with the role `WORKSPACE_VIEWER`, entering the name `Ivan Petrov`
- **THEN** they are signed in to the app, the workspace is among their workspaces with the role `WORKSPACE_VIEWER`, their name is `Ivan Petrov`, and the invitation is no longer in the list

#### Scenario: Joining in the audit log

- **WHEN** a person signs up by the link of an invitation with the role `WORKSPACE_VIEWER`
- **THEN** the workspace audit log records joining by invitation with the new user as the author and the role `WORKSPACE_VIEWER`

#### Scenario: The address is already taken

- **WHEN** a person signs up by the link with an address that already has an account
- **THEN** the response is `409` with the code `email_taken`, no account is created, and the invitation stays live

### Requirement: The link works once

After a successful sign-up by the link, the link SHALL stop working. Of two simultaneous sign-ups by the same link, exactly one SHALL succeed.

#### Scenario: A repeated sign-up by the same link

- **WHEN** someone has already signed up by the link, and a second person signs up by it with a different address
- **THEN** the response is `404` with the code `invitation_not_found`, and no second account is created

#### Scenario: Two sign-ups at once

- **WHEN** two people sign up by the same link at the same time with different addresses
- **THEN** exactly one account is created, and exactly one new member appears in the workspace

### Requirement: A dead link does not reveal the reason

Checking a link and signing up by it SHALL answer the same `404` with the code `invitation_not_found` if the invitation has expired, has been used or revoked, its workspace has been deleted, or it never existed. On this response the invitation page SHALL show the warning "Invitation not found or expired" and SHALL NOT show the sign-up form.

#### Scenario: A person opens an expired link

- **WHEN** a person opens the link of an expired invitation
- **THEN** the page shows "Invitation not found or expired" without the sign-up form

#### Scenario: Responses for different reasons

- **WHEN** the links of an expired, a used, a revoked and a made-up invitation and of an invitation to a deleted workspace are checked
- **THEN** all five responses are the same: `404` with the code `invitation_not_found`

### Requirement: The upgrade deletes unfinished email invitations

Upgrading to the version with this change SHALL delete the users who were invited by email and did not finish sign-up, together with their workspace memberships. Other users and members SHALL stay unchanged.

#### Scenario: A workspace with an unfinished email invitation

- **WHEN** an instance is upgraded where a workspace holds an active member and an address invited by email without a finished sign-up
- **THEN** after the upgrade the member list holds only the active member, and there is no user with the invited address

## MODIFIED Requirements

### Requirement: An unknown address in the web app leads to the main screen

The web app SHALL send any address it has no page for to its root, replacing the unknown address in the browser history. It SHALL never render a blank page for such an address. This includes the `/sign-up` address that earlier invitation emails link to.

#### Scenario: Link from an earlier invitation email

- **WHEN** a visitor who is not signed in opens `<public address>/sign-up`
- **THEN** the browser ends up at the root of the web app and the entry screen is shown

#### Scenario: Unknown address while signed in

- **WHEN** a signed-in user opens an address the web app has no page for
- **THEN** the browser ends up at the root of the web app and the user's main screen is shown

#### Scenario: Back navigation after the redirect

- **WHEN** a visitor is sent from an unknown address to the root and then presses the browser's back button
- **THEN** the browser returns to the page before the unknown address instead of to the unknown address again

## REMOVED Requirements

### Requirement: The invitation email leads to the sign-up form

**Reason**: The email invitation is replaced by an invitation link. The email is now optional and leads not to the instance's main page but to the invitation link, as the requirement "The link can be sent by email" describes.

**Migration**: A workspace admin creates an invitation link and forwards it manually or checks sending by email.

### Requirement: An invitation is recorded before its email is sent

**Reason**: An invitation no longer creates a user and a member: they appear only on sign-up by the link. The email has become optional, and the requirement "An unsent email does not cancel the invitation" describes its order.

**Migration**: Not needed. Unfinished email invitations are deleted on upgrade.
