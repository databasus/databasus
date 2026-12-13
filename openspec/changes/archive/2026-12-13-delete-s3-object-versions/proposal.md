# Proposal

## Why

Deleting an S3 key can hide a backup while every version still consumes storage. Databasus then drops the only pending cleanup request.

## What Changes

- **BREAKING** Replace key-only removal on versioned and suspended buckets with permanent deletion of every version and delete marker belonging to the requested file. This removes the ability to recover those versions after cleanup. Existing credentials may need version listing, deletion and bucket inspection rights.
- Keep delete markers until a fresh scan confirms all data versions are gone. Keep uncertain results queued and resume long listings across retries. Verify protection for the whole file in the deletion attempt. If that check always times out, the file stays queued. Never bypass retention.
- Immediately attempt version-aware cleanup after a failed chunked write. Keep any remainder queued.
- Keep ordinary deletion on confirmed unversioned storage. Limit connection test cleanup to the probe each test wrote. Fail verification if a potentially versioned bucket omits the probe version ID.
- **BREAKING** The companion change `add-s3-compliance-lock` defines when probe verification requires version-specific reads and protection inspection. Existing credentials may need additional permissions.
- Out of scope are bucket configuration, protection settings, catalog retention decisions and scanning for historical files whose cleanup records are gone.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storage-file-cleanup` covers permanent S3 removal, proof of absence and the ownership boundary.

## Impact

First in implementation order only. Ship `delete-s3-object-versions`, `add-s3-compliance-lock` and `respect-backup-object-lock` together in one build. Do not deploy permanent deletion without the original destination checks and protection guards. It affects the S3 provider and its cleanup tests under the root rules and `backend/AGENTS.md`. Existing pending requests use the new behavior on upgrade. Persist resumable inventory progress within the storage module. No new public API or external dependency.
