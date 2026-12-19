# Design

## Context

On 2026-12-19, AWS returned 404 `NoSuchObjectLockConfiguration` for [legal hold](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObjectLegalHold.html) on a readable version with active [retention](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObjectRetention.html). Both lookups returned that error for an unlocked version. [Neon](https://neon.com/docs/storage/s3-compatibility) returned a neighboring upload without echoing the requested prefix, even with a successful empty versioning configuration.

## Goals / Non-Goals

Keep decisions in the S3 provider under `backend/internal/modules/storages/internal/providers/s3/`. The file store retains scheduling and destination checks per `backend/AGENTS.md` and `docs/architecture.md:199–222`.

## Decisions

### Interpret the policy response once

`inspection.go:49–74` classifies every per-version 404 as a missing version. Extend the existing structured 400 check to 404 before that fallback, only for version-specific hold and retention queries. Match the exact XML error and consistent headers. Status alone also covers missing keys. A hostname branch would duplicate the same protocol decision across compatible services.

Keep independent policy checks in `version_protection.go:29–90`. Unset retention cannot verify a requested minimum (`object_lock.go:76–92`).

### Filter only prefixless Neon upload pages

Reuse the certificate-verified HTTPS Neon root check and omitted-prefix condition in `inventory.go:162–169,207–276`, independently of versioning mode. Continue requesting the prefix. Allow unrelated nonempty keys and nonempty key/upload marker pairs on those pages alone. Keep cursor progress, echo, truncation and entry validation before filtering. Follow every page, even one containing only neighbors. Retain the existing exact file match for both discovery and rechecks.

Rejecting the page stalls cleanup. Skipping validation could hide a malformed owned upload. A separate bucket sweep could abort another writer.

## Risks / Trade-offs

- Large shared buckets can extend scans. Preserve deadlines and checkpoint revalidation (`inventory_verification.go:24–99`). A foreign cursor can advance a scan but never authorizes an abort.

## Migration Plan

Deploy without migrations. Rollback restores conservative refusals. Pending requests remain retryable.
