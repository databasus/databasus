# Design

## Context

The client receives the whole endpoint after scheme removal (backend/internal/modules/storages/internal/providers/s3/bucket.go:477–521). minio-go v7.4.1 utils.go:188 rejects a path. [Supabase](https://supabase.com/docs/guides/storage/s3/authentication) requires one. Its [version history](https://supabase.com/docs/guides/storage/buckets/object-versioning) can survive key deletion.

## Goals / Non-Goals

Keep one S3 client implementation. Support fixed HTTPS gateway paths with path-style buckets. Keep signing and virtual hosting unchanged on valid host-only addresses.

## Decisions

Move client construction, credential decryption and region selection out of file transfer (bucket.go:444–531). Share one endpoint parser across validation, client creation and destination handling. Separate authority and base path during validation. Reject empty interior segments, dot segments, escapes, user info, queries, fragments and backslashes. Accept ordinary unreserved segments and one trailing slash. Keep exact saved endpoint comparison for secret reuse (provider.go:104–119). Preserve legacy destination normalization (destination.go:21–46) without allowing invalid addresses for network access. Key the region cache by full endpoint including scheme and base path plus bucket (transport.go:71–73). Authority alone mixes tenants.

Keep both cleanup checks. The recorded destination omits user information, queries and fragments. The checkpoint hashes the full client URL, bucket, base key and addressing mode (file_deletion.go:97–120). Preserve the existing hash input for valid root endpoints. Include the gateway base path in the checkpoint even though the client receives only the authority.

Build the existing client against the authority and force path-style lookup for gateway paths. Keep decrypted credentials local to the operation. Route SDK calls, region discovery and the signed inspection and single-delete requests from 01 through the same configured transport. Direct inspection currently takes the shared pool itself (inspection.go:48–66), bypassing any client wrapper. For path endpoints only, use a per-client transport around `sharedTransports.get(IsSkipTLSVerify)` (transport.go:27–33). Preserve the selected proxy and certificate policy on every operation including inspection. Prepend the path exactly once on a cloned request, preserve escaped keys, query, payload hashes, trailers and region, and regenerate the final signature with the existing V4 signer. Strip prior signing fields first. Never send an intermediate root request, follow a redirect with credentials or log a signed URL. Blindly rewriting a signed URL breaks authentication.

Verify signatures at an independent local gateway. Use 01 for ordinary removal. The tested service rejected batches without XML content type. Treat ListBucketResult on a version query and object bytes on hold queries as unusable.

Follow the provider boundary and stored-file rules in docs/architecture.md:203–235,326–343 and backend/AGENTS.md.

## Screens

A rename resubmits the endpoint and disables settings editing until cancelled (StorageComponent.tsx:198–215,356–402). In the storage API adapter recognize only `invalid_request` with field `settings.s3Endpoint` before requireData discards field errors (shared/api/requireData.ts:29–35). Preserve other errors. Avoid parsing server text or echoing the URL. Keep saved connection failures under the existing 200 outcome after revision checks.

Share the endpoint guidance across both views in all seven dictionaries per frontend/AGENTS.md and docs/frontend-design.md. Only a rename adds the cancellation instruction. Preserve the draft on error. Keep the existing primary actions and clear stale errors on correction.

```text
Storage details
  Cancel the rename and edit Storage settings.
  Remove any username and password from the address.
  Delete the first ? or # and everything after it.
  For a path like /storage/v1/s3, use HTTPS and turn off “Use virtual-hosted style”.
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
  For a path like /storage/v1/s3, use HTTPS and turn off “Use virtual-hosted style”.
  Separate the parts with one slash. Use only English letters, digits and -._~
  in each part. A part cannot be just . or ..
  If you change the address, enter both keys again.
  [existing key fields]
  [Test connection] [Cancel]
```

## Risks / Trade-offs

Check explicit and inferred region, escaped keys, ranges, manifests and cancellation. If versioning is enabled or suspended, missing version APIs prevent cleanup.

## Migration Plan

Reject user information, queries and fragments even at the root on create, edit, test and client construction. Correcting a URL can change the checkpoint hash while leaving the recorded destination unchanged. In that case every retry fails with `S3 cleanup destination changed` before inspection. Fresh keys cannot resolve the mismatch. Downgrade loses access to path endpoints.

1. Before upgrading, identify affected storages and pause new writes. If the original endpoint is trusted, let pending cleanup finish on the old release with unchanged settings and verify the queue has drained. Never restore an unsafe URL to resume cleanup.
2. Verify the physical destination, remove rejected components and resubmit keys separately. Use plain HTTPS gateway segments and path-style addressing. Work without a checkpoint still requires a matching recorded destination and normal inspection.
3. If a checkpoint no longer matches, retain the request and all progress. Never rewrite its hash, clear version requirements or mark it complete. Have the storage owner use a trusted provider interface to verify the original account, bucket, prefix and exact file keys against live and retained backups. Check manifests, parts, hidden versions, delete markers, incomplete uploads and retention before removing only confirmed, unreferenced remnants. Leave uncertain or protected data untouched.
4. Manual removal does not release the request. Keep it pending while the storage remains in use. If retiring an otherwise eligible storage, review all its pending files before explicitly choosing “Delete anyway”. This abandons every remaining obligation for that storage without deleting remote files.
