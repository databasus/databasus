# Design

## Context

An empty endpoint selects AWS. Part 03.04 validates the derived address.

## Goals / Non-Goals

Prevent submission and explain how to recover without exposing credentials.

## Decisions

Follow frontend/AGENTS.md and the frontend boundaries in docs/architecture.md. Keep draft validation in edit-storage.

## Screens

The endpoint field trims input (EditS3StorageComponent.tsx:212–215). Check the trimmed text before URL normalization can hide dot segments, backslashes, empty user information or trailing `?` and `#`. Accept HTTP and HTTPS for roots and gateway paths. Preserve the submitted scheme or its omission. Keep the empty AWS default. Apply the same rules independently on the server before persistence or contact. Never silently strip unsafe parts or include the input in diagnostics.

Derive one error from current settings on open and every edit. Waiting for the API would send pasted secrets. Block submission through the existing test and save controls (EditStorageComponent.tsx:276–300). Keep Save hidden until a successful retest. Reuse key notices when the endpoint changes (EditS3StorageComponent.tsx:164–203). Translate at render time in all seven languages. Clear the local error after correction and require a new test.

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
    Start the address with http:// or https://.
  [Advanced settings]
  [Test connection - disabled]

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

Use the missing-host message for `https://` and the prefix correction for `https:/host`, `ftp://s3.example.com` and `192.168.1.10:/s3`. Validate AWS Region with Endpoint blank, allowing an empty Region for discovery as in 03.04. Use the credential correction only for @ in the authority. Use the path correction for @ or :/ in a path. Check raw host characters before parsing, and validate scoped IPv6 addresses without losing their zone. Other field errors replace the example above.

- Enter the S3 server address.
- Start the address with http:// or https://.
- Remove ? or # and everything after it.
- Turn off “Use virtual-hosted style” in Advanced settings.
- Use one slash between path parts and at most one at the end. Use only English letters, digits and `-._~`. A path part cannot be just `.` or `..`.

## Risks / Trade-offs

Keep the existing translated error for server rejections. If client and server validation differ, users may see generic reload advice and lose unsaved edits on reload.

## Migration Plan

Follow 03.04. No local state migration.
