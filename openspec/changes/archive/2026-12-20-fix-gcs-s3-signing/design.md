# Design

## Context

See [the incident and scope](proposal.md#why). At `6232acde`, paths below start at `backend/internal/modules/storages/internal/providers/` unless stated otherwise. [The SDK migration](https://github.com/databasus/databasus/commit/2f8543b1ab3cc3d1afb422ea8d6f95f5b0d44e5b) replaced a [signer that excluded Accept-Encoding](https://github.com/minio/minio-go/blob/v7.4.1/pkg/signer/request-signature-v4.go#L58-L65). The [new middleware](https://github.com/aws/aws-sdk-go-v2/blob/service/internal/accept-encoding/v1.13.28/service/internal/accept-encoding/accept_encoding_gzip.go) adds identity before signing. The [signer](https://github.com/aws/aws-sdk-go-v2/blob/v1.49.1/aws/signer/internal/v4/headers.go#L3-L14) includes it.

A read-only SigV4 comparison on 2026-12-20 used the same credentials, region `auto` and prefix. GCS refused ListObjectsV2 with signed identity and accepted it without the header. Both path and virtual addresses worked without it. Versioning returned an empty VersioningConfiguration and multipart listing succeeded. These checks used curl and did not exercise Databasus writes.

## Goals / Non-Goals

Keep endpoint logic inside S3 and cloud settings in test support, following backend/AGENTS.md (Dependencies, Engines and providers, Stored files, Logging) and docs/architecture.md:126,214–218. Keep one production client and the independent inspector. Never log signed requests, credentials or provider error bodies.

## Decisions

1. **Select by configured host.** Use the exact case-insensitive hostname comparison that already guides virtual hosting in s3/bucket.go:143–158. Match before the bucket becomes a subdomain. A suffix check could change unrelated destinations. An exact match on the final hostname would miss requests that use the bucket as a subdomain. Keep current endpoint validation and routing, including dotted HTTPS buckets.
2. **Remove only the GCS request middleware.** Add a GCS-only stack option beside response protection at s3/bucket.go:103–119. Remove `DisableAcceptEncodingGzip` from Finalize before signing and propagate setup errors. The same constructor handles region discovery (s3/region.go:116–128) and transfers. Editing headers in the transport would be too late. Keep the existing signer, checksums, retries and redirect refusal. Avoid a custom signer or rewriting Authorization.
3. **Prevent automatic decoding.** Set `DisableCompression` when constructing both shared S3 transports (s3/transport.go:19–46). Mutating them per request risks races and cloning per call loses pooling. Without the setting, [Go may request gzip and decode it automatically](https://pkg.go.dev/net/http#Transport). Other SDK clients still set identity. Check the separate R2 version request too (s3/inventory.go:83–124), since it shares this transport without the SDK header. This controls client decoding only. Databasus writes no gzip content encoding (s3/upload.go:231–238, s3/multipart_upload.go:36–42). Externally changed metadata can trigger [server-side transcoding](https://docs.cloud.google.com/storage/docs/transcoding).
4. **Use the shared matrix.** Add GCS to the service table in `TestCloudObjectStorage` (neon_object_storage_test.go:23–39). Use its existing `RequireCloud` and `runObjectStorageFileCycle` path. A separate smoke test would miss cancellation or leftover uploads. Extend providertest/cloud.go:31–100 and object_storage_settings_test.go:15–114 for the HTTPS Google root, optional :443 and trailing slash. Require a valid region and document `auto`. Preserve the path-style independent inspector alongside automatic provider addressing (object_storage_clients_test.go:60–98).
5. **Require the individual result.** Extend .github/workflows/ci-release.yml:32–47,328–332 and scripts/ci/tests/neon_secret_test.py:25–35,152–190. Use the existing group condition for all five secrets and add the exact GCS child to REQUIRED_TESTS. Parent success can hide a skipped child. Keep the existing runner and protection targets.

## Risks / Trade-offs

- A future SDK update may change signing. Check signed header names locally for PutObject and GetObject, including a retry, without dumping Authorization. The shared cycle also exercises HeadObject on a small file (s3/download.go:37) and CreateMultipartUpload on a large one (s3/multipart_upload.go:36).
- GCS returned ListBucketResult for a read-only versions request. It cannot prove empty history. Keep strict root and prefix checks (s3/inventory.go:170–215). Use a dedicated bucket that has never been versioned. Fail closed if a version inventory is required. Only remove owned objects and uploads under the isolated run prefix.
- Cloud unavailability can block a release. Keep this failure visible and report the operation safely. A skipped run provides no live evidence.

## Migration Plan

Keep the five example entries commented so mise preserves injected values. Document the bucket prerequisites in docs/testing.md:289–305. Before enabling the release check, provision matching repository secrets for endpoint, region, bucket, access key and secret key using a dedicated test identity with bucket-scoped object and metadata access. See [Google Cloud IAM roles](https://docs.cloud.google.com/storage/docs/access-control/iam-roles). Local credentials do not configure CI. No application data migration is needed. Rolling back the release check and client together restores the previous required set and reintroduces the GCS failure.
