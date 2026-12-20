# Proposal

## Why

In #988 a bucket-scoped Backblaze key can delete versions but cannot inspect Object Lock. Manual deletion and retention block ordinary backups on any S3 service with this permission split.

## What Changes

- Allow deletion attempts when S3 explicitly denies or lacks protection reads and Databasus requested no lock at upload.
- **BREAKING** An unreadable external lock can now leave files behind after catalog removal. Restore access and already deleted parts cannot be recovered by cleanup retries.
- Require a real restricted B2 cycle alongside both existing B2 checks.

## Capabilities

### New Capabilities

### Modified Capabilities

- `backup-deletion-protection` covers catalog decisions.
- `logical-backups` and `physical-backups/operations` apply the same protection decision to copies and chains.
- `databasus-backups` applies the decision separately to each expired archive copy.
- `storage-file-cleanup` defines the shared exception for policy reads.
- `storages` aligns inherited protection with deletion.
- `managed-object-storage-tests` exercises restricted credentials.
- `ci-pipeline` requires the additional result on both architectures.

## Impact

Under AGENTS.md and backend/AGENTS.md, estimate 240 handwritten lines across S3 and its callers (55), extensions to existing regression tests (105), cloud checks (55), CI and guidance (25). Required cloud runs need five additional settings. API, schema, dependencies, UI and retry behavior stay unchanged. The deletion rule applies to all S3 providers.
