# Proposal

## Why

Deleting an S3 key can hide a backup while every version still consumes storage. Databasus then drops the only pending cleanup request.

## What Changes

- **BREAKING** Replace key-only removal on versioned and suspended buckets with permanent deletion of every version and delete marker belonging to the requested file. This removes the ability to recover those versions after cleanup. Existing credentials may need version listing, deletion and bucket inspection rights.
- Confirm absence after cleanup, including interrupted writes. Keep uncertain results in the existing retry queue. Never bypass retention.
- **BREAKING** Keep ordinary deletion on confirmed unversioned storage. Connection checks can now require version-specific reads and protection inspection. Missing proof of the uploaded version fails verification. Denied removal after successful verification remains nonfatal.
- Out of scope are bucket configuration, protection settings, catalog retention decisions and scanning for historical files whose cleanup records are gone.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` covers permanent S3 removal, proof of absence and the ownership boundary.

## Impact

First in implementation order only. Ship `delete-s3-object-versions`, `add-s3-compliance-lock` and `respect-backup-object-lock` together in one build. Do not deploy permanent deletion without the original destination checks and protection guards. It affects the S3 provider, its cleanup tests and operator instructions under the root rules, `backend/AGENTS.md` and `assets/readme/AGENTS.md`. Existing pending requests use the new behavior on upgrade. Persist resumable inventory progress within the storage module. No new public API or external dependency.
