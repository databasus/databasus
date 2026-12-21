# Design

## Context

The S3 client in backend/internal/modules/storages/internal/providers/s3/bucket.go:105 removes the SDK step that sets Accept-Encoding to identity only for Google. The shared transport in s3/transport.go:37 already disables automatic compression. The addressing test in s3/bucket_test.go:339 expects other hosts to sign this header.

## Goals / Non-Goals

Keep the wire request stable across proxy changes to response compression preferences. Keep authentication, TLS, redirects and addressing within the S3 provider as required by backend/AGENTS.md and docs/architecture.md. No proxy detection or proxy configuration is needed.

## Decisions

Remove the same SDK step for all clients before signing. Host lists cannot identify a proxy behind a custom name. Editing the request after signing would itself invalidate the signature. Keep the existing transport so Go neither adds gzip nor decodes stored bytes.

Reuse the shared file cycle from garage_object_storage_test.go:36 with a second endpoint. The local proxy forwards to the same isolated Garage server with the signed host intact. It sets gzip, the value observed through Quick Tunnel. A header assertion alone cannot prove Garage accepts the signature. Keep the independent inventory client on its direct route.

## Risks / Trade-offs

A future SDK change could add a header elsewhere. Inspect both the wire headers and signed names, including discovery, and check gzip-labelled bytes. Quick Tunnel DNS and routing take time to settle. Verify the origin before live checks and keep the tunnel outside the mandatory local suite.
