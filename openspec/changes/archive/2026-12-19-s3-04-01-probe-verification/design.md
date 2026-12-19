# Design

## Context

The S3 provider trusts an issued non-null ID for ownership and removal (backend/internal/modules/storages/internal/providers/s3/connection_probe.go:35–72,103–136). Garage 2.6.0 returned HTTP 200 without a version header or Server identifier. R2 returned 501 on the ID read.

## Goals / Non-Goals

Keep ordinary checks usable across gateways. Preserve protection and backup cleanup rules in backend/AGENTS.md and docs/architecture.md:203–222.

## Decisions

Keep one verifier for ordinary and multipart writes (s3/connection_probe.go:103–136). Check retention first. Use raw response inspection (s3/response.go:20–64) to distinguish absent, empty and duplicate headers and validate structured errors. All successful reads share one content and owner check. Preserve sanitized diagnostics.

Decide from each response without a provider registry or capability cache. A gateway can handle the two writes differently. Neither its name nor the first read proves what the second read will return.

For an unprotected probe, use the same history guard for missing write IDs, unsupported reads and HTTP 200 without a version header. Reuse bucket inspection (s3/inventory.go:76–105). A known enabled or suspended state blocks weaker evidence. Unknown history permits proof of ordinary access because the exact content and unique owner must still match. A second GET after 200 could read a replacement.

Keep the written key and distinguish a confirmed immutable version from a replaceable probe. Only the former can reach version deletion. Decide separately for each upload, even on failure. Preserve literal `null` behavior and the missing-ID guard for earlier probes.

## Risks / Trade-offs

Unconfirmed probes can remain. A connection check cannot prove the bucket's cleanup capabilities. Change 05 reports those separately.

## Migration Plan

No stored state changes. Reverting can reject working connections again.
