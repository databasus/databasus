# databasus-backup-ui Specification

## Purpose
Provides the root administrator with one place to configure Databasus backups, save the master key, import an archive with a master key entered as text and resolve protection or mail-delivery problems without navigating between workspace screens.

## Requirements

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

The section SHALL state the snapshot's contents. The master-key dialog and the settings form explain that the key must be retained along with access to at least one storage outside this server. When root admin chose a local storage by hand, a warning that it does not protect against losing this same server SHALL be visible next to it, both in the read-only settings and in the settings form. Every-storage mode shows no such warning, because the backup also reaches the other storages.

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

### Requirement: Recovery starts with an archive file and a master key entered as text

The section SHALL offer a restore action that opens a recovery dialog. The dialog SHALL offer import through a labeled file picker for an encrypted Databasus backup, which also accepts a dropped file and shows the chosen file's name and size, and a masked text field where the owner pastes or types its source master key, with a control that shows or hides it. Both inputs SHALL be required; the UI SHALL NOT ask for a key file. It SHALL explain that the owner can obtain the archive from S3, another storage, another server or this section's history, and that the target's own key does not replace the source key. Import SHALL be available without destinations or backup history on the target. History SHALL retain archive download; using an archive from that history SHALL follow the same download-then-import flow without a direct restore action.

The dialog SHALL show feedback identifying a missing archive or empty master-key field, upload and preparation progress, cancellation before apply, and actionable validation errors beside the import. A failed validation SHALL keep the current installation usable and allow the owner to correct the selected archive or entered key. Closing the dialog before apply is accepted SHALL dismiss the flow: it SHALL abort a running upload or cancel a preparing or prepared recovery on the server, and it SHALL clear the selected archive handle, entered key and root-only preparation details. If that cancellation fails, the dialog SHALL stay open and show the error. Changing session SHALL clear the same data. The selected archive and entered key SHALL NOT be placed in browser persistent storage. All controls SHALL support keyboard use and narrow layouts.

#### Scenario: Owner imports an independently downloaded archive

- **WHEN** root admin opens the recovery dialog on an initialized target without destinations or history
- **THEN** the dialog accepts an archive file and a source master key pasted or typed as text without requesting storage configuration
- **AND** successful preparation shows the authenticated snapshot date and source version before replacement is possible

#### Scenario: The archive or text key is missing

- **WHEN** root admin selects an archive without entering a master key, or enters a key without selecting an archive
- **THEN** the dialog identifies the missing archive or empty key field and does not start the upload

#### Scenario: Preparation rejects the selected archive or entered key

- **WHEN** the server reports a wrong key, damaged archive, version mismatch or upload limit failure
- **THEN** the dialog shows a safe actionable error and permits correction without claiming that recovery succeeded
- **AND** a version mismatch identifies the required source release

#### Scenario: Owner closes the dialog during preparation

- **WHEN** root admin closes the recovery dialog while the archive is uploading, being prepared or prepared
- **THEN** the upload is aborted or the recovery is cancelled on the server and no apply request is sent
- **AND** reopening the dialog shows an empty file picker and an empty key field

### Requirement: Replacement is confirmed after preparation and reconnects to restored accounts

After successful preparation the recovery dialog SHALL replace the file and key inputs with the snapshot date and source version, explain that application replaces current accounts, settings and backup history, and ask for explicit replacement confirmation in the same dialog. While the instance requires two-factor sign-in, the dialog SHALL also offer to email a confirmation code and ask for it, and applying SHALL require both; otherwise the confirmation alone SHALL be enough and the dialog SHALL NOT ask for a password or a code. A rejected code SHALL be shown under the code field and clear when the code changes. Cancelling at this step SHALL NOT submit apply and SHALL cancel the prepared recovery. Repeated clicks or request retries SHALL continue observing the same accepted recovery rather than create another one.

Once apply is accepted, the dialog SHALL show that Databasus is restoring and may temporarily disconnect, and it SHALL NOT offer a way to close itself. It SHALL NOT report success merely because connectivity changes. When the previous session is invalidated it SHALL guide the owner to sign in using the snapshot's accounts and credentials. After sign-in it SHALL show the ordinary application without a pause notice or an activation step. Failed apply SHALL show a safe error without claiming that the imported installation is active.

#### Scenario: Owner cancels replacement

- **WHEN** root admin cancels after viewing the prepared snapshot and replacement warning
- **THEN** no apply request is sent, the prepared recovery is cancelled and the current installation remains available

