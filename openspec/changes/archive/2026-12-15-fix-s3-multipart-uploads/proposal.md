# Proposal

## Why

In [issue #966](https://github.com/databasus/databasus/issues/966), Test connection succeeded with `GLACIER_IR`, but AWS S3 rejected each large backup copy after receiving its parts. Databasus repeated the storage class when completing the upload, a request the small connection test never sent.

## What Changes

- Send the selected class when creating an object, including when starting a multipart upload. Omit it from part and completion requests. Preserve the bucket default when no class is set.
- Reproduce the failure in a regression test that rejects a class on completion and verifies a real multipart file through MinIO. Check the exact `GLACIER_IR` value separately against a controlled endpoint.
- Test saved and unsaved S3 settings with both an ordinary write and a small multipart upload, even with no explicit class. Report success only after verifying both files. Stop on the first failure. Send both probe writes once, even without explicit protection.
- Identify the failed multipart stage and show translated guidance with a separate safe provider diagnostic on both screens. Keep the existing protection failure code.
- Explain that up to two test files may remain. Keep a single confirmation for both writes with explicit Object Lock and verify each file independently.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` covers the storage class on S3 requests, the two checks required for connection success, protection of both files and the warning before testing.

## Impact

The S3 provider, its test proxy, storage API tests, both uses of the shared test action, all seven interface dictionaries and the S3 cleanup guide are affected. Follow `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.

An endpoint that accepts simple writes but refuses multipart uploads will now fail the connection test. Testing can incur extra requests and retention charges. Add an optional `multipartStage` to the existing `StorageTestResult` response for both operations and regenerate the API types. Requests, status codes, credentials, saved settings, dependencies and backup formats stay unchanged.

### Out of scope

- Changing backup part sizes, retry schedules, copy scheduling or restoration.
- Changing bucket policies, adding lifecycle rules, bypassing retention or sweeping old test files.
- Changing other providers, adding a separate test mode or requiring an AWS account for local tests.
