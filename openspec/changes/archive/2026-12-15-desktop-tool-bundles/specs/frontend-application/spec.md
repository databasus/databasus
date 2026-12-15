## MODIFIED Requirements

### Requirement: The full installation type appears below the version

At widths where the main interface displays the version, it SHALL show the full `installationType` from current settings on the next line in the lower left corner. The type SHALL fit on one line without clipping or overlapping navigation or content. When an update is available, a green dot linking to the release occupies a third row. All rows align left.

#### Scenario: Desktop without container configuration

- **WHEN** the interface receives `desktop-x64-windows` or `desktop-arm64-deb` without container configuration
- **THEN** it displays the corresponding string in full below the version

#### Scenario: Installation type tooltip

- **WHEN** a user hovers over `desktop-x64-pacman` or focuses it with the keyboard
- **THEN** a localized tooltip explains the mode, processor architecture and installation method in order
- **AND** changing language translates the open tooltip while preserving `desktop-x64-pacman`

#### Scenario: Server on a different architecture

- **WHEN** an x64 browser opens `server-arm64-helm` with reporting disabled
- **THEN** the label reads `server-arm64-helm`
- **AND** after switching to `server-x64-docker` and reloading, the same position shows `server-x64-docker`

#### Scenario: Settings pending or unavailable

- **WHEN** the initial settings response is delayed or fails
- **THEN** the application leaves the second row empty without showing a default, a previous session value or `unknown`
- **AND** a successful retry displays the full type without an additional request

#### Scenario: Update available

- **WHEN** an update is available on `server-x64-docker` in a wide window
- **THEN** the version appears above `server-x64-docker` with a green release link below it on the left, an accessible name and a tooltip on hover and focus
- **AND** reducing the label font to fit preserves the version font size and dot diameter
- **AND** without an update only the version and full type appear

#### Scenario: Narrow window

- **WHEN** the viewport is 320 CSS pixels wide and an update is available
- **THEN** the version, installation type and update link are hidden
