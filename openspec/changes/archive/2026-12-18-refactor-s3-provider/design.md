# Design

## Context

Paths below are relative to `backend/internal/modules/storages/internal/providers/s3/`. Both preflight and deletion construct a mutable `fileDeletion` (file_deletion.go:47–97). The upload loop manages both file layout and a single object's lifetime (bucket.go:244–378).

## Goals / Non-Goals

Keep one provider package, its existing dependencies and the file store boundary under `backend/AGENTS.md` and docs/architecture.md:223–235,312–345. No public interfaces or new service layer.

## Decisions

```text
SaveFile      --> file layout --> multipartUpload (one object)
OpenFile      --> object spans --> reassemblingReader
CheckDeletion -------------------> inventoryScan
DeleteFile    --> fileDeletion --> inventoryScan
```

**Transfers.** Keep client setup on the per-call bucket for 03 (bucket.go:444–525). Separate upload, download and retry files. Build one reader from either manifest spans or the single object's size (bucket.go:187–219). Let the existing multipart upload own start through completion or abort. Reuse one buffer across objects. Keep rollover, prepared length and final manifest at file level. A common upload loop for probes and backups would risk replaying probes.

**Retries.** Choose the retry predicate at the operation using `iox.RequestRetrySpec`. Currently a log label controls replay safety (object_lock.go:101–109, bucket.go:407–421). Keep protected PUTs limited to conclusive temporary refusals, reject lock failures and keep completion outside application retries. Isolate safe probe diagnostics (connection_probe.go:216–280) from ownership and removal decisions.

**Cleanup.** Move the existing scan fields to a private `inventoryScan`. Preflight uses it directly. Embed it in `fileDeletion` for removal and abort. A mode flag would leave destructive calls available during preflight. Keep one copy of the progress state. Group persistence and resume in `deletion_checkpoint.go`. Use one page error rule for discovery and both rechecks (file_deletion.go:391–400, inventory_verification.go:47–56,125–134). Return cancellation first, retain progress on unavailable inspection and otherwise join the failure with reset errors.

**Tests.** Replace duplicate MinIO setups (provider_test.go:1412–1428,1808–1822) with one isolated fixture per test and explicit layout. Mirror operations in tests. Reuse `providertest.S3Bucket` where it models the protocol. Isolate concurrent replacements in a local probe handler (provider_test.go:1225–1364). A universal simulator would duplicate real service coverage.

## Risks / Trade-offs

- A late error could abort a completed upload. End abort responsibility at successful completion, before retention verification. Keep guarded file cleanup on failure.
- Keep checkpoint JSON field order, page digests, destination hash, mandatory version scans and save points intact across restarts.

## Migration Plan

No migration. Existing archives and pending deletions must work in either revision.
