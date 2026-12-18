# Design

## Context

An absent endpoint usually selects AWS. Part 03.04 distinguishes an unsafe saved address.

## Goals / Non-Goals

Prevent submission and explain how to recover without exposing credentials.

## Decisions

Follow frontend/AGENTS.md and the frontend boundaries in docs/architecture.md. Keep draft validation in edit-storage and saved actions on the storage page.

## Screens

The endpoint field trims input (EditS3StorageComponent.tsx:212–215). Check the trimmed text before URL normalization can hide dot segments, backslashes, empty user information or trailing `?` and `#`. Accept HTTP and HTTPS for roots and gateway paths. Preserve the submitted scheme or its omission. Keep the empty AWS default outside legacy correction. Apply the same rules independently on the server before persistence or contact. Never silently strip unsafe parts or include the input in diagnostics.

Derive one error from current settings on open and every edit. Waiting for the API would send pasted secrets. Block submission through the existing test and save controls (EditStorageComponent.tsx:276–300). Keep Save hidden until a successful retest. Reuse key notices only for ordinary changes (EditS3StorageComponent.tsx:164–203). Translate at render time in all seven languages. In shared/api/requireData.ts:29–35 validate Problem.errors before normalization loses fields. Retain only validated field identifiers on ApiError. Ignore malformed entries and discard provider details. The storage entity adapter classifies invalid_request for settings.s3Endpoint and settings.s3Region through its public API. Leave unrelated errors on the existing translated path. Reuse this boundary for name errors in 03.06.

Save failures currently check only session and editor context (useStorageDraft.ts:213–214). Capture the settings revision at submission. Apply test and save field errors only while session, context, settings and relevant request revisions still match (docs/architecture.md:617–633). Clear the field error after correction, invalidate the old test and require retesting. Preserve newer feedback, successful save reconciliation and unrelated error handling.

```text
Add storage                                      [x]
  Storage - is a place where backups will be stored (local disk, S3, etc.)
  Name [Offsite]
  Type [S3 v]
  S3 Bucket [backups]
  Region [us-east-1]
  Access key [********]
  Secret key [********]
  Endpoint [ftp://s3.example.com] [AWS help]
    Use HTTP or HTTPS.
  [Advanced settings]
  [Test connection - disabled]

Storage settings while replacing a hidden endpoint
  [Access key] [Secret key]
  Endpoint [https://s3.example.com]
    Enter a valid S3 endpoint and both keys.
  [Advanced settings]
  [Test connection - disabled] [Cancel]

Storage settings after entering an invalid address
  [existing key fields and address change notices]
  Endpoint [address]
    Remove @ and any username or password before it.

After returning to AWS defaults and editing Region
  Region [us-east-1/path]
    Enter an AWS region such as us-east-1, or leave Region blank for automatic detection.
  [Access key] [Secret key]
  Endpoint [https://s3.example.com (optional)] [AWS help]
  [Advanced settings]
  [Test connection - disabled] [Cancel]
```

Keep the 03.04 correction flow and use the flag from the latest acknowledged storage. While the saved storage is flagged, show only the example URL as the placeholder and hide the tooltip suggesting an empty AWS endpoint (EditS3StorageComponent.tsx:218–224). Provide a named, focusable AWS help button with hover, keyboard focus and touch triggers. Keep the existing placeholder and tooltip for ordinary settings and restore them after successful replacement.

Use the missing-host message for `https://` and the scheme message for `ftp://s3.example.com`. Validate AWS Region with Endpoint blank, allowing an empty Region for discovery as in 03.04. Use the credential correction only for @ in the authority. Use the path correction for @ in a path. Other field errors replace the example above. While flagged show one replacement prompt until the address and keys are complete. A specific field correction takes its place while invalid. Never show address-change notices for a flagged record. Use the last message for an unclassified server field error.

- Enter the S3 server address.
- Use HTTP or HTTPS.
- Remove ? or # and everything after it.
- Turn off “Use virtual-hosted style” in Advanced settings.
- Use one slash between path parts and at most one at the end. Use only English letters, digits and `-._~`. A path part cannot be just `.` or `..`.
- Check the S3 endpoint address.

## Risks / Trade-offs

Client checks need parity with the API. Keep server field handling for stale clients.

## Migration Plan

Ship with 03.04 and 03.06. No local state migration.
