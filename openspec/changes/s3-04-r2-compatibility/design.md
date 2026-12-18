# Design

## Context

The S3 provider requires confirmed unversioned storage for a missing ID and treats any non-null ID as immutable (connection_probe.go:119–147, object_lock.go:54–62). R2 returned an upload ID but rejected the version read with 501. [Cloudflare](https://developers.cloudflare.com/r2/api/s3/api/) lists GetBucketVersioning as unsupported.

## Goals / Non-Goals

Verify both test writes on compatible gateways regardless of hostname. Keep backup deletion independent of test success.

## Decisions

Keep requested protection checks first. For ordinary writes try each issued ID. Only a missing ID or a structured 501 NotImplemented on that read warrants checking bucket history for a key read. Enabled or suspended versioning rules it out. A denied bucket query leaves history unknown. A denied object read fails the test. Reuse the byte comparison and per-write owner check for every key read. Preserve literal `null` handling. Never replay a write.

For an immutable ID require exactly one matching X-Amz-Version-Id on the GET, matching bytes and the original per-write ownership value. A gateway can ignore versionId and serve an identical replacement. Missing or conflicting evidence fails without fallback. Pass only a verified immutable ID to removal (connection_probe.go:35–72), including after a later failure.

Keep Garage and Neon recognition scoped as today (inspection.go:87–103, inventory.go:76–105,130–137). Use the full endpoint from 03. Only a certificate-verified HTTPS root on port 443 with exactly 32 hexadecimal digits before `.r2.cloudflarestorage.com` defaults to region `auto`. Preserve explicit regions.

[R2 listing consistency](https://developers.cloudflare.com/r2/reference/consistency/) and [deletion by key](https://developers.cloudflare.com/r2/objects/delete-objects/) do not rule out hidden history. Keep the existing backup checks. HTTP 400 InvalidArgument for X-Amz-Algorithm followed by 501 NotImplemented on version listing leaves cleanup pending. Do not parse that error pair into a capability or cache probe results.

Follow backend/AGENTS.md and docs/architecture.md:203–235,326–343.

## Risks / Trade-offs

Key reads can leave probes behind. Change 05 reports cleanup separately. The hosted cycle in 06 must fail if actual backup removal cannot be verified. Preserve nested prefixes and literal percent escapes.

## Migration Plan

Retry pending work at the original destination. Rollback loses the new readback rules and R2 region default.
