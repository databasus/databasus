# Spec Delta

## ADDED Requirements

### Requirement: The settings screen offers the slot WAL limit dialog for a missing limit

When the settings test of a saved physical database reports `NO_SLOT_WAL_LIMIT`, or a name or notifiers save is refused with `slot_wal_limit_missing`, the screen SHALL show a translated notice where that action reports its failure, keeping the refused section open. The notice says backups keep running but the server must limit the changes it keeps for Databasus. Its action "How to set the limit" SHALL open the slot WAL limit dialog; a viewer gets a calm hint without it.

#### Scenario: Testing a saved database without a limit

- **WHEN** an editor tests the connection of a saved physical database from its settings screen and the test reports `NO_SLOT_WAL_LIMIT`
- **THEN** the screen shows the translated notice where the test reports its failure, with the action "How to set the limit"
- **AND** it shows neither the server's English text nor a message that the database could not be reached

#### Scenario: A rename is refused

- **WHEN** an editor renames a saved physical database whose source has no slot WAL limit and the save is refused with `code` `slot_wal_limit_missing`
- **THEN** the name section stays open with the entered name, and the notice appears under it instead of a connection failure

#### Scenario: A notifiers save is refused

- **WHEN** an editor changes the notifiers of a saved physical database whose source has no slot WAL limit and the save is refused with `code` `slot_wal_limit_missing`
- **THEN** the notifiers section stays open with the chosen notifiers, and the notice appears inside it in place of its save failure

#### Scenario: A connection section save is refused

- **WHEN** an editor saves the connection section of such a database and the save is refused with `code` `slot_wal_limit_missing`
- **THEN** the connection section stays open with the entered values and opens the slot WAL limit dialog, and the screen shows no separate notice

#### Scenario: Opening the dialog from the notice

- **WHEN** the editor uses the action "How to set the limit"
- **THEN** the slot WAL limit dialog opens over the settings screen, and its check and its button use the saved database's stored secrets at its saved address
- **AND** the open section stays open with its values

#### Scenario: Checking again from the settings screen

- **WHEN** the dialog was opened from the notice, the limit is set, and the editor uses "Check again" or the set button
- **THEN** the settings screen's connection test runs and passes, the dialog and the notice close, and the editor can repeat the refused save

#### Scenario: Checking again fails for another reason

- **WHEN** the dialog was opened from the notice and the editor uses "Check again", and the screen's connection test fails because the stored password is wrong
- **THEN** the dialog closes, and the screen's translated connection failure replaces the notice in its action failure place

#### Scenario: Closing the dialog

- **WHEN** the editor closes the dialog opened from the notice
- **THEN** the notice and its action "How to set the limit" stay on the screen

#### Scenario: A viewer tests the database

- **WHEN** a viewer tests the connection of a saved physical database whose source has no slot WAL limit
- **THEN** the screen shows, where the test reports its failure, a calm hint that backups keep running and that an editor must limit the changes the server keeps for Databasus, without the action
- **AND** it shows neither the server's English text nor a message that the database could not be reached
