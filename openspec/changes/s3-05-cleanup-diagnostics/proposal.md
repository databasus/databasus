# Proposal

## Why

S3 connection tests leave two files on unversioned storage. A successful read can hide missing permissions to list or delete expired backups.

## What Changes

- **BREAKING** Remove best-effort cleanup from successful saved and draft S3 tests. Require confirmed removal unless explicitly requested Object Lock protects both probes.
- Return cleanup failures through the existing connection error. Keep the draft available for another test and withhold Save.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` defines safe probe removal and verification.
- `storages` uses that evidence to decide whether the test passes.

## Impact

Requires 01–03, 04-01 and 04-02 in order. Callers with write and read access alone can now see a failed test. Response fields and provider signatures stay unchanged.

Estimate 145 backend, 30 UI, 28 translation, 265 test and 8 guide lines. Size rationale: reuse inventory, provider errors and form approval. The provider cycle checks for leftovers before teardown. Successful S3 fixtures need realistic listings. Tests must distinguish retained versions, failed cleanup and unrelated uploads.

Follow root, `backend/AGENTS.md` and `frontend/AGENTS.md`.

**Out of scope**

- Save API changes, extra probes, backup deletion policy and new UI states.
