## MODIFIED Requirements

### Requirement: Permission drift cannot publish an incomplete logical backup

If RLS becomes effective for saved logical backup credentials after an earlier successful validation and backup, the next backup that attempts to read restricted data SHALL fail through the database dump operation. Databasus SHALL record the backup as FAILED with the dump operation's RLS diagnostic, SHALL NOT publish it as completed, and SHALL remove files written by the failed attempt through storage cleanup. Previously completed backups SHALL remain available. Connection validation SHALL NOT weaken the runtime protection against exporting only visible rows.

#### Scenario: RLS enabled after a successful backup

- **WHEN** a role successfully validates and backs up a table, RLS is then enabled so the same role can see only some of its rows, and another backup is started without changing the saved connection
- **THEN** the new backup is FAILED with a diagnostic identifying RLS and the affected table
- **AND** after storage cleanup its partial backup file does not remain, while the earlier completed backup and its file remain available
