# Spec Delta

## ADDED Requirements

### Requirement: The profile manages personal API tokens

The profile SHALL list tokens separately from devices with each token's name and creation time. Users SHALL be able to create a token with just a name and delete it individually. Closing the creation dialog SHALL return focus to the available trigger. If the creation response is lost or a server or gateway failure leaves the outcome uncertain, the profile SHALL refresh the list without repeating the request and ask the user to check the list before trying again.

#### Scenario: Creating a token for monitoring

- **WHEN** a user opens the creation form
- **THEN** the form shows only the name field and the actions to create the token or cancel

#### Scenario: Deleting one of several tokens

- **GIVEN** the confirmation shows the selected token's name and localized creation time
- **WHEN** the user confirms “Delete token” in the profile
- **THEN** that entry disappears on success and the remaining tokens and signed-in devices stay available

### Requirement: A new secret is visible only in its creation result

The profile SHALL let the user copy the secret immediately after creation and explain that it cannot be shown again. The application SHALL NOT retain the secret in persistent browser storage, the token list or the next user's session.

#### Scenario: The browser refuses to copy

- **WHEN** the user tries to copy the new token and the clipboard write fails
- **THEN** a notification suggests copying manually and the result stays open with the same selectable secret

#### Scenario: The result is closed

- **WHEN** the user closes the creation result and reopens the profile
- **THEN** the token is listed without a way to reveal or copy its secret again

#### Scenario: The account changes during issuance

- **WHEN** a creation response arrives after the requesting account has signed out
- **THEN** the secret is not displayed to the next user

#### Scenario: Another tab ends or replaces the session

- **WHEN** the stored account changes in another tab while the creation result is open
- **THEN** the result closes and the previous account's token can no longer be copied
