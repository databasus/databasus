# Proposal

## Why

A backup can fail before the first upload when Cloudflare changes the signed Accept-Encoding header. Garage rejects even a bucket location lookup with HTTP 403. The Google endpoint already avoids this problem, but a proxy can sit in front of any S3 host.

## What Changes

Omit Accept-Encoding on every S3 request from Databasus. Keep signing the request with the configured credentials and keep stored bytes intact. Run the existing Garage file cycle through a local proxy that rewrites the header and check the same regression separately through a temporary Cloudflare tunnel.

A proxy that changes a signed host, path or query can still invalidate a request.

## Capabilities

### New Capabilities

### Modified Capabilities

- `storages` extends the Google signing rule to all S3 destinations.
- `managed-object-storage-tests` checks the same behavior against Garage with and without a proxy.

## Impact

The S3 provider and its tests follow AGENTS.md and backend/AGENTS.md. About 35 handwritten lines cover the fix and its regression checks. No API, schema, configuration or dependency changes.

Out of scope are retry rates, downgrade support, permanent tunnels, CI credentials and changes to other storage protocols.

Change baseline: ccc02560c1b6b6370fb15815dc5c53eeacbbf44c

Owned paths:
- backend/internal/modules/storages/internal/providers/garage_object_storage_test.go
- backend/internal/modules/storages/internal/providers/s3/bucket.go
- backend/internal/modules/storages/internal/providers/s3/bucket_test.go
