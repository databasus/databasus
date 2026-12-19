# Proposal

## Why

S3 connection tests leave two files on unversioned storage. A successful read can hide missing permissions to list or delete expired backups.

## What Changes

- **BREAKING** Saved and draft S3 tests require confirmed removal of both probes or verified active Object Lock on both versions, including inherited retention. Skip deletion of each protected version.
- **BREAKING** Replace separate flat test keys with `single` and `multipart` under one fresh `connection-test-{uuid}/` prefix. Share listings. Remove the owner token and replacement checks. A same-content overwrite of an unversioned key can pass readback and be deleted.
- Share retention reads and parsing across writes, probes and cleanup. Keep each caller's protection rules.
- Return a short, safe cleanup reason in `error`. Change only the shared failure prefix in all seven translations so a failed storage test no longer implies the storage was unreachable.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` defines safe probe removal and verification.
- `storages` uses that evidence to decide whether the S3 test passes and reports generic test failures consistently across providers.

## Impact

Requires 01–03, 04-01 and 04-02 in order. Callers with write and read access alone can now see a failed test. Response fields and provider signatures stay unchanged.

Estimate 185 backend, 7 translation, 210 backend test, 5 existing test expectation and 8 guide lines. Size rationale: reuse page validation, retention parsing and existing alerts. Cover cleanup combinations once in provider tests. Shared reads need regression checks for backup publication, deletion and isolation. MinIO checks real objects.

Follow root, `backend/AGENTS.md` and `frontend/AGENTS.md`.

**Out of scope**

- Testing lock enforcement, Save API changes, extra probes, changes to backup formats, retention policy, stored deadlines or deletion rules. Independent provider checks belong to 06.
- Frontend logic, layout, Backup lock guidance and new frontend tests.
