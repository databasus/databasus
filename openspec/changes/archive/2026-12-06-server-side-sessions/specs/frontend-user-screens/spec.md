# Spec Delta

## ADDED Requirements

### Requirement: The profile lists the devices that are signed in

The profile SHALL show a "Devices" block with one entry per active session, newest activity first. Each entry SHALL show the translated kind of device, the sign-in date as an absolute date and the last activity as a relative time, on separate lines. The current session SHALL carry a neutral "This device" mark and read "Active now". A failed load SHALL show a translated error with a retry.

#### Scenario: A user signed in on two devices

- **WHEN** a user signed in on a Mac and an iPhone opens the profile on the Mac
- **THEN** the block lists "macOS" marked "This device" with "Active now", and "iPhone" with its absolute sign-in date and a relative last activity such as "Active 2 hours ago"

#### Scenario: Every kind of device has a label

- **WHEN** the interface language is any supported language
- **THEN** each of the kinds `IPHONE`, `IPAD`, `ANDROID`, `WINDOWS`, `MACOS`, `LINUX` and `OTHER` is shown with a label in that language

#### Scenario: One computer signed in twice

- **WHEN** a user signed in twice from the same Mac opens the profile
- **THEN** the block shows two "macOS" entries, one per session

#### Scenario: The list cannot load

- **WHEN** loading the sessions fails
- **THEN** the block shows a translated error with a retry, and the rest of the profile stays usable

### Requirement: The Devices block holds both ways of signing out

The "Devices" block SHALL offer two actions, "Sign out" and "Sign out on all devices", and no other block of the profile SHALL offer signing out. "Sign out on all devices" SHALL open a confirmation that says the user must sign in again on every device, this one included. Confirming SHALL end every session and show the sign-in screen. Cancelling SHALL change nothing. A refusal SHALL keep the user signed in and show a translated error.

#### Scenario: Where signing out is offered

- **WHEN** a signed-in user opens the profile
- **THEN** the "Devices" block shows "Sign out" and "Sign out on all devices"
- **AND** the information block shows no sign-out button

#### Scenario: Confirming

- **WHEN** the user presses "Sign out on all devices" and confirms
- **THEN** every session of the user ends and the browser shows the sign-in screen

#### Scenario: Cancelling

- **WHEN** the user opens the confirmation and cancels
- **THEN** the dialog closes and every session keeps working

#### Scenario: The server refuses

- **WHEN** the request to sign out on all devices fails
- **THEN** the dialog shows a translated error and the user stays signed in
