# Design

## Context

The restricted B2 key returned 403 for all three protection reads and 204 for exact deletion. The real provider cycle stopped at small-file preflight. [Backblaze](https://www.backblaze.com/docs/cloud-storage-application-key-capabilities) and [AWS](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock-managing.html) separate these permissions.

## Goals / Non-Goals

Keep policy decisions inside the S3 provider per backend/AGENTS.md. Preserve publication and atomic cleanup scheduling (docs/architecture.md, Stored files). No changes to upload verification, connection probes or R2 native locks.

## Decisions

- Use the original write decision from backend/internal/modules/storages/internal/files/deletion_check.go:83 and deletion_job.go:223 throughout the shared scan (internal/providers/s3/inventory_scan.go:69). Current settings can change. Preserve explicit requests during interrupted upload cleanup too.
- Classify exact status, XML code and consistent headers at s3/inspection.go:52. A generic permission error loses the cause. Limit the exception to policy reads during removal. Never treat a denied bucket lookup as evidence of no lock. Keep independent version checks when bucket configuration cannot establish absence.
- In s3/version_protection.go:15–62, continue past qualifying denials to check the other policy and later versions. Block on known protection or unresolved evidence. Keep version-specific batches, individual result validation and final scans (s3/file_deletion.go:40–83,235–299). A B2 hostname switch would miss other restricted keys.
- Reuse internal/providers/object_storage_file_cycle_test.go:35–86. Mark both B2 targets versioned. In the independent gateway, before object_storage_clients_test.go:134–137 discards the body, verify HTTP 403 and one unambiguous XML AccessDenied code with consistent headers for each expected bucket or exact-version request. Keep only the verdict per operation. Never report bodies, headers or keys. MinIO synthesizes AccessDenied for an empty 403.
- When object_storage_run_test.go:109 rebuilds access for teardown, carry the original protection request from object_storage_protection_test.go:59. An ordinary default could authorize removal after a failed COMPLIANCE check.

## Risks / Trade-offs

Hidden external locks can strand parts after catalog removal. Document lost restore access and recommend granting policy reads. Existing cleanup retries remain unchanged.

## Migration Plan

Local settings and CI secret bindings are prepared. Add the required result with its passing test. Rollback restores blocking behavior and cannot restore removed data.
