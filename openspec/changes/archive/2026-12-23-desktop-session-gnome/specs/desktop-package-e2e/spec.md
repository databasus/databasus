# Spec Delta

## ADDED Requirements

### Requirement: Verify Linux GNOME session autostart and tray lifecycle

An opt-in Linux amd64 check MUST install the packaged Debian archive in a clean Ubuntu 24.04 GNOME virtual machine, launch Databasus as an ordinary desktop user from its installed menu entry, restart the graphical login session to verify hidden autostart and a live GNOME tray indicator, reopen the window via `Open Databasus`, hide it on close, and stop all application processes via `Quit`.

#### Scenario: First menu launch registers user autostart

- **WHEN** the ordinary user launches the installed application from its system menu entry without test autostart suppression
- **THEN** the application window opens visibly
- **AND** the user session's autostart registration is created for future logins

#### Scenario: Fresh graphical login starts hidden with a live GNOME tray item

- **WHEN** the ordinary user signs out and signs back in to a fresh Ubuntu GNOME graphical session
- **THEN** the operating system starts Databasus in the background without displaying its window
- **AND** the live GNOME tray registers the Databasus indicator with menu items `Open Databasus` and `Quit`

#### Scenario: Tray menu reopens, hides and cleanly stops Databasus

- **WHEN** `Open Databasus` is activated from the live GNOME tray menu
- **THEN** the existing window becomes visible without starting a second backend process
- **AND** closing the window hides it while keeping the backend and tray indicator active
- **AND** activating `Quit` from the live tray menu cleanly exits the window, backend and internal database processes and removes the tray indicator

#### Scenario: Missing tray item or incomplete session step fails the check

- **WHEN** autostart fails to start Databasus, the GNOME tray indicator is missing or a tray action does not produce the expected window or process state
- **THEN** the check fails instead of reporting a pass

### Requirement: Enforce host AppArmor and Chromium sandbox in the GNOME session

The Ubuntu 24.04 GNOME virtual machine MUST keep Ubuntu's kernel restriction on unprivileged user namespaces enabled, load the packaged AppArmor policy during package installation and run the Desktop renderer as an ordinary user inside an active Chromium sandbox without weakening guest kernel protections.

#### Scenario: Packaged AppArmor policy allows sandboxed rendering under restricted user namespaces

- **WHEN** the Debian package is installed in the Ubuntu 24.04 virtual machine with unprivileged user namespace restriction active
- **THEN** the packaged AppArmor policy is loaded for the installed executable while the kernel restriction remains enabled
- **AND** the Desktop renderer runs as an ordinary user with seccomp isolation and a nested PID namespace

#### Scenario: Unsandboxed renderer or missing AppArmor policy fails the check

- **WHEN** the user-namespace restriction is disabled, the packaged AppArmor policy is not loaded or the renderer runs without sandbox isolation
- **THEN** the session check fails
