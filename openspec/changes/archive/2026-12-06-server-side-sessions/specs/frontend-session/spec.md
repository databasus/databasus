# Spec Delta

## MODIFIED Requirements

### Requirement: Obsolete requests cannot end or repopulate the current session

Authentication refusal SHALL apply only to the still-active session that authorized the request. Work started under an ended or replaced session SHALL not publish account data, completion callbacks or feedback into the current interface. An abandoned sign-in attempt SHALL not activate a session after a newer attempt or session transition supersedes it.

#### Scenario: An old session receives a late unauthorized response

- **WHEN** a request authorized by an earlier session receives an unauthorized response after a new sign-in has completed
- **THEN** the newer session remains active with its account data intact
- **AND** the old response causes no navigation, reload or stale feedback

#### Scenario: Startup finishes after logout

- **WHEN** startup data for an account arrives after that account signs out
- **THEN** it does not restore the account's screen, workspaces or capabilities

#### Scenario: A replaced sign-in finishes late

- **WHEN** an earlier sign-in attempt completes after it was abandoned for a newer attempt
- **THEN** the earlier completion does not replace the active attempt or session

## ADDED Requirements

### Requirement: The interface keeps no session credential

The interface SHALL NOT receive, store or send a session token itself. The browser SHALL carry the session only in its `HttpOnly` cookie. Of the session, the interface SHALL keep only the signed-in user's ID in `localStorage`, and it SHALL remove a token an earlier release stored there. Requests SHALL carry no `Authorization` header.

#### Scenario: After a sign-in

- **WHEN** a user completes a sign-in
- **THEN** neither `localStorage`, `sessionStorage` nor `document.cookie` holds the session token
- **AND** of the session, `localStorage` holds only the user's ID

#### Scenario: A browser upgraded from the earlier release

- **WHEN** a browser that stored a session token under the earlier release opens the upgraded interface and goes through startup or sign-in
- **THEN** `localStorage` no longer holds that token

#### Scenario: An authorized request

- **WHEN** the signed-in interface loads account data
- **THEN** the request carries no `Authorization` header and is authorized by the cookie the browser sends

### Requirement: Startup asks the server whether the session is still alive

When a user ID is stored, startup SHALL load that user from the server before showing account screens. A `401` SHALL end the stored session and show the ordinary sign-in screen without an error message. Without a stored user ID, startup SHALL show the sign-in screen. Reloading the page with a live session SHALL keep the user signed in.

#### Scenario: Reloading a signed-in page

- **WHEN** a signed-in user reloads the page
- **THEN** the same account opens without a new sign-in

#### Scenario: The session ended while the page was closed

- **WHEN** the page opens with a stored user ID and the server answers the user load with `401`
- **THEN** the ordinary sign-in screen is shown and the stored user ID is removed

#### Scenario: No stored user ID

- **WHEN** the page opens without a stored user ID
- **THEN** the sign-in screen is shown without loading account data

### Requirement: Signing out ends the session on the server

Signing out SHALL ask the server to end the current session and then clear the interface state as a session transition does. When the server cannot be reached or refuses, the interface SHALL still clear its state and show the sign-in screen. Signing out on all devices SHALL clear the state only after the server confirms it, because a failure leaves the other devices signed in.

#### Scenario: Signing out

- **WHEN** a signed-in user signs out
- **THEN** the server ends the session, the interface shows the sign-in screen, and the old cookie no longer authorizes requests

#### Scenario: The server is unreachable

- **WHEN** a user signs out while the server cannot be reached
- **THEN** the interface still clears the account state and shows the sign-in screen

#### Scenario: The server refuses the sign-out

- **WHEN** a user signs out and the server answers with an error
- **THEN** the interface still clears the account state and shows the sign-in screen

#### Scenario: Signing out on all devices

- **WHEN** a user confirms signing out on all devices
- **THEN** every session of the user ends on the server and this browser shows the sign-in screen
