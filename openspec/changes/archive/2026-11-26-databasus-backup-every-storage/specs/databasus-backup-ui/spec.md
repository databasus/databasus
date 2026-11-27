## MODIFIED Requirements

### Requirement: Global settings contain a root-only Databasus backups section

The section SHALL show, in this order:

1. a short statement of what the Databasus backup saves and that it lets Databasus be recovered on another server if this server breaks;
2. the Databasus backup health, unless it is healthy;
3. the backup settings;
4. the recent backups with a manual backup action;
5. actions that open the master-key dialog and the recovery dialog.

On a wide screen the read-only storages and the recent backups sit side by side, storages first. On a narrow screen they stack in the same order. The following SHALL remain available from the section, either directly or through its dialogs and disclosures:

- master-key acknowledgment;
- every-storage mode, manual selection and exclusions;
- the editable shared schedule and retention;
- manual backup;
- encrypted archive download;
- file-based recovery;
- paged history with each backup's outcome and the storages whose copy failed.

Only root admin sees and operates the section. Ordinary workspace storage forms SHALL NOT have a Databasus backup selection checkbox.

The section SHALL state the snapshot's contents. The master-key dialog and the settings form explain that the key must be retained along with access to at least one storage outside this server. When the destinations include a local storage, a warning that it does not protect against losing this same server SHALL be visible. The warning appears both in the read-only settings and in the settings form.

While the instance has never had a destination, the section SHALL show only:

- the statement;
- the "no backup" health with the mail notices that apply;
- three actions: setting up backups, restoring from a backup and downloading the master key.

A storage that becomes a destination takes the section out of the empty state at once, even before the first copy. The "Set up backups" action opens the settings dialog. If root admin did not create a storage in the dialog, cancelling the form returns to the same empty state and sends no change.

#### Scenario: Another instance administrator opens global settings

- **WHEN** an administrator other than root admin opens global settings
- **THEN** the other settings remain available, but the Databasus backup section and the master-key actions do not appear

#### Scenario: Root admin opens the section on a new installation

- **WHEN** root admin opens the section on an instance that has never had a destination
- **THEN** the section shows that Databasus is not backed up and offers to set up backups, restore from a backup and download the master key
- **AND** it shows no settings summary, no history and no recovery fields

#### Scenario: Root admin cancels the first setup

- **WHEN** root admin, on an instance without a single destination, presses "Set up backups", changes the mode or the exclusions and presses "Cancel"
- **THEN** the section returns to the "no backup" empty state
- **AND** no settings change is sent

#### Scenario: Root admin creates a storage and cancels the first setup

- **WHEN** every-storage mode is on, root admin presses "Set up backups", creates a storage in the dialog and presses "Cancel"
- **THEN** no settings change is sent, but the storage remains and is a destination
- **AND** the section at once shows that backups wait for the first copy instead of the empty state, and the first backup is requested within one minute

#### Scenario: Root admin opens the section on a protected installation

- **WHEN** root admin opens the section while backups are healthy
- **THEN** the read-only storages and the recent backups are visible, with no status block, schedule or retention
- **AND** no storage picker, recovery file input, master-key text or container copy command is visible until root admin asks for it

### Requirement: Selection and creation stay in one configuration flow

The settings form SHALL start with a "Back up to every storage" toggle.

- When the toggle is on, the storage picker below it is labeled "Except these storages" and sets the exclusions.
- When the toggle is off, the picker sets the manual list of destinations.

In both modes the picker SHALL:

- search existing storages across all workspaces;
- distinguish their workspace and provider;
- allow selecting several storages;
- offer storage creation even when choices exist.

Creating a storage allows choosing an existing workspace or creating a new one, and then entering the storage settings. Creation uses the ordinary creation and connection checks. In manual mode a successfully created storage is selected in the draft automatically. In every-storage mode it becomes a destination like any existing storage. If a later step of storage creation fails, the flow SHALL preserve:

- the current page;
- the selected workspace;
- the unfinished settings draft;
- the workspace, if it was already created successfully.

Closing the flow SHALL return focus and SHALL NOT apply an unsubmitted settings draft.

#### Scenario: Owner has no workspace

- **WHEN** root admin creates a storage from global settings on an instance without workspaces
- **THEN** the same flow creates a workspace, then the storage, and returns to the backup section
- **AND** in every-storage mode the storage becomes a destination at once, waiting for the first copy
- **AND** saving the settings requests the first backup in the same request, without a visit to a workspace page

#### Scenario: Storage creation fails after workspace creation

- **WHEN** the workspace creation step succeeds and the storage creation step fails
- **THEN** the storage draft remains, and a retry uses the created workspace without creating another one

#### Scenario: Owner cancels a newly selected destination

- **WHEN** in manual mode root admin has created a new storage and cancelled the unsaved Databasus backup settings
- **THEN** the ordinary workspace storage remains but does not become a Databasus backup destination

#### Scenario: Owner excludes storages

- **WHEN** every-storage mode is on, root admin selects two storages in the "Except these storages" field and saves
- **THEN** these two storages stop being destinations, and all the others remain destinations

### Requirement: Initial backup reminders wait until the instance is in use