#### Scenario: Restored account differs from the temporary target account

- **WHEN** import replaces a temporary target root account with the snapshot's accounts
- **THEN** the interface requires sign-in with restored credentials and does not retain the temporary account's session
- **AND** a successful sign-in opens the ordinary application, whose backups and other work already run

#### Scenario: Session changes while preparation is pending

- **WHEN** a preparation response arrives after sign-out or a switch to another account
- **THEN** it cannot expose the selected archive, entered key, snapshot details or apply controls in the new session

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

### Requirement: Missing system SMTP has a direct route to its existing section

When system SMTP is not configured, the backup section SHALL say so, explain that emails about failed and overdue backups require it, and offer an action that scrolls to and focuses the existing mail-server section in the same settings page. That section SHALL retain operator-configuration guidance and its test-mail action; this feature SHALL add no SMTP credential form. With SMTP configured but no usable root-admin address, the backup section SHALL instead direct the owner to update their profile. SMTP delivery failure SHALL remain visible without hiding the backup problem. Fixing the condition SHALL remove the corresponding notice.

#### Scenario: Owner chooses Configure SMTP

- **WHEN** root admin activates the missing-SMTP notice's action
- **THEN** the settings page scrolls to its mail-server section and keyboard focus moves to its accessible heading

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

### Requirement: Floating incidents remain truthful and usable

Failed, partially saved, overdue and stopped backup incidents SHALL show root admin an ongoing floating notice with an action to the backup section, including when email delivery succeeds. The notice SHALL not steal focus or obstruct controls and SHALL use an in-flow presentation on narrow screens. It SHALL identify the actual condition rather than repeatedly asking for initial setup. Removing the final selected storage SHALL immediately show that backups are no longer running. Re-adding a destination SHALL show resumption until a new copy succeeds; selection alone SHALL NOT claim successful protection. The detailed incident SHALL remain visible in the backup section while its floating duplicate is suppressed there. Failed status reads SHALL preserve the last known state with retry feedback rather than claim recovery.

#### Scenario: Last destination is removed

- **WHEN** root admin saves a change from one selected storage to none
- **THEN** the response and interface immediately report stopped backups even if no user database remains
- **AND** leaving the backup section shows the stopped-protection floating notice

#### Scenario: A destination is added again

- **WHEN** root admin adds a destination after stopped protection
- **THEN** the interface reports resumption until the first new successful copy, then clears the stopped incident

#### Scenario: Session changes during a status request

- **WHEN** a root-admin status read completes after signing out or switching to another account
- **THEN** it cannot display root-only notices or instance-backup details in the new session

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

### Requirement: Backup settings are read-only until root admin edits them

When the instance has or has had a destination, the section SHALL show the "Back up to every storage" toggle with an edit action above the recent backups.

- Switching the toggle on saves every-storage mode at once.
- Switching it off saves manual mode at once when root admin had chosen storages by hand. Without such storages it SHALL NOT save, because the backups would stop. It opens the settings form in manual mode instead, so root admin chooses the storages first.
- In every-storage mode the section shows no storage list, and the recent backups take the place of the settings. The status block names the destinations that need attention, and the form shows the exclusions.
- In manual mode every destination is visible under a "Storages" heading next to the recent backups.

Each storage in manual mode takes one compact line: the provider logo, the name and the workspace in parentheses, such as "Offsite S3 (workspace: Production)". A destination whose health is not healthy shows that health and its latest delivery error. The read-only view SHALL NOT show the schedule or the retention; the form shows them. When no destinations remain, the section says that there is nowhere to back up to, and the history stays visible.

The edit action opens the settings form in a dialog over the page, and the page keeps its scroll position. A click outside the dialog SHALL NOT close it, so a draft is not lost by accident. The close button, Escape and "Cancel" discard the draft. The form contains:

- the mode toggle;
- the storage or exclusion picker;
- storage creation;
- the schedule editor;
- the retention field.

The form SHALL NOT repeat explanations of shared workspace storages or of how retention deletes copies. While every-storage mode is on in the form, one line under the toggle SHALL carry the warning from the requirement "The snapshot reaches any member's storages only encrypted": storages that workspace members add later receive the backup too, and this is safe because the backup is encrypted with the master key. The "Except these storages" field right below it limits that. Manual mode has no such line. The picker has a visible label in both modes. The reminder to keep the master key and access to a storage outside this server sits at the bottom of the form, above its actions. A successful save or a cancel closes the dialog and returns the read-only view. If root admin kept editing during a save, the form stays open with that edit. A failed save keeps the form and the draft.

