## MODIFIED Requirements

### Requirement: Live file cleanup appears only beside Storage

Logical and physical backup settings SHALL show in the Storage section each storage of the current list with its name and provider icon. They SHALL also mark the primary storage and show the sync summary only for a storage that lacks some completed backups: for logical under the rules of `backup-copies`, for physical under the rules of `physical-backup-copies`, where the summary counts full and incremental backups. A compact contextual cleanup notice SHALL appear directly in that section and only while the visible pending count is nonzero. The notice SHALL state that old files are being deleted, show how many remain, and identify files awaiting retry without claiming that old backups are being copied. It SHALL use a progress activity indicator without inventing a percentage or fixed total.

The Storage section and its active cleanup SHALL remain available with scheduled backups disabled or an empty storage list. Empty or completed history SHALL occupy no space. The workspace database list, backup editor and transfer dialog SHALL contain no storage-switch history. A committed transfer SHALL close its dialog and update the source list in place; opening the transferred database in its target workspace SHALL read its current cleanup normally.

The notice and the sync summary SHALL fit the existing page scroll region in light and dark themes, support keyboard access to the retry action and wrap at narrow widths and enlarged text. Their status SHALL remain understandable without color alone. The sync summary SHALL name the number of failing copies in text when it is nonzero.

#### Scenario: No cleanup is pending

- **WHEN** a database's current pending count is zero
- **THEN** the settings show ordinary Storage information without a history heading, empty disclosure or cleanup notice

#### Scenario: Cleanup is active

- **WHEN** a selected logical or physical database has visible pending file deletions
- **THEN** a single notice appears directly beside Storage and no banner appears above the database list

#### Scenario: Several storages are listed

- **WHEN** the storage list of a logical config is A, B and C
- **THEN** the Storage section shows A, B and C in that order, A is marked as primary, and the sync summary is visible only beside the storages that lack some completed backups

#### Scenario: Several storages in the list of a physical config

- **WHEN** the storage list of a physical config is A and B, and B lacks 3 of 10 completed full and incremental backups
- **THEN** the Storage section shows A and B in that order, and A shows its name, provider icon and primary mark and shows no sync summary
- **AND** B shows "Copied 7 of 10"

#### Scenario: Some physical backup copies are failing

- **WHEN** the storage list of a physical config is A and B, B stores 4 of 10 completed full and incremental backups, and one copy in B is `FAILING`
- **THEN** B shows "Copied 4 of 10" and names the one failing copy in text, while A shows no sync summary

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
