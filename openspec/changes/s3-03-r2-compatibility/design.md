# Design

## Context

R2 returned a nonempty ID on upload and 501 on version read. Signed bucket versioning returned 400 InvalidArgument for X-Amz-Algorithm and version listing returned 501. See [Cloudflare S3 compatibility](https://developers.cloudflare.com/r2/api/s3/api/). Current code reads every ID (backend/internal/modules/storages/internal/providers/s3/connection_probe.go:161–188).

## Goals / Non-Goals

Confine the only new hostname exception to ordinary S3. Keep the existing settings, credential boundary and strict protection checks.

## Decisions

Keep compatibility rules together in the S3 package. Use the complete endpoint from 04 for service identity. At the protocol boundary decode each error once and retain only the evidence needed for that operation. Move Garage recognition and Neon exceptions here from inspection.go:86–101 and inventory.go:76–105,130–137. Preserve their existing scope, including the Neon-only missing multipart prefix. Avoid a stored provider profile because responses can change between requests.

Use the same versioning decision for probe reads, preflight, deletion and final verification. Keep bucket history separate from whether a particular write has a usable immutable ID (object_lock.go:57–68). A nonempty ID alone cannot establish both. Preserve exact-version retention verification.

For R2 require verified HTTPS, default port, root endpoint and exactly a 32-hex account label followed by .r2.cloudflarestorage.com. Use region auto when omitted. Reject lookalikes, aliases and unverified TLS. Match the precise signed-query rejection and structured 501 NotImplemented on a file-scoped version listing. Parse only the expected diagnostic locally. Never expose the response. A general 400, 403, timeout or 501 cannot establish mode. Recheck at each ordinary boundary. Positive version evidence takes priority.

Only on an ordinary R2 version read rejected with 501 NotImplemented, require that evidence before reading by key. Check both bytes and per-write ownership. Classify both uploads independently and prevent removal by an internal ID even after partial failure. Never downgrade requested protection. Retain explicit regions and ordinary location discovery elsewhere.

Follow the provider boundary and stored-file rules in docs/architecture.md:203–235,326–343 and backend/AGENTS.md.

## Risks / Trade-offs

Check signed queries and nested prefixes without requesting URL encoding or decoding literal percent escapes twice. Avoid caching evidence across jobs. A changed response leaves the operation unverified.

## Migration Plan

Retry outstanding work on the original destination using fresh evidence. Preserve mandatory version scans. Rollback restores the readback and cleanup failures.