The initial floating setup reminder SHALL appear only to root admin, only while the instance has never had a destination, and only when at least one user database or storage exists somewhere in the instance. An empty workspace alone SHALL NOT trigger the reminder. The reminder leads to the backup section and offers no way to defer or dismiss it: it stays until a destination appears. It is hidden while the section itself is open, and it does not appear during master-key onboarding. The display condition survives a page reload.

#### Scenario: Instance has only an empty workspace

- **WHEN** root admin has created a workspace, but no user database or storage exists
- **THEN** the floating setup reminder does not appear

#### Scenario: Data exists in another workspace

- **WHEN** a user database exists in a workspace other than the selected one, and there are no destinations
- **THEN** root admin receives the reminder regardless of the selected workspace

#### Scenario: Every storage is excluded

- **WHEN** after an upgrade the instance is in manual mode with an empty selection, it has never had a destination, and root admin turns on every-storage mode with every storage excluded
- **THEN** root admin receives the setup reminder, because no destination has appeared
- **AND** if destinations existed before and root admin excluded the last one, a floating notice of stopped protection appears instead of the reminder, per the requirement "Floating incidents remain truthful and usable"

#### Scenario: The reminder cannot be put off

- **WHEN** root admin sees the setup reminder
- **THEN** it offers only the way to the backup section, with no "remind me later" action and no close button, and it appears on later visits until a destination appears

### Requirement: Backup settings are read-only until root admin edits them

When the instance has or has had a destination, the section SHALL show the settings read-only under a "Storages" heading with an edit action.

- In every-storage mode, a "Backing up to every storage" line with the number of current destinations is visible, then the exclusions, then the destinations whose own health is not healthy.
- In manual mode, every destination is visible.

Each storage takes one compact line: the provider logo, the name and the workspace in parentheses, such as "Offsite S3 (workspace: Production)". A destination whose health is not healthy shows that health and its latest delivery error. The read-only view SHALL NOT show the schedule or the retention; the form shows them. When no destinations remain, the storages line says that there is nowhere to back up to, and the history stays visible.

The edit action opens the settings form in a dialog over the page, and the page keeps its scroll position. A click outside the dialog SHALL NOT close it, so a draft is not lost by accident. The close button, Escape and "Cancel" discard the draft. The form contains:

- the mode toggle;
- the storage or exclusion picker;
- storage creation;
- the schedule editor;
- the retention field.

The form SHALL NOT repeat explanations of shared workspace storages or of how retention deletes copies. While every-storage mode is on in the form, it SHALL show the warning from the requirement "The snapshot reaches any member's storages only encrypted": a copy reaches the storage of any member, and exclusions or manual mode can limit that. Manual mode has no such warning. A successful save or a cancel closes the dialog and returns the read-only view. If root admin kept editing during a save, the form stays open with that edit. A failed save keeps the form and the draft.

#### Scenario: One storage is failing

- **WHEN** the latest delivery to one of two destinations failed with an error
- **THEN** the read-only view shows the health of that storage and the sanitized error
- **AND** in manual mode the healthy storage shows only its logo, name and workspace

#### Scenario: Every-storage mode with exclusions

- **WHEN** every-storage mode is on, there are five destinations, one storage is excluded, and all destinations are healthy
- **THEN** the read-only view shows the "Backing up to every storage" line with the number 5 and the excluded storage, with no separate lines for healthy destinations

#### Scenario: A local storage is selected

- **WHEN** the destinations include a local storage
- **THEN** the read-only view shows a warning that it does not protect against losing this server

#### Scenario: The last storage was removed

- **WHEN** root admin removed the last destination, and earlier backups exist
- **THEN** the status block shows that backups are stopped, the storages line says that there is nowhere to back up to, and the recent backups stay visible

#### Scenario: Root admin edits the schedule

- **WHEN** root admin presses edit, changes the schedule and saves successfully
- **THEN** the new schedule is saved, the form is closed, and the read-only view has returned

#### Scenario: Root admin edits while a save is in flight

- **WHEN** root admin saves a retention change and enters another value before the save finishes
- **THEN** the save is confirmed, and the form stays open with the new value and an active "Save" button

#### Scenario: The every-storage warning follows the mode

- **WHEN** root admin opens the form with every-storage mode on and turns the toggle off
- **THEN** the warning about the storages of any member is visible while the mode is on and disappears after it is turned off

#### Scenario: Root admin cancels an edit

- **WHEN** root admin changes the mode, the selection or the exclusions and presses "Cancel"
- **THEN** the read-only view shows the saved settings, and no change is sent

### Requirement: Recent backups are compact and the full history is one action away

The section SHALL show the five newest Databasus backups, one row each. A row contains:

- the snapshot time;
- the outcome in words;
- the size, when known;
- a download action, when at least one copy can be downloaded;
- below the outcome, one dot for each copy of this backup.

The dot's color depends on the copy's state:

- blue: the copy is waiting in the queue, uploading or retrying;
- green: the copy is stored;
- red: the copy failed or was interrupted;
- hollow gray: the copy no longer exists, because retention deleted it or its storage was deleted.

