# Design

## Context

[Supabase](https://supabase.com/docs/guides/storage/s3/authentication) uses an HTTPS base path. The original provider separates address identity (destination.go:11–46), key reuse (provider.go:95–119) and checkpoint hashes (deletion_checkpoint.go:30–58). Keep those checks in the client from 03.01.

## Goals / Non-Goals

Support mounted S3 without changing object keys, root addressing or trust rules.

## Decisions

Follow backend/AGENTS.md and docs/architecture.md § Stored files. Validate the original base path before normalization using the grammar in the delta. Reject ambiguous paths, virtual hosting on paths, user information, queries and fragments before contact. Do not repair input. Root restrictions and field errors follow in 03.04.

Share URL parsing and defaults between bucket.go and destination.go. Honor explicit HTTP and HTTPS for roots and paths. Default to HTTPS and never retry over HTTP after a TLS failure. Keep request validation separate from destination comparison. Normalizing a stored address for comparison must never make an invalid request valid.

Pass the complete URL to [BaseEndpoint](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-endpoints.html) and disable automatic virtual hosting for gateway paths. Reuse bucketEndpoint.ResolveEndpoint to force path addressing there while preserving root addressing. Let the default resolver and signer compose every request, including bucket-level inspection, region discovery and deletion. Prefixing object keys breaks bucket queries. Rewriting signed requests invalidates their signatures. Reuse 03.02 response handling and the shared proxy and TLS policy. No gateway transport, credential extraction from Authorization, manual signature verifier or MinIO retry-code list is needed.

Keep the region cache unchanged. Its key already includes the full URL and bucket (region.go:30). Preserve exact submitted text for secret reuse. Retain the path in recorded destinations and checkpoint hashes. Compare both before any region discovery on resume, including after a cold restart. Keep root fingerprints byte-compatible.

## Risks / Trade-offs

Explicit HTTP supports gateways without TLS but leaves traffic unencrypted in transit. A successful write proves nothing about version history. Preserve strict inspection and ordinary versus versioned deletion. A gateway must never inherit trusted host exceptions merely by its path.

## Migration Plan

No automatic URL conversion. Release with 03.04–03.06. Follow [endpoint recovery](../s3-03-04-endpoint-validation/design.md#migration-plan) for previously accepted unsafe URLs. A downgrade needs root settings or a path-capable client.
