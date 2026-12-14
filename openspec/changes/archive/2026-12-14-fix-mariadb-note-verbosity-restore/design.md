# Design

## Context

See [the proposal](proposal.md) for the failure. MariaDB's `/*M!100616 ... */` guard compares version numbers. A server such as 11.1.2 passes the check but lacks the variable. Databasus records 11.1.2 and 11.4 under the same 11.4 identity (`backend/internal/engines/mariadb/server_version.go:93-99`) and selects the 12.3 client for that identity (`backend/internal/engines/mariadb/version.go:32-55`). The [12.3.4 dump source](https://github.com/MariaDB/server/blob/mariadb-12.3.4/client/mysqldump.cc#L787-L885) emits both statements with the rest of the session setup and cleanup.

## Goals / Non-Goals

**Goals**

Keep the [restore contract](specs/restores/spec.md) with bounded memory even for a single very large insert. Preserve every other byte, including line endings so client errors keep their line numbers.

**Non-Goals**

No general SQL parser, server capability probe, second pass over storage or change to the shared client runner.

## Decisions

### Filter the decoded stream inside the MariaDB engine

The pipeline decrypts and decompresses the backup, calls the restore sink and checks for stream failures (`backend/internal/modules/backups/internal/pipeline/restore.go:127-186`). Decryption must reproduce the exact input to encryption, including compression framing. The [encryption contract](specs/backup-encryption/spec.md) permits the two omissions only on the decoded MariaDB restore stream. The sink passes that reader to the engine (`mariadb_engine.go:206-208` in the same directory). Wrap it in `backend/internal/engines/mariadb/restore.go:24-46` immediately before calling `mysqlfamily.Restore`. This keeps engine knowledge in its owner (`docs/architecture.md:206-216`, `backend/AGENTS.md:27,42-43`). Filtering at backup time would miss existing files. Filtering in the shared runner would also expose MySQL to this rule.

Apply the same rule to every MariaDB restore. A version check cannot distinguish the two targets above. An extra query adds a failure point and a round trip for a setting that controls only diagnostic notes. On servers that support it, the session keeps its own note verbosity. No restore retries or error suppression are needed.

### Recognize only the dump tool's session statements

Use the following two forms as fixtures.

```sql
/*M!100616 SET @OLD_NOTE_VERBOSITY=@@NOTE_VERBOSITY, NOTE_VERBOSITY=0 */;
/*M!100616 SET NOTE_VERBOSITY=@OLD_NOTE_VERBOSITY */;
```

Recognize a complete standalone guarded statement by its assignments and position. Match each end independently. Allow horizontal spacing between tokens, SQL keyword and identifier case differences, six-digit MariaDB guards and LF or CRLF. Accept only complete session setup lines before the save. Extra SQL on a setup line could open a multiline value that looks like a directive. Anchor the save to the initial dump preamble immediately after the SQL mode setup. Anchor the reset to the final session cleanup after the collation restore, followed only by the optional dump completion comment and whitespace through EOF. Handle a missing final newline. Match from the actual boundaries, even when the entire dump fits in one buffer. Never search arbitrary body lines for these patterns. Leave partial matches, extra assignments, trailing SQL and unknown formats intact. Removing lines by keyword could silently change a procedure or discard an entire extended insert.

### Bound read-ahead at both ends

Use a synchronous reader with a small fixed prefix for the preamble and a fixed rolling suffix for the footer. Reserve 16 KiB at each end of decoded SQL. This leaves room for the tool's metadata. Keep the window size local to the reader and derive boundary fixtures from it. Include the header directive's line ending and the footer's preceding collation line in the respective bounds. Cap total read-ahead at 64 KiB, including up to 32 KiB of working space beyond the two windows. Count skipped statement bytes separately. Release the prefix once classified or at the cap. Forward the body in chunks as soon as it falls outside the suffix. Inspect the suffix only on clean EOF. Process bytes returned alongside an error and propagate non-EOF errors without treating them as successful completion. A line scanner would cap legitimate inserts or allocate in proportion to their size.

This preserves backpressure and avoids a temporary file or a separate producer goroutine (`docs/architecture.md:313-315`). Keep the caller's context and process lifecycle (`backend/AGENTS.md:95-98`), including the existing `--binary-mode` and `--local-infile=0` protections (`backend/internal/engines/mysqlfamily/restore.go:25-49`). Using `--force` could report success after losing data.

## Risks / Trade-offs

- A client changes its output or the preamble exceeds the bound → pass unrecognized content through and surface any server error. Test the shipped client and a fixed sample from the earlier format so a client refresh cannot erase coverage.
- A buffer boundary splits a statement or overlaps both ends of a short dump → exercise fragmented reads, small destinations, a short dump and a multi-megabyte line. Compare all remaining bytes.
- A server emits more diagnostic notes → keep the existing failure handling and verify that an unrelated unknown variable still fails the restore.

## Migration Plan

Deploy the backend and retry the affected restore into an empty database. No stored file or schema changes. Rolling back restores the previous behavior for affected dumps.
