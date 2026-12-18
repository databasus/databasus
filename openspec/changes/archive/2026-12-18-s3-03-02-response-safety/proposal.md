# Proposal

## Why

An S3 refusal can echo a signed URL. A misleading successful response can hide protection. Address both before enabling new endpoint paths.

## What Changes

- Keep sensitive provider text out of diagnostics and require consistent evidence before skipping protection checks.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Safe S3 failures and protection evidence.

## Impact

Change baseline: bce65eee67d51885a4aba4739d06d0405c620993

Owned paths:
- backend/internal/app/apptest/copy_failure.go
- backend/internal/app/apptest/denying_s3.go
- backend/internal/app/apptest/errors.go
- backend/internal/app/apptest/storage_namespace.go
- backend/internal/modules/backups/logical_backup_copy_test.go
- backend/internal/modules/backups/physicalapitests/catalog/backup_copy_errors_linux_test.go
- backend/internal/modules/backups/physicalapitests/walstreaming/storage_write_incident_linux_test.go
- backend/internal/modules/storages/internal/providers/providertest/s3_bucket.go
- backend/internal/modules/storages/internal/providers/s3/bucket.go
- backend/internal/modules/storages/internal/providers/s3/chunked_manifest.go
- backend/internal/modules/storages/internal/providers/s3/download_test.go
- backend/internal/modules/storages/internal/providers/s3/errors.go
- backend/internal/modules/storages/internal/providers/s3/file_deletion_test.go
- backend/internal/modules/storages/internal/providers/s3/inspection.go
- backend/internal/modules/storages/internal/providers/s3/object_lock_test.go
- backend/internal/modules/storages/internal/providers/s3/probe_diagnostic.go
- backend/internal/modules/storages/internal/providers/s3/reassembling_reader_test.go
- backend/internal/modules/storages/internal/providers/s3/response_protection.go
- backend/internal/modules/storages/internal/providers/s3/response_protection_test.go
- backend/internal/modules/storages/internal/providers/s3/retryable_error.go
- backend/internal/modules/storages/internal/providers/s3/upload.go
- backend/internal/modules/storages/s3_class_test.go
- openspec/changes/s3-03-02-response-safety/proposal.md
- openspec/changes/s3-03-02-response-safety/specs/storages/spec.md
- openspec/changes/s3-03-02-response-safety/tasks.md
- openspec/changes/s3-03-02-response-safety/tests.md

Size rationale: The shared client now filters probe and transfer failures once. The tests reuse multipart and copy fixtures. Further cuts would lose checks for contradictory protection evidence, redirected requests, streamed reads, HTTP 200 failures, or the separate persisted causes and logs of logical and physical copies.

Part 03.02 uses the AWS client from 03.01. Follow backend/AGENTS.md. Estimate 65 provider and 215 test lines. Reuse root fixtures for reads, multipart completion, deletion and copy delivery.

**Out of scope**

- Endpoint syntax, custom signing, new retry policy, new provider exceptions and UI.
