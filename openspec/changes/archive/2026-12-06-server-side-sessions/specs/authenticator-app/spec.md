# Spec Delta

## MODIFIED Requirements

### Requirement: An administrator can reset another user's app

An instance administrator SHALL be able to reset another user's authenticator app, which removes the app and its recovery codes. The same rules SHALL decide who may reset whom as decide who may deactivate whom: nobody resets their own app this way, nobody resets root admin's app, and only root admin resets another instance administrator's app. A refused reset SHALL answer 403 `permission_denied` and change nothing. A reset of an account without an app SHALL succeed and change nothing.

A reset SHALL make every pending sign-in of that account that waits for an app code unusable, and SHALL end every session of the account in the same transaction. Under the authenticator app method the account sets up a new app at its next password sign-in. Every reset that removes an app SHALL be recorded in the audit log with the administrator as author and the account named.

#### Scenario: A user lost the phone and the recovery codes

- **WHEN** an administrator resets a member's app on an instance that requires the app method, and the member then signs in with the password
- **THEN** the member is taken through a new app setup before any session is issued
- **AND** the audit log holds a record, authored by that administrator, naming the member and saying that the app was reset

#### Scenario: A sign-in in flight and a session during a reset

- **WHEN** a member has a session in one browser and a pending sign-in waiting for an app code in another, and an administrator resets the member's app
- **THEN** submitting a correct code from the old app for that pending sign-in is refused, and the existing session gets `401` with `code` `unauthenticated`

#### Scenario: Resetting one's own app

- **WHEN** an administrator sends the reset for their own account
- **THEN** the request is refused with 403 `permission_denied` and the app stays connected

#### Scenario: Resetting root admin

- **WHEN** another administrator tries to reset root admin's app
- **THEN** the request is refused with 403 `permission_denied` and the app stays connected

#### Scenario: An administrator resets another administrator

- **WHEN** an administrator who is not root admin tries to reset another administrator's app
- **THEN** the request is refused with 403 `permission_denied`

#### Scenario: Resetting an account without an app

- **WHEN** an administrator resets a member who has no app
- **THEN** the request succeeds, nothing changes, no session ends, and no audit record is written
