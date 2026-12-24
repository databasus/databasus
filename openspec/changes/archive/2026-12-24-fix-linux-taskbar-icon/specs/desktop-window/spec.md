# Spec Delta

## ADDED Requirements

### Requirement: Stable Linux taskbar icon

On GNOME with native Wayland, X11 or XWayland, the installed Desktop workspace MUST appear under its existing Databasus launcher with the same application name and icon as in the application grid. Ordinary background activity MUST keep that association stable and MUST NOT request taskbar attention.

#### Scenario: Launch from a pinned icon

- **WHEN** the user pins Databasus from the application grid and opens it
- **THEN** the pinned Databasus icon identifies the running window
- **AND** no separate generic application appears for that window

#### Scenario: Reopen a hidden workspace

- **WHEN** the user opens a hidden workspace from the application grid or tray after login startup or closing the window
- **THEN** the taskbar shows one running Databasus entry with the launcher icon and name

#### Scenario: Leave the workspace open in the background

- **WHEN** the user switches to another application while the workspace stays open and no action requires attention
- **THEN** Desktop keeps the same taskbar entry without causing it to flash, disappear or switch to a generic icon
