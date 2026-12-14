# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Pinned MariaDB 11.1.2 image and the two server matrices | `TestGetReference`, `TestSource`, `TestBackupAndRestoreMariadb` | Invalid image metadata can break registry loading. Both matrices must resolve and start 11.1.2 with the correct privileges and reuse the existing 11.4 fixture. |
| MariaDB input filter and client invocation | `TestNoteVerbosityFilter`, `TestNoteVerbosityBoundaries`, `TestRestoreNoteStatements`, `TestRestore`, `TestSource` | Verify that ordinary SQL and multiline values opened on a session setup line survive unchanged. Check mixed-case keywords and identifiers at both ends, distinguish a complete directive from a truncated one at either end and compare client input byte for byte. Count read-ahead throughout 1 MiB and 8 MiB inserts against the same 64 KiB bound. Real clients verify the marker row contains 42, earlier dumps restore, unsupported SQL still fails and SQL-only safeguards hold. |
| Decoded input to the MariaDB restore sink | `TestRestoreFromStorage/MariaDB` | Buffering can change cancellation, stream error precedence and client failure reporting. |
| Logical restores through the backups module | `TestBackupAndRestoreMariadb`, TLS and SSH round trips, `TestMariadbVersionChange` | Exercise the shared restore helper with successful and failed MariaDB restores. The 11.1.2 encrypted restore case compares downloads of identical SQL, checks the local ciphertext and captures client input after filtering. Compare the original and restored `BLOB` byte for byte on 11.1.2 and 11.4 with and without encryption. All byte values and both literal directives expose encoding changes and accidental filtering. Check original downloads, stored routines, failed restores and backups created before a version change. |
| Restore requirements and planning documents | OpenSpec validation and test plan parsing | The restore and encryption deltas must agree on when the two statements can be omitted. |

## Not selected

- Both matrices include 5.5 for the legacy client, 11.1.2 for the failing server, 11.4 for a supporting server with the same recorded identity and 13.0 for the newest client. Version 10.1 repeats the 5.5 client format. Versions 10.6, 10.11, 11.8 and 12.0 use the same dump format as 11.1.2 and 11.4. The filter has no version branch. The version-change and transport tests still cover 10.11, 11.4 and 11.8 separately.
- Target validation, downgrade refusal, failing backup storage and connection rejection stop before reading restore SQL. Dump-only tests and client bundle checks see no change to the binaries, arguments or backup path.
- MySQL and other engines bypass the MariaDB reader. Their tests still call the same success-only wrapper, covered by the MariaDB round trips. Shared process, storage and decoding code stay unchanged. There are no API, frontend, browser, migration or verification agent changes.

## Selection

```tests
backend ./internal/lib/testimages
backend ./internal/engines/mariadb -run '^(TestRestore|TestRestoreNoteStatements|TestNoteVerbosityBoundaries|TestNoteVerbosityFilter)$'
backend ./internal/engines/mariadb -run '^TestSource$/^MariaDB_(5[.]5|11[.]1[.]2|11[.]4|13[.]0)$'
backend ./internal/modules/backups/internal/pipeline -run '^TestRestoreFromStorage$/^MariaDB$'
backend ./internal/modules/backups/e2e/mariadb -run '^TestBackupAndRestoreMariadb$/^MariaDB_(5[.]5|11[.]1[.]2|11[.]4|13[.]0)$'
backend ./internal/modules/backups/e2e/mariadb -run '^(TestBackupAndRestoreMariadbOverTls|TestBackupAndRestoreMariadbOverSshTunnel|TestMariadbVersionChange)$'
```
