# Proposal

## Why

S3 connection tests leave two files on unversioned storage. A successful read can hide missing permissions to list or delete expired backups.

## What Changes

- **BREAKING** Remove best-effort cleanup from successful saved and draft S3 tests. Require confirmed removal or verified Object Lock protection of both versions, including retention inherited from the bucket.
- Show the irreversible lock warning beside Backup lock. Use a neutral S3 failure message with a safe diagnostic. Keep the draft for retesting and withhold Save.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` defines safe probe removal and verification.
- `storages` uses that evidence to decide whether the test passes.

## Impact

Requires 01–03, 04-01 and 04-02 in order. Callers with write and read access alone can now see a failed test. Response fields and provider signatures stay unchanged.

Estimate 160 backend, 30 UI, 14 translation, 260 test and 8 guide lines. Size rationale: reuse inventory, retention inspection and draft approval. Successful fixtures need complete listings. Tests must distinguish protected versions from permission failures and unrelated uploads.

Follow root, `backend/AGENTS.md` and `frontend/AGENTS.md`.

**Out of scope**

- Save API changes, extra probes, backup uploads, stored deadlines, deletion policy and new UI states. Independent provider checks belong to 06.
