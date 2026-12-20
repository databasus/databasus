# Proposal

## Why

Seeing the original workspace on a server does not prove that the owner can still decrypt a database backup stored in S3.

## What Changes

- Extend the Desktop-to-server test with an encrypted PostgreSQL backup and a later Databasus archive in MinIO.
- Restore on a clean server without access to the Desktop profile. Verify the storage, backup ID, schema and row checksum.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

Stage 09, final part. Follow 02. Verification needs the backend test environment, PostgreSQL 17 tools and MinIO. Follow root and `backend/AGENTS.md`. Estimate 155 added or replaced Go test lines.

**Out of scope**
- Production changes, live cloud accounts, cross-version recovery, copying local storage and installer testing.
