# Spec Delta

## ADDED Requirements

### Requirement: Download the latest Desktop installer in the background

Installed Desktop SHALL check for the latest stable release at startup and hourly, even before sign-in or in the tray. It SHALL skip checks while downloading or opening an installer. It SHALL automatically download a newer installer for the installed package format and architecture without showing the window, opening a browser or asking permission. Development and unpacked builds MUST NOT download installers.

#### Scenario: Start hidden

- **WHEN** an installed release starts hidden and finds a newer release
- **THEN** it starts one matching download without requiring interaction, sign-in or a setting
- **AND** opening or hiding the window or popover and changing accounts do not restart the transfer

#### Scenario: Reuse the downloaded package

- **WHEN** Desktop restarts with a cached installer and checks the latest release
- **THEN** if the latest release is newer and the completed file matches its package name and size, offer it without downloading again
- **AND** if the installed version has caught up, remove the consumed installer and offer no update

#### Scenario: A download or open request spans an hourly check

- **WHEN** an hourly check falls during a download or while the OS is handling the request to open the installer
- **THEN** skip that check and leave the current file alone
- **AND** if Desktop remains open, resume at the next scheduled interval after the operation finishes
- **AND** if that check finds a newer package, remove the old installer and download the newer one

#### Scenario: The network or disk fails

- **WHEN** a lookup or download fails
- **THEN** keep the workspace usable, discard incomplete transfers and try again at the next scheduled check or startup
- **AND** never install a partial file or mistake a failed lookup for a newer release

### Requirement: Restrict installer access

Desktop MUST open only a completed package of the expected name and size for a newer official Databasus release downloaded over HTTPS. The workspace MUST NOT choose an executable, address, path or arguments. Only a deliberate user activation in the current local workspace can request opening the file. Cache writes and cleanup MUST stay within the updater's private files.

#### Scenario: Reject an unsafe package

- **WHEN** the asset is missing or ambiguous, has the wrong format, architecture or size, or redirects outside the official delivery service
- **THEN** do not launch it or substitute another platform's file

#### Scenario: Protect neighboring files

- **WHEN** a download or cleanup encounters a link to another location or an unrelated file
- **THEN** never follow it for writing, execution or deletion and leave unrelated files intact

#### Scenario: Reject untrusted requests

- **WHEN** a script, another frame, a stale window or a browser requests installation, or the ready file is missing, linked or truncated
- **THEN** no installer starts and the application remains open

### Requirement: Open the installer and exit immediately

On “Update now”, Desktop SHALL ask the OS to open the downloaded package once per pending request. As soon as the OS accepts the request, Desktop SHALL exit immediately, including the tray process, without waiting for running jobs or installation to finish. The OS handles permissions. Desktop SHALL NOT monitor installation, block subsequent launches or restart itself.

#### Scenario: Install during a backup or restore

- **WHEN** the user activates the update during a backup or restore and the OS opens the file
- **THEN** the window and tray exit immediately even if the installer is still open
- **AND** the user can launch Desktop normally after installation

#### Scenario: The OS cannot open the package

- **WHEN** the OS reports an error opening the file
- **THEN** keep Desktop running and offer “Show in folder” for that package
