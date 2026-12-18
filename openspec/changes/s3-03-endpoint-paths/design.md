# Design

## Context

Paths below refer to backend/internal/modules/storages/internal/providers/s3/. Client setup already lives on the per-call bucket (bucket.go:60–141). [minio-go v7.4.1](https://github.com/minio/minio-go/blob/v7.4.1/utils.go#L188) rejects the path required by [Supabase](https://supabase.com/docs/guides/storage/s3/authentication).

## Goals / Non-Goals

Support HTTPS gateways in the existing S3 provider. Leave valid root requests and virtual hosting unchanged.

## Decisions

Parse the endpoint once per client in the existing setup. Share parsing with validation and destination handling. Default a missing scheme to HTTPS for hosts and paths. Reject explicit HTTP paths before contact. Preserve exact endpoint comparison for key reuse (provider.go:104–119) and legacy destination normalization (destination.go:21–46). Use the full endpoint including scheme and path plus bucket for region caching (transport.go:71–87). Two tenants can share a host and bucket name.

Pass only the authority to the SDK for gateways and force path-style lookup. Wrap the selected shared transport only for these clients. Use it for region lookup, SDK calls and both direct requests that currently bypass the client transport (inspection.go:49–66, file_deletion.go:166–184). Keep credentials local to the operation. On a cloned request prepend the path once, remove old signature fields and sign the final target with the existing V4 signer. Preserve key escaping, query parameters, payload hashes, trailers and signing region. Rewriting the path alone invalidates the signature. Never send a root request first, forward credentials on redirect or log signed URLs.

Keep both destination checks. The stored address omits user information, queries and fragments. The checkpoint hashes the client URL, bucket, base key and addressing mode (deletion_checkpoint.go:30–58). Include the gateway path in that hash even though the SDK sees only the authority. Preserve the exact input for valid root URLs.

Reuse the inventory checks and individual deletion from 01. An ordinary listing cannot answer a version query, and file bytes cannot establish protection. [Supabase can retain versions](https://supabase.com/docs/guides/storage/buckets/object-versioning).

Follow the provider boundary and stored-file rules in docs/architecture.md:203–235,326–343 and backend/AGENTS.md.

## Screens

A rename resubmits the endpoint and disables settings editing until cancelled (StorageComponent.tsx:198–215,356–402). In the storage API adapter recognize only `invalid_request` with field `settings.s3Endpoint` before requireData discards field errors (shared/api/requireData.ts:29–35). Preserve other errors. Avoid parsing server text or echoing the URL. Keep saved connection failures under the existing 200 outcome after revision checks.

Share the endpoint guidance across both views in all seven dictionaries per frontend/AGENTS.md and docs/frontend-design.md. Only a rename adds the cancellation instruction. Preserve the draft on error. Keep the existing primary actions and clear stale errors on correction.

```text
Storage details
  The saved S3 endpoint is invalid. Cancel the rename, then edit Storage settings.
  Remove any username and password from the address.
  Delete the first ? or # and everything after it.
  For a path like /storage/v1/s3, use HTTPS and turn off “Use virtual-hosted style” in Advanced settings.
  Separate the parts with one slash. Use only English letters, digits and -._~
  in each part. A part cannot be just . or ..
  If you change the address, enter both keys again.
  Name [draft] [Cancel]
  [Save]
  Storage settings [Edit]

Storage settings
  Endpoint [address]
  Remove any username and password from the address.
  Delete the first ? or # and everything after it.
  For a path like /storage/v1/s3, use HTTPS and turn off “Use virtual-hosted style” in Advanced settings.
  Separate the parts with one slash. Use only English letters, digits and -._~
  in each part. A part cannot be just . or ..
  If you change the address, enter both keys again.
  [existing key fields]
  [Test connection] [Cancel]
```

## Risks / Trade-offs

A gateway may accept writes but lack version APIs. Keep cleanup pending whenever neither ordinary mode nor a complete version inventory can be established.

## Migration Plan

Reject user information, queries and fragments even at the root on create, edit, test and client construction. Correcting a URL can change the checkpoint hash while leaving the recorded destination unchanged. In that case every retry fails with `S3 cleanup destination changed` before inspection. Fresh keys cannot resolve the mismatch. Downgrade loses access to path endpoints.

1. Before upgrading, identify affected storages and pause new writes. If the original endpoint is trusted, let pending cleanup finish on the old release with unchanged settings and verify the queue has drained. Never restore an unsafe URL to resume cleanup.
2. Verify the physical destination, remove rejected components and resubmit keys separately. Use plain HTTPS gateway segments and path-style addressing. Work without a checkpoint still requires a matching recorded destination and normal inspection.
3. If a checkpoint no longer matches, retain the request and all progress. Never rewrite its hash, clear version requirements or mark it complete. Have the storage owner use a trusted provider interface to verify the original account, bucket, prefix and exact file keys against live and retained backups. Check manifests, parts, hidden versions, delete markers, incomplete uploads and retention before removing only confirmed, unreferenced remnants. Leave uncertain or protected data untouched.
4. Manual removal does not release the request. Keep it pending while the storage remains in use. If retiring an otherwise eligible storage, review all its pending files before explicitly choosing “Delete anyway”. This abandons every remaining obligation for that storage without deleting remote files.