A copy in an existing storage that stopped being a destination is shown by its own state and stays available for download. Each dot SHALL have an accessible name and a tooltip with the storage, the workspace and the state. For a failed copy the tooltip also includes the sanitized error.

The download SHALL NOT ask root admin to choose a storage. It tries the downloadable copies in order and downloads the first one whose storage serves the file. It reports an error only when none does. The downloaded file SHALL be named after the snapshot time in UTC, such as `databasus-backup-2026-11-18-09-53-12.dbbackup`, not after the stored file's name. A row SHALL NOT expand. When a backup failed or reached only some storages, the failure reason and each failed copy are visible below the row: storage, workspace, state and sanitized error. A row SHALL NOT show the trigger or the source version.

The manual backup action sits next to the recent backups. While there are no destinations, it SHALL be disabled with an explanation of the reason. When more backups exist, the "Show all" action reveals the older rows in place and lets root admin page through the rest. A backup in progress is marked with a spinning icon. Times in the section SHALL show the day, the short month name in the interface language, the year and the time on the browser's 12- or 24-hour clock, followed by the relative time in parentheses, such as "14 Nov 2025, 13:00 (4 days ago)". The last backup in the status block stays a relative time with the exact time available.

#### Scenario: History has more than five backups

- **WHEN** the instance has twelve Databasus backups
- **THEN** the section shows the five newest rows and a "Show all" action
- **AND** "Show all" reveals the older rows in the same list, and "Show more" loads the rest until all twelve are visible

#### Scenario: The first storage cannot serve a download

- **WHEN** a backup has copies in two storages, and the first storage refuses during the download
- **THEN** the section downloads the copy from the second storage without asking which one to use

#### Scenario: A backup reached only some storages

- **WHEN** a backup was stored in one storage and failed in another
- **THEN** the row shows the partial outcome, one green dot and one red dot
- **AND** the failed storage with its state and sanitized error is visible below the row

#### Scenario: A backup is still being delivered

- **WHEN** the dump is ready, the copy to one storage is stored, and copies to two others are still uploading
- **THEN** the row shows one green dot and two blue dots

#### Scenario: A copy's storage was deleted

- **WHEN** the storage of one of the copies was deleted
- **THEN** the dot of that copy is hollow and gray, and its accessible name and tooltip give the storage and workspace names as of the copy and say that the copy is unavailable

#### Scenario: Retention removed a copy

- **WHEN** retention deleted a copy of an old backup
- **THEN** the dot of that copy is hollow and gray

#### Scenario: A copy in an excluded storage

- **WHEN** root admin excluded a storage that holds a stored copy of a backup
- **THEN** the dot of that copy stays green, and the backup download stays available

#### Scenario: A copy waits for a retry

- **WHEN** a delivery attempt of a copy failed, and a retry is scheduled
- **THEN** the dot of that copy is blue

#### Scenario: A failed copy explains itself

- **WHEN** a copy failed with a provider error
- **THEN** the dot of that copy is red, and its accessible name and tooltip give the storage, the workspace, the state and the sanitized error

### Requirement: The section shows the Databasus backup health when it needs attention

The section SHALL open with a short introduction: what a Databasus backup saves (users, settings, database connections and the backup list), and that these backups let root admin recover Databasus on another server if this server breaks. Unless the health is healthy, a status block SHALL follow. It states the health in words, marks it with a matching icon and color, and shows when the newest successful snapshot across the current destinations was taken, as a relative time with the exact time available. When no destination holds a successful copy, the block says that no successful backup exists yet instead of a time.

While the health is not healthy, the block SHALL list each destination whose latest delivery failed, with its sanitized error, whether or not an incident is open. While a Databasus backup incident is open, the same block shows the incident, when it started, and the email delivery error if the email could not be sent. The section SHALL NOT repeat the incident in a separate notice.

The notices about a missing mail server and a missing address appear below the status block only while their condition holds. When the status cannot be refreshed, the section keeps the last known status and says that it may be out of date.

#### Scenario: Backups are healthy

- **WHEN** root admin opens the section while every destination holds a fresh copy
- **THEN** there is no status block, and the recent backups show the newest copies
- **AND** there are no incident, mail-server or address notices unless their conditions hold

#### Scenario: Backups wait for the first copy

- **WHEN** root admin has saved a destination, and no copy has been stored yet
- **THEN** the status block says that backups wait for the first copy and that no successful backup exists yet
- **AND** it shows no last backup time

#### Scenario: A storage keeps failing

- **WHEN** deliveries to the only destination keep failing, its deadline has passed, and an overdue incident is open
- **THEN** the status block shows the overdue state, when the incident started, the storage name and its sanitized error
- **AND** the section has no second notice about the same incident

#### Scenario: A partial failure below the threshold

- **WHEN** of three destinations two are healthy and one is overdue after a failed delivery, and there is no incident
- **THEN** the status block shows partial protection, the name of the overdue storage and its sanitized error

#### Scenario: A failed attempt waits for a retry

- **WHEN** the latest attempt for the only destination failed, a retry is scheduled, the deadline has not passed yet, and there is no incident
- **THEN** the status block shows the failure of that storage and its sanitized error
