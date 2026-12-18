# Design

## Context

The client checks addresses before decryption (bucket.go:121–125), but settings validation only checks retention, bucket and keys (provider.go:68–95).

## Goals / Non-Goals

Reject invalid addresses consistently. Keep stored settings, response fields and credential reuse unchanged.

## Decisions

Follow backend/AGENTS.md and the storage provider boundary in docs/architecture.md. Share the endpoint check between provider validation and client construction. Checking only at submission would miss existing records. Preserve raw delimiter checks before normalization, including empty user information, query and fragment. Collect endpoint and missing key errors together.

When Endpoint is empty, validate Region before interpolation (destination.go:31–40). A custom endpoint supplies its own host, so the AWS label rule does not apply. Use s3.amazonaws.com for discovery with both fields empty. Derive the operational host from the validated region, including AWS redirect hints. Ignore the redirect URL to keep requests on AWS. Keep the existing destination identity and checkpoint hashes separate from discovery to avoid invalidating pending cleanup (deletion_checkpoint.go:31–58).

## Risks / Trade-offs

Workspace members can still see credentials embedded in old URLs (httpapi/s3_settings.go:28). Errors and logs must never echo them. A rename resubmits settings and can fail validation until the address is corrected.

## Migration Plan

Before upgrading, pause writes and let pending cleanup finish only for trusted addresses. Correct invalid settings in the existing form and rotate exposed credentials. A changed endpoint requires both keys. A mismatched checkpoint remains pending. Follow Stored files in docs/architecture.md to verify exact keys against live and retained backups before manual cleanup. Never rewrite a checkpoint or assume manual deletion releases the request.
