# account-registration Specification

## Purpose
Describes who may create an account on an instance and when: open registration, its default value and how the sign-in screen offers sign-up.

## Requirements

### Requirement: A new instance starts with registration closed

A new instance SHALL start with external registration turned off. An instance admin SHALL be able to turn it on in the instance settings. While it is on, sign-up without a token SHALL create an account with the member role and sign in to the app.

#### Scenario: Settings of a fresh instance

- **WHEN** the admin opens the instance settings right after creating the first account
- **THEN** external registration is off

#### Scenario: The admin opens registration

- **WHEN** the admin turns external registration on, and then a visitor signs up with a new address
- **THEN** the account is created with the member role, and the visitor is signed in to the app

### Requirement: The upgrade turns off external registration

Upgrading to the version with this change SHALL turn off external registration on an instance where it was on. The other instance settings SHALL stay as they were.

#### Scenario: An instance with open registration is upgraded

- **WHEN** an instance with external registration on, member invitations allowed and email 2FA required is upgraded
- **THEN** external registration is off, and member invitations and required email 2FA stay as they were

### Requirement: Closed registration admits only the first account and people invited by link

Only the invitation SHALL decide a sign-up with an invitation token, whatever the setting is: a live invitation creates an account, and a dead one gives `404` with the code `invitation_not_found`. While external registration is off, sign-up without a token SHALL create an account only if the instance has no accounts yet, and otherwise SHALL get `403` with the code `registration_closed`. This also applies to the first sign-in through Google or GitHub.

#### Scenario: The first account while registration is closed

- **WHEN** the first visitor signs up on a fresh instance with registration off
- **THEN** the account is created and administers the instance

#### Scenario: Sign-up without an invitation

- **WHEN** the instance has an account, registration is off, and a visitor signs up without an invitation token
- **THEN** the response is `403` with the code `registration_closed`, and no account is created

#### Scenario: A live token while registration is closed

- **WHEN** the instance has an account, registration is off, and a visitor signs up with the token of a live invitation
- **THEN** the account is created, and the visitor is signed in to the app as a member of the invitation's workspace

#### Scenario: A dead token while registration is open

- **WHEN** the instance has an account, registration is on, and a visitor signs up with the token of a revoked invitation
- **THEN** the response is `404` with the code `invitation_not_found`, and no account is created, although sign-up without the token would have succeeded

#### Scenario: A dead token while registration is closed

- **WHEN** the instance has an account, registration is off, and a visitor signs up with the token of an expired invitation
- **THEN** the response is `404` with the code `invitation_not_found`, and no account is created

#### Scenario: The first sign-in through a provider while registration is closed

- **WHEN** the instance has an account, registration is off, and a person without an account signs in through Google for the first time
- **THEN** the sign-in is refused with the code `registration_closed`, and no account is created

### Requirement: The sign-in screen offers sign-up only when registration is open

The public sign-in screen options SHALL report whether external registration is open. While the instance has an account and registration is off, the sign-in screen SHALL NOT show the way to sign up. On an instance without accounts, the screen SHALL still open the sign-up of the first account.

#### Scenario: Registration is closed

- **WHEN** a visitor opens an instance that has an account and registration off
- **THEN** the sign-in screen offers to sign in and does not offer to sign up

#### Scenario: Registration is open

- **WHEN** a visitor opens an instance that has an account and registration on
- **THEN** the sign-in screen offers to sign in and to sign up

#### Scenario: An instance without accounts

- **WHEN** a visitor opens a fresh instance with registration off
- **THEN** the sign-up of the first account opens and says that this account will administer the instance
