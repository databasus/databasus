# Spec Delta

## MODIFIED Requirements

### Requirement: Only root admin exports the master key, with an emailed code when the instance requires two-factor sign-in

Export SHALL require root admin's active browser session or valid personal API token. Ordinary instance administrators and workspace members SHALL receive no key or export capability.

When the instance does not require two-factor sign-in, either root-admin credential SHALL be sufficient, and the export SHALL ask for no further identity confirmation, whether or not root admin has a connected authenticator app. Anyone holding either credential can then download the key; requiring two-factor sign-in is the protection against that. A confirmation request SHALL then be refused with 409 `identity_proof_unavailable`.

When the instance requires two-factor sign-in, by either method, export SHALL additionally require a single-use confirmation by root admin's second factor:

- When root admin has a connected authenticator app, the confirmation SHALL be a current app code or an unused recovery code, checked under the rules of the `authenticator-app` spec. Requesting a confirmation SHALL send no mail, SHALL need no mail server, and SHALL answer that the app code is expected, with no expiry time.
- Otherwise the confirmation SHALL be a code sent to root admin's address through the configured system mail server and bound to the exact session or personal token that requested it and to the export purpose. When the instance has no mail server or root admin's address is not usable, a confirmation request SHALL be refused with 409 `identity_proof_unavailable`. This holds under the authenticator app method too, for a root admin whose app was reset or who signs in only through an external identity provider.

The account password SHALL NOT be accepted as this confirmation. A missing, wrong, expired, reused or wrong-purpose code SHALL yield no key.

The downloaded file SHALL contain exactly the existing key; export SHALL NOT regenerate the key or change its bytes.

#### Scenario: Root admin downloads without two-factor sign-in

- **WHEN** the instance does not require two-factor sign-in and root admin obtains the key through the export
- **THEN** the file contains exactly the existing key and the installed key is unchanged
- **AND** no password or code was requested

#### Scenario: Root admin with an app on an instance without the requirement

- **WHEN** the instance does not require two-factor sign-in, root admin has a connected app, and root admin requests a confirmation
- **THEN** the request is refused with 409 `identity_proof_unavailable` and the export succeeds without a code

#### Scenario: Root admin downloads with two-factor sign-in

- **WHEN** the instance requires two-factor sign-in, root admin has no connected app, and root admin requests a code, receives it and supplies it with the download
- **THEN** the file contains exactly the existing key

#### Scenario: Root admin confirms with the app

- **WHEN** the instance requires two-factor sign-in, root admin has a connected app, and root admin requests a confirmation and then supplies a current app code with the download
- **THEN** the confirmation answer names the app method and carries no expiry time, no mail is sent, and the file contains exactly the existing key

#### Scenario: Root admin confirms with a recovery code on an instance without a mail server

- **WHEN** the instance requires the authenticator app method and has no mail server, and root admin with a connected app supplies a recovery code with the download
- **THEN** the file contains exactly the existing key and that recovery code stops working

#### Scenario: Root admin without an app under the app method and without mail

- **WHEN** the instance requires the authenticator app method and has no mail server, root admin's app was reset or disconnected, and root admin requests a confirmation
- **THEN** the answer is 409 `identity_proof_unavailable` and no key is transferred

#### Scenario: Two-factor sign-in is required and no valid code is supplied

- **WHEN** the instance requires two-factor sign-in and root admin requests an export without a code, with a wrong, expired or already used emailed code, with a code issued for a recovery, with a wrong app code, with an app code already used in the same 30-second period, or with only the account password
- **THEN** the request is refused and no key is transferred

#### Scenario: Another administrator requests a download

- **WHEN** another administrator directly requests key export
- **THEN** the request is refused with 403 and no key is transferred

#### Scenario: Root admin uses a personal token for both steps

- **WHEN** an agent requests email confirmation with root admin's token and supplies the owner's valid code with that same token
- **THEN** the export issues the usual single-use download credential

#### Scenario: An emailed code crosses credentials

- **WHEN** the caller submits an emailed export code using a different root-admin token or session
- **THEN** the export fails with `400 identity_proof_invalid` and issues no download credential
