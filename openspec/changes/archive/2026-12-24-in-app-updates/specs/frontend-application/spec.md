# Spec Delta

## MODIFIED Requirements

### Requirement: The full installation type appears below the version

At widths where the main interface displays the version, it SHALL show the full `installationType` from current settings in the lower left corner. The wide sidebar SHALL extend to the bottom edge. Show the version, mode, method and architecture on four compact, left-aligned lines in the same font without clipping or overlap. When an update is available, a green dot SHALL appear immediately after the architecture. The dot pulses gently unless reduced motion is enabled.

#### Scenario: Desktop without container configuration

- **WHEN** the interface receives `desktop-x64-windows` or `desktop-arm64-deb` without container configuration
- **THEN** it displays `desktop`, `windows`, `x64` or `desktop`, `deb`, `arm64` on separate lines

#### Scenario: Installation type tooltip

- **WHEN** a user hovers over any installation detail
- **THEN** no installation tooltip appears
- **AND** if an update is available, the update card opens with a localized heading announcing the new version

#### Scenario: Server on a different architecture

- **WHEN** an x64 browser opens `server-arm64-helm` with reporting disabled
- **THEN** the label reads `server`, `helm`, `arm64` on separate lines
- **AND** after switching to `server-x64-docker` and reloading, the same lines show `server`, `docker`, `x64`

#### Scenario: Settings pending or unavailable

- **WHEN** the initial settings response is delayed or fails
- **THEN** the application leaves all three installation rows empty without showing a default, a previous session value or `unknown`
- **AND** a successful retry displays the full type without an additional request

#### Scenario: Update available

- **WHEN** an update is available on `server-x64-docker` in a wide window
- **THEN** all four lines form one accessible control with the green dot after `x64`
- **AND** the version and installation details use the same font size
- **AND** without an update only the version and full type appear

#### Scenario: Narrow window

- **WHEN** the viewport is 320 CSS pixels wide and an update is available
- **THEN** the version, installation type and update control are hidden

## REMOVED Requirements

### Requirement: The new-version link explains itself

**Reason**: A direct link and tooltip cannot hold interactive update actions.
**Migration**: Open the update popover from the whole footer. No saved preference or URL changes.

## ADDED Requirements

### Requirement: Explore an update from the footer

Browser release builds SHALL check for newer stable releases at startup and hourly, even while hidden. Installed Desktop SHALL use its background downloader's result. On wide screens the entire four-line footer including the dot SHALL open an interactive popover on hover, focus or activation. The accessible name SHALL include the version and localized update message. The popover SHALL show that message as its heading and omit notes, release links and interruption warnings.

#### Scenario: A newer release publishes while the session stays open

- **WHEN** a background check detects a newer release while the tab or window is hidden
- **THEN** the update appears without reloading or bringing the window forward

#### Scenario: No newer release exists

- **WHEN** the running version is current or newer, the build is for development, or no valid release has been obtained
- **THEN** the version has no dot or update action and navigation remains usable

#### Scenario: Use the popover with a pointer

- **WHEN** the user hovers over any footer line or the dot and moves into the popover
- **THEN** it stays open across the gap and while the user moves, scrolls or uses its controls
- **AND** leaving both areas without keyboard focus inside, or clicking outside, dismisses it without navigating

#### Scenario: Use the popover without hovering

- **WHEN** the user taps the row or reaches it by keyboard
- **THEN** the popover opens without taking over the screen and its actions are reachable by keyboard
- **AND** Escape closes it and returns focus to the version row without reopening the popover
- **AND** Enter or Space on the focused row opens it again

#### Scenario: Wait for the installation type

- **WHEN** settings are pending or unavailable
- **THEN** disable the update button and keep the popover closed until the current installation is known

### Requirement: Follow Desktop download progress

The popover SHALL show live background download progress and replace it with a single “Update now” action when the current installer is ready. It MUST NOT offer cancellation, postponement, a download preference or a second confirmation.

#### Scenario: Reopen during download

- **WHEN** the user opens the popover during a transfer with a known size
- **THEN** show a spinner, a progress bar and a percentage based on bytes received, including progress made while closed
- **AND** switching language updates the labels without resetting progress

#### Scenario: Install from the popover

- **WHEN** the download becomes ready while the popover is open
- **THEN** replace progress with only “Update now”
- **AND** one activation opens the package even during a backup or restore
- **AND** the button shows a loading indicator and prevents repeat activation while the OS handles the request

#### Scenario: The package cannot be prepared

- **WHEN** the matching installer is unavailable, the transfer fails or the local updater cannot run
- **THEN** explain that automatic download is unavailable and offer one manual download link to the official Desktop installers in place of “Update now”

#### Scenario: The installer cannot open

- **WHEN** the OS fails to open the downloaded package
- **THEN** offer “Show in folder” for that file in place of “Update now”

### Requirement: Copy server upgrade instructions

The server popover SHALL show commands for the current method and the copyable prompt “AI, please upgrade my Databasus to the latest version.” An accessible copy icon inside each field SHALL copy only its own block, report success or failure and leave the text selectable. Omit explanatory prose. It MUST NOT run commands, submit the prompt or expose local credentials.

#### Scenario: Docker or Compose

- **WHEN** the installation reports Docker
- **THEN** show Docker and Docker Compose commands together separated by a translated “or”, followed by the AI prompt
- **AND** the Docker block copies only `docker pull databasus/databasus:latest`
- **AND** the Compose example runs `docker compose up -d --pull always databasus`

#### Scenario: Helm

- **WHEN** the installation reports Helm
- **THEN** show a Helm upgrade command with the target version and preserved values, followed by the AI prompt
- **AND** omit Docker instructions and local installation actions
