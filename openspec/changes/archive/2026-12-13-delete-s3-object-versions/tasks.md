# Tasks

## 1. Establish the deletion boundary

- [x] 1.1 Reproduce hidden versions with a versioned MinIO bucket in TestDeleteFile. Run `go -C backend test -count=1 -run TestDeleteFile ./internal/modules/storages/internal/providers/s3` and confirm only the new assertion on residual versions fails before the fix.
- [x] 1.2 Implement exact ownership checks and paginated version and multipart discovery. Cover malformed listings, missing or misleading manifests, neighboring keys and legacy metadata. In TestDeleteFile distinguish confirmed Neon and Garage compatibility from ambiguous endpoints. Include NoSuchKey and AccessDenied.
- [x] 1.3 Define versioning states, null versions and delete markers in docs/glossary.md. Verify restricted access and run `mise run backend:lint`.

## 2. Resume cleanup and keep hidden data hidden

- [x] 2.1 Persist cleanup progress and reject stale claims. Resume long listings across worker restarts with a limited request budget. Require a fresh whole-file protection check in the deletion attempt and keep the request pending across repeated timeouts. Cover invalid cursors, changed inventories, late holds and unverified protection on the last page. Verify whole-file deferral and eventual removal against MinIO.
- [x] 2.2 Abort owned uploads and remove data in bounded batches before markers. Verify hidden data stays hidden after partial failure. Cover null versions, suspended buckets, ambiguous results and versioning changes during ordinary deletion. Confirm final absence and preservation of neighboring objects.
- [x] 2.3 Exercise retries through the cleanup job, including pre-upgrade work, denied inspection, restored permissions, mixed batches and crashes after deletion. Verify sanitized errors, no bypass and no repeated deletes when complete version and upload listings confirm absence.

## 3. Separate interrupted writes and connection probes

- [x] 3.1 Attempt immediate cleanup after an interrupted write. In TestSaveFile cancel an active upload after one committed chunk and verify absence in MinIO. Exercise worker recovery after a failed abort with and without protection. Run TestWriteFile and TestNeonObjectStorageCycleOnContainer.
- [x] 3.2 Isolate concurrent connection probes under the configured prefix. Cover unversioned, suspended and versioned buckets, literal null IDs, missing IDs and refused removal. Check that verification and best-effort cleanup preserve unrelated objects. Run `mise run backend:lint`.
