# Proposal

## Why

Operators who can set Object Lock on individual S3 uploads may lack permission to change the bucket defaults. They need a way to set a minimum retention period when Databasus uploads each backup. Without a retention date, anyone who obtains storage credentials with deletion rights can delete the backup.

## What Changes

- Offer an optional positive number of days for S3 Object Lock. Enabling it requests only COMPLIANCE. Explain the irreversible protection before saving.
- **BREAKING** When testing a saved S3 storage, clients must send the `probeRevision` they received with the settings on display. If the revision is missing or stale, Databasus rejects the test before writing a file. Requests for other providers stay unchanged.
- Apply protection at upload, confirm the provider enforced it, and preserve the actual protection of each copy, including locks inherited from the bucket.
- Cover single objects, multipart uploads, manifests, secondary destinations, WAL, instance archives and the connection check.
- Out of scope are enabling versioning or Object Lock on a bucket, setting bucket policy, requesting GOVERNANCE, changing existing versions, overriding locks and deciding when backups leave the catalog.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` covers S3 settings, protected writes, effective protection and connection checks.

## Impact

Build on `delete-s3-object-versions`. Ship all three changes together. Permanent deletion needs original destination checks and protected uploads need the catalog guards from `respect-backup-object-lock`. Existing storage settings default to no explicit lock. Enabling it requires retention permissions. This changes storage persistence, the public API, write receipts, seven interface dictionaries, storage forms, README translations and the website summary. Follow `backend/AGENTS.md`, `frontend/AGENTS.md`, `assets/readme/AGENTS.md` and `website/AGENTS.md`.
