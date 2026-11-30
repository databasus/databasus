# Spec Delta

## MODIFIED Requirements

### Requirement: Live file cleanup appears only beside Storage

Logical and physical backup settings SHALL show in the Storage section each storage of the current list with its name and provider icon. For logical, they SHALL also mark the primary storage and show the sync summary under the rules of `backup-copies`, only for a storage that lacks some completed backups. A compact contextual cleanup notice SHALL appear directly in that section and only while the visible pending count is nonzero. The notice SHALL state that old files are being deleted, show how many remain, and identify files awaiting retry without claiming that old backups are being copied. It SHALL use a progress activity indicator without inventing a percentage or fixed total.

The Storage section and its active cleanup SHALL remain available with scheduled backups disabled or an empty storage list. Empty or completed history SHALL occupy no space. The workspace database list, backup editor and transfer dialog SHALL contain no storage-switch history. A committed transfer SHALL close its dialog and update the source list in place; opening the transferred database in its target workspace SHALL read its current cleanup normally.

The notice and the sync summary SHALL fit the existing page scroll region in light and dark themes, support keyboard access to the retry action and wrap at narrow widths and enlarged text. Their status SHALL remain understandable without color alone.

#### Scenario: No cleanup is pending

- **WHEN** a database's current pending count is zero
- **THEN** the settings show ordinary Storage information without a history heading, empty disclosure or cleanup notice

#### Scenario: Cleanup is active

- **WHEN** a selected logical or physical database has visible pending file deletions
- **THEN** a single notice appears directly beside Storage and no banner appears above the database list

#### Scenario: Several storages are listed

- **WHEN** the storage list of a logical config is A, B and C
- **THEN** the Storage section shows A, B and C in that order, A is marked as primary, and the sync summary is visible only beside the storages that lack some completed backups

#### Scenario: Scheduled backups are disabled

- **WHEN** a database has pending cleanup and scheduled backups are disabled
- **THEN** Storage and the cleanup notice remain visible without enabling backups

#### Scenario: The configured storage is cleared

- **WHEN** the storage list is empty but earlier visible obligations remain
- **THEN** the Storage section still shows their cleanup notice

#### Scenario: A storage-changing transfer succeeds

- **WHEN** a transfer commits and returns its ordinary acknowledgement
- **THEN** the dialog closes and the database leaves the source list without a history screen or application reload

#### Scenario: The screen is narrow or uses a dark theme

- **WHEN** the active notice and the sync summary are viewed at 320 CSS pixels, enlarged text or in either supported theme
- **THEN** their text and actions remain readable inside the settings region without a new page-wide overflow or scroll owner

### Requirement: Logical configuration save follows the acknowledged values

The settings section of a logical backup configuration SHALL enable Save only while the values the form shows differ from the acknowledged configuration. A different set of storages and a different order of the storage list SHALL both count as a difference. Reverting an edit SHALL disable Save again. Default values the form filled in for a retention policy that is no longer chosen SHALL not count as a difference.

#### Scenario: A user reverts an edit

- **WHEN** the user changes the retention period and changes it back
- **THEN** Save is disabled

#### Scenario: A user tries a policy and returns

- **WHEN** a saved configuration uses the time period policy and holds no GFS period, and the user switches to GFS and back to the time period
- **THEN** Save is disabled

#### Scenario: A user reorders storages

- **WHEN** the user swaps storages A and B in the list
- **THEN** Save is enabled, and after the previous order is restored it is disabled again
