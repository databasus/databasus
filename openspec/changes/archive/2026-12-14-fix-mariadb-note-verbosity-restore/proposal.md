# Proposal

## Why

A logical backup of MariaDB 11.1.2 can fail to restore even on the same server. The dump tries to silence diagnostic notes before loading any rows, but that server rejects `NOTE_VERBOSITY` with error 1193.

## What Changes

- During a MariaDB restore, skip the dump tool's recognized note verbosity statements in the header and footer of decoded SQL. Existing backups need no rewrite. Pass unfamiliar or out-of-range statements through unchanged.
- Stream all other SQL unchanged, including any use of the same name in data or stored programs. Keep reporting SQL and stream failures.
- Cover the failure on 11.1.2 and reuse the existing 11.4 server to verify restores when the variable is available.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `restores` — restore a MariaDB dump with the supported header and footer even when the target lacks the diagnostic setting used by the dump tool.
- `backup-encryption` — preserve every byte through decryption and allow only the MariaDB restore exception after decompression.

## Impact

The change touches the backend MariaDB restore engine, its tests, the logical backup and restore tests and one new test image for MariaDB 11.1.2. It follows `AGENTS.md` and `backend/AGENTS.md`. It needs no new runtime dependency, migration, configuration or API change.

## Out of scope

- Changing backup creation, stored files, downloads or manual imports. An affected server may still reject an unedited download outside Databasus.
- Changing client bundles, version detection, the displayed version or downgrade checks.
- Rewriting other SQL, changing MySQL restores or ignoring server errors.
