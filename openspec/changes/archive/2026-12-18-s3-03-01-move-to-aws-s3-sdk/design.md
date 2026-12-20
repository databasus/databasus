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
| bucket.go, transport.go, destination.go | Use one AWS client per operation in place of the Client/Core split. Derive destination identity from settings independently of SDK routing. | Per-storage credentials, shared connections, cache isolation, original destination comparison |
| upload.go, multipart_upload.go:30–79, object_lock.go | Use distinct inputs for PutObject, CreateMultipartUpload and CompleteMultipartUpload. Drop the empty completion options. | Chunk sizes, part ordering, ownership metadata, storage class only at creation, verified deadlines |
| download.go:30–52, chunked_manifest.go:75–109, reassembling_reader.go | Read `.parts` with GetObject alone when compatible. Only a missing manifest (404) permits a HeadObject on the base key for its size. | Length checks, bounded reads, range resume, version checks, cancellation and body closure |
| connection_probe.go, probe_diagnostic.go:17–106, retryable_error.go, object_lock.go | Share extraction of Smithy error codes and HTTP status across probes, transfers and cleanup. | Both probe layouts, stage and lock diagnostics, verified cleanup ownership, redaction and retry semantics |
| inspection.go, inventory.go, inventory_scan.go, version_protection.go, file_deletion.go:165–206 | Replace Presign and manual HTTP dispatch with SDK inspection operations and DeleteObject. | Original XML, headers, status, cursors, lease checks and individual ordinary deletes |
| file_deletion.go:208–259 | Replace channels with the Deleted and Errors lists from DeleteObjects. Match each requested key and version exactly once across both lists. | Version-specific batches, partial failures and unconfirmed outcomes |

## Risks / Trade-offs

A changed checkpoint hash strands cleanup. A wrong retry can publish duplicate versions. Verify legacy fixtures, cancellation and ambiguous responses before switching. If a provider needs the manifest HEAD to preserve access or distinguish absence from failure, retain it and document the failing case. Local object tests did not exercise the application archive format or hosted providers.

## Migration Plan

Replace the client atomically within the provider. Keep minio-go as an independent test oracle. Verify old archives and unfinished cleanup across the switch and read new objects with the old client. Roll back by restoring the previous binary without converting settings or objects. Implement 03.02 next.

## Implementation checks

On December 18, 2026, the [Go module proxy](https://proxy.golang.org/) metadata and upstream changelogs confirmed the four releases above. All eight added indirect modules in backend/go.mod were published on December 8. All twelve met the seven-day minimum. The [Go vulnerability database](https://pkg.go.dev/vuln/GO-2026-5764) lists fixes in S3 v1.97.3 and eventstream v1.7.8. Both pins include those fixes. The [AWS SDK](https://github.com/aws/aws-sdk-go-v2/security/advisories) and [Smithy](https://github.com/aws/smithy-go/security/advisories) notices showed no outstanding advisory for the selected versions. Both `mise run verify-deps` and `go -C backend mod verify` passed.

The SDK defaults to path addressing for dotted buckets over HTTPS. For virtual hosts the resolver supplies the bucket subdomain before SDK signing. The SDK still handles key escaping. A single manifest GET passed the old archive and failure cases. Only a missing manifest triggers a size check on the base object.
