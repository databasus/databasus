# frontend-application Specification

## Purpose

Preserve existing application navigation while making startup recoverable, account capabilities explicit and the shell usable across themes, languages and screen sizes.

## Requirements

### Requirement: Startup ends in usable content or a recoverable failure

For the active session the application SHALL load the current user, instance settings and accessible workspaces before enabling account-dependent actions. Missing or failed essential data SHALL not grant edit or administrative capability. A failed essential load SHALL end its loading indicator and offer an explicit retry with translated feedback. Failure of supplementary disk or release information SHALL not prevent otherwise usable account screens from opening. Retrying startup SHALL invalidate older startup responses and SHALL not replay a user mutation.

#### Scenario: Essential startup data cannot load

- **WHEN** loading the current user, settings or workspace list fails for the current session
- **THEN** loading ends, a translated error and retry action are reachable, and protected actions remain unavailable
- **AND** retry can produce usable content without accepting an older response

#### Scenario: Supplementary information cannot load

- **WHEN** account startup succeeds but disk or release information cannot load
- **THEN** the user can still navigate the available account screens without a permanent loading indicator

### Requirement: Navigation preserves existing addresses and permission rules

The application SHALL retain its existing root, sign-in callback and Google storage callback addresses and existing screen tabs, and SHALL expose section and resource addresses as defined by frontend-navigation. An unknown address SHALL resolve through the root to the default available destination. The selected workspace SHALL be validated against the current account's loaded workspaces; an unavailable remembered or explicitly addressed selection SHALL fall back to an available workspace or the existing empty-workspace experience, and the address SHALL identify the destination actually shown. Administrative screens SHALL be available only to instance administrators. Instance administrators SHALL retain the workspace capabilities granted by the workspace-access requirements, including when their explicit workspace role is viewer. Creating a workspace SHALL retain the existing instance-setting policy. Ordinary workspace creation SHALL select the created workspace's databases destination on success. Workspace creation inline within Databasus backup configuration SHALL instead preserve the current settings page, its address, current workspace selection or absence of a selection, and the unfinished backup draft; the created workspace SHALL become available to that inline flow without navigating to its databases destination.

#### Scenario: A remembered workspace is unavailable

- **WHEN** startup finishes and the remembered workspace is absent from the current accessible list
- **THEN** the application selects an available workspace or shows the empty-workspace action according to current permissions, with the matching address
- **AND** it does not request the unavailable workspace's content

#### Scenario: An instance administrator has a viewer workspace role

- **WHEN** an instance administrator opens a workspace whose explicit role is viewer
- **THEN** the interface retains the administrator's permitted management actions

#### Scenario: A member opens the application

- **WHEN** an account without the instance administrator role completes startup
- **THEN** administrative users and instance-settings screens remain unavailable
- **AND** a link to either screen resolves to an available default destination with its matching address

#### Scenario: An existing callback address is opened

- **WHEN** the browser opens an existing sign-in or storage callback address
- **THEN** its corresponding callback flow remains reachable without a new deep link

#### Scenario: A workspace is created

- **WHEN** a permitted user successfully creates a workspace outside inline Databasus backup configuration
- **THEN** that workspace's databases screen is selected and its address becomes current

#### Scenario: A workspace is created inline in Databasus backup configuration

- **WHEN** root admin successfully creates a workspace within the backup destination flow in global settings
- **THEN** the settings page and its address, previous workspace selection or absence of one, and unfinished backup draft remain unchanged
- **AND** the flow continues with storage creation in the new workspace without opening its databases screen

### Requirement: Presentation changes preserve the active screen

Language and theme changes SHALL update the shell and migrated account screens without replacing their active lifecycle, selected workspace, entered values, open drawers or pending operations. Visible persistent errors SHALL re-render in the selected language; transient notices SHALL follow the frontend-localization lifetime exception. Shell navigation, account forms, errors and actions SHALL remain reachable at 320 CSS pixels and with text enlarged to 200 percent. Ordinary translated content SHALL wrap without page-wide horizontal overflow, clipping or overlapping actions. Each bounded content region SHALL have one vertical scroll owner. Keyboard users SHALL be able to navigate the shell and close drawers with focus restored to an available invoker.

#### Scenario: Language changes with an active profile draft

- **WHEN** a user changes language or theme while profile input or a save is pending
- **THEN** the selected screen, input and pending operation remain and persistent copy follows the selected context

#### Scenario: A narrow sidebar changes language

- **WHEN** a user chooses a language through the open sidebar at 320 CSS pixels
- **THEN** its labels update, the sidebar stays open, focus returns to the language control and the underlying screen keeps its draft

#### Scenario: Long account-form errors are shown with enlarged text

- **WHEN** a migrated account screen shows long translated errors at narrow width or with text enlarged to 200 percent
- **THEN** fields and primary actions remain reachable without overlap or page-wide horizontal overflow

### Requirement: Version checks end with their application lifecycle

A production application SHALL check the server version on startup and every five minutes. A different nonempty server version SHALL trigger at most one automatic reload within ten seconds across page loads. Development builds SHALL not poll for a production version. A failed check SHALL leave the current interface usable. Leaving the application lifecycle SHALL stop polling and prevent its pending check from triggering a reload; setting up a new lifecycle SHALL permit fresh checks.

#### Scenario: A replacement version persists across reload

- **WHEN** a version mismatch remains immediately after an automatic reload
- **THEN** another automatic reload does not occur within the ten-second cooldown

#### Scenario: A pending version check completes after cleanup

- **WHEN** the application lifecycle ends before a version check returns a mismatch
- **THEN** that response causes no reload and the old polling timer remains stopped

