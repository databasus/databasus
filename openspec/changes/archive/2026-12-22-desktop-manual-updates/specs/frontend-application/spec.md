# Spec Delta

## MODIFIED Requirements

### Requirement: The new-version link explains itself

On wide viewports, where the shell shows the running version, the shell SHALL check for a newer release at startup and hourly while the session stays open, including while the window or tab is hidden, and SHALL show a small status dot that links to the latest release when a newer release exists. The link SHALL explain that a new version is available in a translated tooltip on pointer hover and keyboard focus, and SHALL have the same text as its accessible name.

#### Scenario: A newer release exists

- **WHEN** the latest release is newer than the running version and the user hovers over or focuses the new-version link on a wide viewport
- **THEN** the translated new-version explanation appears and the link leads to the latest release

#### Scenario: A newer release publishes while the session stays open

- **WHEN** a signed-in release build initially finds no newer release and a newer release becomes available before the next hourly check, even while the window or tab is hidden (such as in the system tray)
- **THEN** the hourly check detects the newer release and displays the new-version link without requiring a page reload

#### Scenario: No newer release exists

- **WHEN** the running version is the latest release, the application runs as a development build, or the release lookup fails
- **THEN** no new-version link is shown
