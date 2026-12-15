# Design

## Context

See [the proposal](proposal.md) and [storage requirements](specs/storages/spec.md). Paths below for the S3 provider are relative to `backend/internal/modules/storages/internal/providers/s3/`.

- `bucket.go:44-51,105-160,245-271` sends 25 bytes for Test connection. Only streams larger than 16 MiB enter the backup multipart path.
- `bucket.go:445-455,497-505,605-609` passes the same class to initiation and completion. The pinned client (`backend/go.mod:25`) forwards the low-level [Core options](https://github.com/minio/minio-go/blob/v7.4.1/core.go#L123-L129) and [builds headers from them](https://github.com/minio/minio-go/blob/v7.4.1/api-put-object-multipart.go#L418-L435).
- `storage_class_test.go:36-41` saves seven bytes. `../providertest/s3_class_proxy.go:30-34` observes PUT and initiation but misses completion.
- Both actions reach the same provider after authorization and settings checks (`backend/internal/modules/storages/internal/storage/connection_test_service.go:59-101`). The protection and ownership checks live in `object_lock.go:31-89` and `bucket.go:288-320`.

## Goals / Non-Goals

Keep request construction in the S3 provider under [Providers](../../../docs/architecture.md#providers) and the Engines and providers rule in `backend/AGENTS.md`. A probe has no backup write receipt or catalog entry. Preserve the [stored file](../../../docs/architecture.md#stored-files) rules for actual backups. Keep test approval in the existing editor under [Editors and resource pages](../../../docs/architecture.md#editors-and-resource-pages) and follow the design and localization rules in `frontend/AGENTS.md`. No new HTTP operation, storage setting or background job is needed.

## Decisions

### Share the requests that can diverge

Use the creation options for [PutObject](https://docs.aws.amazon.com/AmazonS3/latest/API/API_PutObject.html) (including manifests) and [CreateMultipartUpload](https://docs.aws.amazon.com/AmazonS3/latest/API/API_CreateMultipartUpload.html). Share the low-level initiation, checksummed part, [completion](https://docs.aws.amazon.com/AmazonS3/latest/API/API_CompleteMultipartUpload.html) and abort operations between the backup and the probe. Complete with empty `minio.PutObjectOptions{}` and return the resulting version. Keep creation metadata and retention at initiation, carry the requested deadline separately to verification, and keep the existing backup retry policy outside those operations. Stripping the class globally loses the customer's selection. A separate probe implementation could pass while backups still fail.

### Exercise one small part

Use the existing test content for both writes. A single part is also the last part, which [S3 exempts from the minimum size](https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html). Explicit multipart initiation reaches completion without a large transfer. Passing a small stream to the ordinary save entry point would bypass multipart, and forcing the whole chunked writer would create a manifest and another potentially protected object.

```text
authorized settings
  --> PutObject A --> verify A --> safe cleanup A
  --> initiate B --> upload one part --> complete B
  --> verify B --> safe cleanup B --> success
```

Run sequentially with the current 10-second test deadline (`bucket.go:42,245-247`). Stop at the first failure except for a refused or unsafe removal. Use the existing single-attempt client option (`bucket.go:630-660`, max attempts 1) for **both** probes regardless of the requested minimum. The default unprotected client (`object_lock.go:90-95`) can retry a committed PUT after losing its response, leaving extra versions under bucket retention. Bypass the backup retry loop for both probes and preserve disabled frontend mutation retries (`frontend/src/shared/api/createQueryClient.ts:18`). After an ambiguous ordinary PUT, stop without reading, removing or starting multipart. Test with a proxy that drops the successful response from a versioned MinIO bucket with default retention. Assert one PUT and one stored version. Preserve the ordinary probe's existing errors. Report multipart failures with their stage and the provider diagnostic through the existing failed result. Keep lock verification errors on the existing failure code. Never include request headers or credentials in diagnostics.

### Treat each write as a separate ownership and protection decision

Generate a fresh key under the configured `databasus-connection-test-` prefix and a separate ownership token per file. Attach the second token at initiation. Run the existing pre-creation protection check again immediately before initiation, then verify the exact returned version, required retention, bytes and any required ownership metadata for each file. Reusing the first version or checking only the latest object could validate another writer's data. Without explicit protection, do not inspect retention.

Attempt removal of a verified immutable version only by its ID. For missing or literal null IDs retain the existing checks and skip removal unless it can be conditioned on the verified object. The replaceable-probe requirement in `storages` limits when removal is safe under `storage-file-cleanup`. Never delete by an unguarded key or remove another version. A denied removal alone leaves the result unchanged.

On error before confirmed completion with a known upload ID, attempt abort using only that key and ID with a short independent timeout, including after the test deadline. Preserve the primary error. A lost completion response may already have created a protected file. Replaying the write or sweeping by prefix would risk extra versions or unrelated files. After confirmed completion, a verification failure cannot be repaired by aborting.

### Return a stage without parsing diagnostics

Both operations use `StorageTestResult` (`backend/api/openapi.yaml:6417-6431`, `backend/internal/modules/storages/internal/httpapi/connection_test_handler.go:58-69`). Follow [HTTP API](../../../docs/architecture.md#http-api). Add one optional response field, `multipartStage`, with `INITIATE` (including preflight), `UPLOAD_PART`, `COMPLETE` and `READ_BACK` (including retention and ownership verification). Omit it on success and failures outside the second probe. Generate the server, clients and types. Keep HTTP 200 and `isConnected=false` for provider failures. A new endpoint could split a single approval across settings revisions. Parsing the existing English error would tie the UI to provider text.

Carry a typed stage from the provider through `internal/storage/test_result.go:16-28` to the response. Preserve error identity for protection checks. Keep `failureCode=OBJECT_LOCK_VERIFICATION_FAILED` when requested protection cannot be established. A service refusal unrelated to protection such as an invalid class keeps the ordinary failure outcome. In `error` preserve the safe provider diagnostic, such as its error code and message. Redact secrets before returning diagnostics. Exclude headers, URLs with signatures and raw request or response dumps. If unsafe, use the safe provider code or a bounded reason such as a timeout or mismatched content. Apply the same exclusions to logs, including wrapped errors.

The saved page (`frontend/src/pages/storages/ui/StorageComponent.tsx:127-136,314-321`) and draft (`frontend/src/features/edit-storage/model/useStorageDraft.ts:135-141`, `ui/edit/EditStorageComponent.tsx:101-107` in that feature) currently use an unreachable-storage message for connection failures. Keep the generated stage and diagnostic in state. Render the protection guidance first when its code is present. Otherwise choose a localized message by stage, leaving the ordinary error path unchanged when the stage is absent. Render technical details separately as literal text. Never interpret diagnostics as markup, translation keys or instructions.

### Test class fidelity separately from MinIO support

Keep the strict proxy and a real MinIO round trip with `STANDARD`. Also use a controlled S3 HTTP endpoint that accepts `GLACIER_IR`, validates it on every initiation and the manifest PUT, rejects any class on parts or completion, and serves the completed bytes and manifest for readback. Record the original wire values. Substituting `STANDARD` would pass a test that only checks that a header exists. Exercise both probe creation requests with the exact class too.

### Keep one test action

Use the shared control at `frontend/src/features/edit-storage/ui/TestStorageButton.tsx:24-65`. A second action could let users approve settings after only one method worked. Preserve one confirmation bound to the displayed settings, stale revision handling, and one result. Update the existing keys in all seven dictionaries. Retain the bucket and days placeholders and translate at render time.

## Screens

Only the test areas change. The examples show the existing order at `frontend/src/pages/storages/ui/StorageComponent.tsx:431-487` and `frontend/src/features/edit-storage/ui/edit/EditStorageComponent.tsx:269-306`. Brackets mark actions. The primary action in both areas is Test connection.

```text
Saved S3 storage
  Storage settings
  The bucket may keep up to two test files.
  You may need to remove them after protection ends.
  [Test connection]  [Transfer]  [Remove]

New or edited S3 storage
  Storage settings
  The bucket may keep up to two test files.
  You may need to remove them after protection ends.
  [Test connection]  [Cancel]
  After both checks succeed: [Save]  [Cancel]
```

Keep existing conditional controls, protection hints and inline errors. Show one dialog only when a minimum is set. The primary action creates the protected test files.

```text
+------------------------------------------------------+
| Create two protected test files in {{bucket}}?   [x] |
| endpoint or region / bucket / prefix                 |
| Minimum deletion protection in days: {{days}}        |
| Even administrators cannot delete these files until  |
| protection ends. Cancelling edits will leave them    |
| in the bucket.                                       |
|              [Cancel]  [Create protected test files] |
+------------------------------------------------------+
```

Keep the destination literal, allow wrapping at 320 CSS pixels and preserve keyboard focus and pending states. Cancellation sends nothing. Editing the settings invalidates confirmation and any prior success.

### Multipart failure in the saved view and editor

The examples show a completion failure. Display the alert near the test action in each view. Test connection remains the primary action. Keep the settings, withhold Save in the editor and clear stale feedback on a fresh test. The diagnostic below is an example of provider data.

```text
Saved S3 storage
  Storage settings
  The storage could not finish the second upload.
  Ask your storage administrator to check that the bucket
  allows multipart uploads.
  Technical details
  InvalidArgument: The specified header is not valid in this context
  The bucket may keep up to two test files.
  You may need to remove them after protection ends.
  [Test connection]  [Transfer]  [Remove]

New or edited S3 storage
  Storage settings
  The storage could not finish the second upload.
  Ask your storage administrator to check that the bucket
  allows multipart uploads.
  Technical details
  InvalidArgument: The specified header is not valid in this context
  The bucket may keep up to two test files.
  You may need to remove them after protection ends.
  [Test connection]  [Cancel]
```

Translate each complete message and the Technical details label in all seven dictionaries. The other stages use these messages in the same position.

- INITIATE — "The storage could not start the second upload. Ask your storage administrator to check that the bucket allows multipart uploads."
- UPLOAD_PART — "The storage could not receive part of the second file. Check the connection and permissions to upload parts."
- READ_BACK — "The second test file could not be verified. Ask your storage administrator to check read access and whether the file changed."

For a protection failure keep the existing lock alert and link in place of the stage message, with the safe diagnostic under Technical details. The phase remains available in the result. Long diagnostics wrap within the alert. Changing language updates guidance and leaves provider data literal.

## Risks / Trade-offs

- Extra requests or a provider that rejects a one-part upload → report the failure within a bounded check. Never claim that multiple parts, throughput or every backup size were tested. Cover a true multi-part file separately.
- Two retained objects or an unfinished upload after a network failure → disclose both files and attempt a targeted abort when possible.
- MinIO may accept headers AWS refuses → use a strict test proxy and assert requests as well as downloaded content. No cloud credentials are needed to reproduce the bug.

## Migration Plan

Ship backend and translations together. Existing settings and backups need no migration. Roll back both together if necessary. Rollback restores the original connection check and can reintroduce the completion failure. Existing protected files remain subject to bucket retention.
