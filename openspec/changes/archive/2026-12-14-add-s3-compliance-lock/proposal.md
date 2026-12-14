# Proposal

## Why

Operators who can set Object Lock on individual S3 uploads may lack permission to change the bucket defaults. They need a way to set a minimum retention period when Databasus uploads each backup. Without a retention date, anyone who obtains storage credentials with deletion rights can delete the backup.

## What Changes

- Offer an optional positive number of days for S3 Object Lock. Enabling it requests only COMPLIANCE. Explain the irreversible protection before saving.
- **BREAKING** When testing a saved S3 storage, clients must send the `probeRevision` they received with the settings on display. If the revision is missing or stale, Databasus rejects the test before writing a file. Requests for other providers stay unchanged.
- With a minimum set, request COMPLIANCE only on a bucket with Object Lock enabled and no default. Reject any default or unreadable configuration observed immediately before each creation attempt. Administrators must coordinate policy changes with uploads because S3 checks and creates objects in separate requests. Leave the minimum empty to rely on bucket rules without verifying their duration at upload.
- For uploads with explicit Object Lock, verify each immutable version returned at creation. Fail the write if a lost response leaves a commit uncertain. Keep the original destination and latest verified deadline per file. Without a minimum, leave protection to the bucket and defer inspection until removal.
- Check ownership before removing replaceable probes. A service that cannot safely remove them can leave a test file behind.
- Cover single objects, multipart uploads, manifests, secondary destinations, WAL, instance archives and the connection check.
- Out of scope are enabling versioning or Object Lock on a bucket, setting bucket policy, overriding observed defaults, changing existing versions, restoring by version ID and deciding when backups leave the catalog.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` covers S3 settings, uploads with explicit Object Lock, effective protection and connection checks.

## Impact

Build on `delete-s3-object-versions`. Ship all three changes together. Permanent deletion needs original destination checks and uploads with explicit Object Lock need the catalog guards from `respect-backup-object-lock`. Existing storage settings default to no explicit lock. Enabling it requires a bucket without default retention, inspection rights and permission to set retention. Ordinary uploads incur no Object Lock checks. Inherited protection on those uploads may first become visible when deletion is attempted. This changes storage persistence, the public API, write receipts, seven interface dictionaries, storage forms, README translations and the website summary. Follow `backend/AGENTS.md`, `frontend/AGENTS.md`, `assets/readme/AGENTS.md` and `website/AGENTS.md`.