### Requirement: Disk summaries preserve warning visibility and severity

When disk usage is available, the desktop header SHALL show its disk summary only when used space is strictly greater than 85 percent of total space. A visible summary SHALL use the active theme's muted text color when usage is at most 95 percent and its danger text color when usage is strictly greater than 95 percent. Threshold comparisons SHALL use the returned byte counts before rounding the displayed percentage. The summary SHALL retain localized used capacity, total capacity and percentage, together with its explanatory tooltip. In the mobile menu, disk information SHALL remain available at any usage when data is available, with the same 95 percent color threshold.

#### Scenario: Ordinary disk usage is hidden in the desktop header

- **WHEN** disk usage reports 50 percent used space on desktop
- **THEN** the header does not display a disk summary

#### Scenario: The visibility threshold is exclusive

- **WHEN** disk usage reports exactly 85 percent used space on desktop
- **THEN** the header does not display a disk summary
- **WHEN** disk usage reports 86 percent used space on desktop
- **THEN** the header displays the disk summary in the active theme's muted text color

#### Scenario: Elevated disk usage is visible in muted text

- **WHEN** disk usage reports 90 percent used space on desktop
- **THEN** the header displays localized used capacity, total capacity and percentage in the active theme's muted text color
- **AND** the explanatory tooltip remains available

#### Scenario: The danger threshold is exclusive

- **WHEN** disk usage reports exactly 95 percent used space on desktop
- **THEN** the header displays the disk summary in the active theme's muted text color

#### Scenario: Critical disk usage uses danger text

- **WHEN** disk usage reports 96 percent used space on desktop
- **THEN** the header displays the disk summary in the active theme's danger text color

#### Scenario: Display rounding does not determine severity or visibility

- **WHEN** desktop disk usage is strictly greater than 85 percent but its displayed percentage rounds to 85.0 percent
- **THEN** the header displays the disk summary in the active theme's muted text color
- **WHEN** desktop disk usage is strictly greater than 95 percent but its displayed percentage rounds to 95.0 percent
- **THEN** the header displays the disk summary in the active theme's danger text color

#### Scenario: A theme change preserves warning severity

- **WHEN** a visible desktop disk summary is shown and the user changes between light and dark themes
- **THEN** the summary uses the new theme's text color for the same severity and retains its capacity and percentage

#### Scenario: Mobile disk information remains available

- **WHEN** the user opens the mobile menu with disk usage available
- **THEN** disk information is visible even at 50 percent usage
- **AND** it uses muted text at exactly 95 percent and danger text at 96 percent

### Requirement: The shell identifies the current section

The main navigation SHALL distinguish the selected section with a solid background. Its icon and any visible label SHALL use the light selected presentation in both themes, on wide and narrow viewports. Assistive technology SHALL announce the selected section as the current page, and SHALL NOT read its icon separately from its name.

#### Scenario: A section is selected on a wide viewport

- **WHEN** a user opens a section in either theme on a wide viewport
- **THEN** its navigation button has the solid selected background and the light icon
- **AND** it is the only navigation button exposed as the current page

#### Scenario: A section is selected in the narrow menu

- **WHEN** a user opens the menu in either theme on a narrow viewport
- **THEN** the selected section has the solid background with a light icon and a light label
- **AND** it is the only menu entry exposed as the current page

#### Scenario: The user moves to another section

- **WHEN** a user activates another section
- **THEN** the selected presentation and the current-page state move to that section and leave the previous one

### Requirement: Installation type is available before and after sign-in

`GET /sign-in-options` and `GET /instance-settings` SHALL return the running installation's `installationType` regardless of telemetry. During an active session the interface SHALL use the `desktop-` or `server-` prefix from instance settings to determine the mode without an extra request.

#### Scenario: First registration and ordinary sign-in

- **WHEN** a visitor without a session opens sign-in on `desktop-x64-windows`
- **THEN** the public response includes `desktop-x64-windows` with the account existence and registration flags
- **AND** the interface uses the account and registration flags to offer first registration or sign-in

#### Scenario: Reload after sign-in

- **WHEN** a user with an active session opens `server-arm64-helm` with reporting disabled
- **THEN** settings contain `server-arm64-helm` and the interface recognizes the server without requesting sign-in options

#### Scenario: Transfer to a different installation

- **WHEN** the user reloads after restoring Desktop data on a server
- **THEN** the interface receives the running server type regardless of where the backup was made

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

### Requirement: Installation type is read-only

The server SHALL preserve access rules for instance settings. Successful `PUT /instance-settings` responses SHALL include the same `installationType` as reads. Clients cannot change it through settings. Public sign-in options SHALL NOT expose Databasus backup flags, mail settings or database information. The `GET /system/version` contract stays unchanged.

#### Scenario: Administrator saves settings

- **WHEN** an administrator changes registration permissions on `desktop-arm64-rpm`
- **THEN** the request requires no installation type and both the response and subsequent read contain `desktop-arm64-rpm`
- **AND** saving preserves the running mode

#### Scenario: Administrator supplies a different type

- **GIVEN** external registration is closed on `server-x64-docker`
- **WHEN** an administrator sends an otherwise valid `PUT /instance-settings` opening registration with an extra field `installationType=desktop-x64-windows`
- **THEN** the server ignores the extra field and returns 200 with registration open and `installationType=server-x64-docker`
- **AND** the next `GET /instance-settings` confirms both values

#### Scenario: Request without a session

- **WHEN** a visitor requests sign-in options and instance settings
- **THEN** only `installationType` among the new fields is public and the settings request returns 401

#### Scenario: Agent version check

- **WHEN** an agent requests the server version
- **THEN** the response keeps its original format without `installationType`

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