#### Scenario: One storage is failing

- **WHEN** the latest delivery to one of two destinations failed with an error
- **THEN** the read-only view shows the health of that storage and the sanitized error
- **AND** in manual mode the healthy storage shows only its logo, name and workspace

#### Scenario: Every-storage mode with exclusions

- **WHEN** every-storage mode is on, there are five destinations, one storage is excluded, and all destinations are healthy
- **THEN** the section shows the toggle switched on and the recent backups, with no storage list and no excluded storage

#### Scenario: Root admin leaves every-storage mode without storages chosen by hand

- **WHEN** every-storage mode is on, no storage was chosen by hand, and root admin switches the toggle off
- **THEN** nothing is saved, and the settings form opens in manual mode with the storage picker
- **AND** cancelling the form leaves every-storage mode on

#### Scenario: A local storage is selected

- **WHEN** in manual mode the destinations include a local storage
- **THEN** the read-only view shows a warning that it does not protect against losing this server

#### Scenario: The last storage was removed

- **WHEN** root admin removed the last destination, and earlier backups exist
- **THEN** the status block shows that backups are stopped, the section says that there is nowhere to back up to, and the recent backups stay visible

#### Scenario: Root admin edits the schedule

- **WHEN** root admin presses edit, changes the schedule and saves successfully
- **THEN** the new schedule is saved, the form is closed, and the read-only view has returned

#### Scenario: Root admin edits while a save is in flight

- **WHEN** root admin saves a retention change and enters another value before the save finishes
- **THEN** the save is confirmed, and the form stays open with the new value and an active "Save" button

#### Scenario: The every-storage warning follows the mode

- **WHEN** root admin opens the form with every-storage mode on and turns the toggle off
- **THEN** the line about the storages of any member is visible while the mode is on and disappears after it is turned off

#### Scenario: Root admin cancels an edit

- **WHEN** root admin changes the mode, the selection or the exclusions and presses "Cancel"
- **THEN** the read-only view shows the saved settings, and no change is sent

### Requirement: Recent backups are compact and the full history is one action away

The section SHALL show the five newest Databasus backups, one row each. A row contains:

- the snapshot time;
- the outcome in words;
- the size, when known;
- a download action, when at least one copy can be downloaded;
- next to the outcome, one dot for each copy of this backup.

On wide screens the rows share columns, so the times, outcomes and sizes of all rows line up. Narrow screens wrap each row instead.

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

### Requirement: The backups section mentions cleanup a recovery dropped

When the latest Databasus recovery dropped pending file deletions of the lost installation, the Databasus backups section SHALL say how many it dropped and that leftover files in the storages may need manual cleanup. It SHALL show nothing about it when the latest recovery dropped none or there was no recovery. The note SHALL NOT block or delay any action.

#### Scenario: A recovery dropped pending deletions

- **WHEN** root admin opens the Databasus backups section after a recovery that dropped three pending file deletions
- **THEN** the section says that three pending deletions were dropped and that leftover files may need manual cleanup

#### Scenario: A recovery dropped nothing

- **WHEN** root admin opens the Databasus backups section after a recovery that dropped no pending deletion
- **THEN** the section shows no cleanup note

### Requirement: Recovery from setup choice

Root admin SHALL use the same recovery dialog and permissions during onboarding and in settings.

#### Scenario: Recover before exporting a key

- **WHEN** root admin opens recovery during setup
- **THEN** the dialog points to the .dbbackup in storage and links to the localized FAQ for split copies
- **AND** settings retains its guidance about Recent backups
- **AND** upload requires a file and source key, with guidance beside missing fields, including when a failed replacement clears both inputs

#### Scenario: Return to setup

- **WHEN** root admin cancels before replacement
- **THEN** the choice stays pending and reopening starts with empty inputs

### Requirement: Confirm replacement

The dialog SHALL require explicit consent and any configured second factor before replacing the installation.

#### Scenario: Review the snapshot

- **WHEN** preparation succeeds
- **THEN** show the snapshot date, source version and effects on accounts, settings, history and the current key
- **AND** warn to stop the old server and offer “Replace this installation” only after confirmation and while cancellation is idle
