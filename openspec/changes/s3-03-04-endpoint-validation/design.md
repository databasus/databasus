# Design

## Context

At bbfbae17, the S3 endpoint is visible to workspace members. The contract must distinguish a hidden setting from the default AWS address.

## Goals / Non-Goals

Allow safe correction without changing persisted schema.

## Decisions

Follow the storage provider boundary in docs/architecture.md and backend/AGENTS.md. Extend the parser from 03.03 to root URLs. Check raw delimiters before parsing, including empty user information, query and fragment. Keep AWS defaults. Accept HTTP and HTTPS for both roots and gateway paths. For empty endpoints derive only the AWS hosts in the delta (bucket.go:105–119). An empty region starts discovery at s3.amazonaws.com. Validate a nonempty region as one DNS label before interpolation. Reject user information, dots, ports, slashes, escapes and delimiters in this label. Do not apply this AWS-only rule to custom endpoints. Keep destination identity and checkpoint hashes for existing roots separate from the discovery URL. Reject invalid saved configurations before discovery. For the upgrade guide, keep the exact-key and retained-backup safeguard below and link to Stored files for the common inventory procedure. Preserve authorized saved tests with a current revision as disconnected HTTP 200 outcomes before contact.

The response currently copies the raw endpoint (internal/httpapi/s3_settings.go:28). Omit every rejected endpoint and set the optional response flag `Storage.hasInvalidS3Endpoint`. When an empty endpoint derives an invalid AWS address, set the same flag, omit both endpoint and region for every role and leave both fields blank for correction. Keep original settings internally for revision and destination checks. A sanitized URL could silently redirect writes. For a rejected stored endpoint, reject omission or blank input before AWS defaulting, even with fresh keys. Require a valid explicit replacement and both keys. Compare the original saved setting before merging credentials (provider.go:65–119). Treat its invalidity as a reason to require both keys even when URL text matches. Replace a rejected region with an explicitly entered clean region or clear it for discovery. Never refill it from storage. Collect all missing fields. A draft operates on a copy. Only a successful update persists credentials and clears the flag.

## Screens

Follow frontend/AGENTS.md and docs/architecture.md § HTTP API. Handle the flag with the generated client in this change. A rename resubmits hidden settings (StorageComponent.tsx:211–215). Keep the rename action and saved Test connection disabled while flagged. Editors can still edit settings. Show one endpoint notice based on whether the member can edit settings. Localize both variants and the replacement prompt in all seven dictionaries. While flagged use a single replacement prompt and suppress address-change notices even when the submitted URL differs. Hide optional AWS hints during replacement. Restore ordinary controls only after the server acknowledges valid settings.

```text
Storage details
  Name [Edit disabled]
  Endpoint
    Editor: Edit Storage settings to correct the S3 address.
    Viewer: Ask a workspace editor to correct the S3 address.
  [Test connection disabled]
  Storage settings [Edit for editors only]

Storage settings
  Region [us-east-1]
  [Access key] [Secret key]
  Endpoint [https://s3.example.com]
  Enter a valid S3 endpoint and both keys.
  [Advanced settings]
  [Test connection disabled until complete] [Cancel]
  [Save after successful test]
```

## Risks / Trade-offs

A hidden endpoint requires explicit correction even when the editor only needs to rename the storage.

## Migration Plan

Reject user information, queries and fragments even at the root on create, edit, test and client construction. Correcting a URL can change the checkpoint hash while leaving the recorded destination unchanged. In that case every retry fails with `S3 cleanup destination changed` before inspection. Fresh keys cannot resolve the mismatch. Downgrade loses access to path endpoints.

1. Before upgrading, identify affected storages and pause new writes. If the original endpoint is trusted, let pending cleanup finish on the old release with unchanged settings and verify the queue has drained. Never restore an unsafe URL to resume cleanup.
2. Obtain the clean endpoint from the provider, verify the physical destination, rotate any exposed credentials and enter both keys separately. For gateway paths, use path-style addressing. Specify `http://` for HTTP gateways. Omitting the scheme selects HTTPS. Work without a checkpoint still requires a matching recorded destination and normal inspection.
3. If a checkpoint no longer matches, retain the request and all progress. Never rewrite its hash, clear version requirements or mark it complete. Have the storage owner use a trusted provider interface to verify the original account, bucket, prefix and exact file keys against live and retained backups. Check manifests, parts, hidden versions, delete markers, incomplete uploads and retention before removing only confirmed, unreferenced remnants. Leave uncertain or protected data untouched.
4. Manual removal does not release the request. Keep it pending while the storage remains in use. If retiring an otherwise eligible storage, review all its pending files before explicitly choosing “Delete anyway”. This abandons every remaining obligation for that storage without deleting remote files.
