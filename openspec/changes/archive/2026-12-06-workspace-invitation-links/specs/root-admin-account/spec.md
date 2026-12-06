# Spec Delta

## MODIFIED Requirements

### Requirement: Sign-in explains refusals without disclosing other accounts

A failed password sign-in SHALL distinguish an unknown email address, an incorrect password and an account with no password. The response SHALL carry a stable, specific error code for its cause. These refusals SHALL answer 401 and SHALL issue no access token. An account without a password SHALL be refused cleanly and SHALL leave the instance serving other requests.

For an account with no password, the response SHALL distinguish guidance to use Google, GitHub, either provider, or neither provider. A provider SHALL be recommended only when it is linked to that account and configured on the instance. A stored password SHALL remain usable regardless of linked OAuth providers.

A failed sign-in SHALL NOT disclose another account's address, suggest the `admin` login, or reveal how many accounts the instance holds. This applies regardless of how many accounts there are. An owner who does not know their administrator address retains the existing host-console recovery path.

**BREAKING**: the shared `invalid_credentials` answer is replaced by specific refusal codes. Clients can distinguish whether the submitted address has an account; no compatibility alias for the removed code is retained.

#### Scenario: Mistyped address on a single-user instance

- **WHEN** an anonymous visitor attempts to sign in to an instance that holds only its administrator, using an address that does not exist
- **THEN** the response identifies the submitted address as unknown
- **AND** it does not name another address, mention the login `admin` or reveal the account count

#### Scenario: Password sign-in for an account that has no password

- **WHEN** somebody submits the password form for an account without a password
- **THEN** the response identifies the absence of a password and recommends only linked, configured OAuth providers
- **AND** the instance keeps answering every other request

#### Scenario: Unknown address and wrong password

- **WHEN** one sign-in uses an address that belongs to no account and another uses an existing account's address with a wrong password
- **THEN** both receive 401 with different codes identifying the respective causes

#### Scenario: Invited account that has not finished sign-up

- **WHEN** a live workspace invitation link exists and somebody signs in with an address that has no account
- **THEN** the response is the unknown-address refusal, as for any address without an account

#### Scenario: Deactivated account with a wrong password

- **WHEN** somebody signs in to a deactivated account with a wrong password
- **THEN** the response is the same as for an active account with a wrong password

#### Scenario: Deactivated account with its correct password

- **WHEN** somebody signs in to a deactivated account with its correct password
- **THEN** the response says that the account is deactivated and carries no access token

#### Scenario: Both linked providers are available

- **WHEN** an account has no password and is linked to both Google and GitHub, and both providers are configured
- **THEN** the refusal recommends either Google or GitHub

#### Scenario: A linked provider is unavailable

- **WHEN** an account has no password and one or more of its linked providers are no longer configured
- **THEN** the refusal recommends only its remaining linked, configured providers
- **AND** it recommends no OAuth provider if none meets both conditions

#### Scenario: A configured provider is not linked

- **WHEN** an account has no password and an instance-configured provider is not linked to that account
- **THEN** the refusal does not recommend that provider

#### Scenario: OAuth account also has a password

- **WHEN** an active account has a password as well as an OAuth link and its correct password is submitted
- **THEN** password sign-in proceeds to the session or required second-factor step

### Requirement: Creating the same account from the host again changes nothing

Running the command for an address that already belongs to an active account holding the requested role and a password SHALL succeed. It SHALL report that the account already exists, that nothing changed and that its password was not changed, and SHALL leave that account's password, name and sessions untouched. A deployment can therefore run the command on every rollout.

Running the command for an address that belongs to any other account SHALL fail and change nothing. This covers an account holding the other role, a deactivated account and an account without a password, such as one created through Google or GitHub.

#### Scenario: Re-running provisioning on every deployment

- **WHEN** an operator runs the same create command twice, with a different password the second time
- **THEN** the second run succeeds and reports that nothing changed and that the password was not changed
- **AND** the account still signs in with the first password

#### Scenario: The address belongs to an account with another role

- **WHEN** an operator creates an administrator account for an address that a member account already holds
- **THEN** the command fails, and that account is still a member with its old password

#### Scenario: The address belongs to a deactivated account

- **WHEN** an operator creates an account for an address whose account is deactivated
- **THEN** the command fails, and the account stays deactivated

#### Scenario: The address belongs to an invited account

- **WHEN** a live workspace invitation link exists and an operator creates an account for an address that has no account
- **THEN** the account is created, and the invitation stays live

#### Scenario: The address belongs to an account without a password

- **WHEN** an operator creates an administrator account for an address whose active administrator account signs in through Google or GitHub and has no password
- **THEN** the command fails, and the account still has no password

### Requirement: Specific sign-in refusals remain behind existing attempt controls

Human verification, when configured, and the existing limit of ten attempts per submitted address within a minute SHALL run before account-specific sign-in refusals. The controls SHALL count unknown addresses, accounts without passwords and incorrect passwords alike. Once the limit is reached, the response SHALL be 429 `rate_limited` without an account-specific reason.

#### Scenario: Any refusal exhausts the address limit

- **WHEN** ten sign-in attempts for the same address have been accepted by the limiter within a minute, regardless of their refusal cause
- **THEN** the next attempt receives 429 `rate_limited` rather than a specific account refusal

#### Scenario: Human verification fails

- **WHEN** a sign-in request fails the configured human-verification challenge
- **THEN** it receives the human-verification refusal without an account-specific reason
