# Design

## Context

At bbfbae17, paths below refer to backend/internal/modules/storages/internal/providers/s3. Client creation (bucket.go:60–134), region discovery (transport.go:71–98), raw inspection (inspection.go:48–117) and deletion (file_deletion.go:165–246) depend on minio-go. Follow backend/AGENTS.md and docs/architecture.md:343–345,490,560.

## Goals / Non-Goals

One production SDK, unchanged public behavior. No gateway activation, new storage type, alternate file format or data rewrite.

## Decisions

- Pin the tested Go modules in backend/go.mod and go.sum, subject to the dependency guide at apply. The local matrix passed with [S3 v1.118.1](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/s3@v1.118.1) and credentials v1.21.11 (December 10), core v1.49.1 and Smithy v1.29.0 (December 8, 2026). Recheck publication dates and advisories for the full graph. Keep minio-go only in test code, including independent readers in apptest and providertest. Verify the server dependency graph.
- Use explicit S3 options, storage credentials and existing reusable proxy/TLS transports. Ambient configuration could send another tenant's credentials. Preserve HTTP roots, implicit HTTPS, AWS regional defaults, automatic versus forced virtual addressing and existing root URL spelling for checkpoint hashes (deletion_checkpoint.go:30–58). Keep the previous path rejection until 03.03. Do not silently drop unsupported URL components or let endpoint resolution redirect traffic.
- Honor explicit regions. For missing regions retain successful lookup caching per endpoint and bucket. Map the empty AWS location to us-east-1. Garage rejected HeadBucket and returned AuthorizationHeaderMalformed to GetBucketLocation signed for us-east-1. Observe the bounded XML Region field before SDK decoding, validate the signing region, retry discovery once on the same origin and cache only a confirmed result. Never derive a host from error text. Preserve existing permission fallbacks.
- Use low-level operations with replayable part buffers. A transfer manager could alter memory bounds, retries and the 5 GiB object layout (upload.go:62–167). Preserve prepared sizes, manifests, storage classes, checksums required by retention and batch deletion, ranges, deadlines, cancellation and abort. Avoid optional checksum trailers on incompatible stores. Keep retries under the existing budgets, with one SDK attempt for uncertain writes. Classify Smithy and HTTP errors before safe diagnostics.
- Preserve the original XML and response headers for strict inventory and protection decisions via operation-scoped response handling. Typed zero values lose missing fields and duplicate markers. Keep signing inside the SDK, including ordinary deletes and paginated inspections. Do not use a generic presigned request builder or reconstruct signed URLs.

## Replacement boundaries

| Area at bbfbae17 | Replace | Retain |
|---|---|---|
| bucket.go, transport.go, destination.go | minio.New and EndpointURL as a source of identity | Per-storage credentials, shared connections, cache isolation, original destination comparison |
| upload.go, multipart_upload.go, object_lock.go | PutObject and Core calls, SDK-specific options | Chunk sizes, part ordering, ownership metadata, storage class only at creation, verified deadlines |
| download.go, chunked_manifest.go, reassembling_reader.go | StatObject, lazy GetObject and Core reads | Length checks, bounded reads, range resume, version checks, cancellation and body closure |
| connection_probe.go, probe_diagnostic.go, retryable_error.go | SDK response casts and message extraction | Both probe layouts, stage and lock diagnostics, verified cleanup ownership, status and retry semantics |
| inspection.go, inventory.go, inventory_scan.go, version_protection.go, file_deletion.go | Generic Presign calls, client types, streamed batch results | Original evidence, cursors, lease checks, individual ordinary deletes, version-specific batches and partial failures |

## Risks / Trade-offs

A changed checkpoint hash strands cleanup. A wrong retry can publish duplicate versions. Verify legacy fixtures, cancellation and ambiguous responses before switching. Local object tests did not exercise the application archive format or hosted providers.

## Migration Plan

Replace the client atomically within the provider. Keep minio-go as an independent test oracle. Verify old archives and unfinished cleanup across the switch and read new objects with the old client. Roll back by restoring the previous binary without converting settings or objects. Implement 03.02 next.
