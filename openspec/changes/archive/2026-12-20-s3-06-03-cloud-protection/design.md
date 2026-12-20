# Design

## Context

The [ordinary cycle](../2026-12-20-s3-06-02-cloud-cycles/design.md) proves successful deletion. The refusal cases need evidence of a lock and intact bytes. Follow backend/AGENTS.md and leave scheduling in the file store.

## Goals / Non-Goals

Separate protection failures from unrelated provider errors. Preserve the existing cleanup and restart contract.

## Decisions

### Verify protection separately

Use one small backup per protected prefix under `databasus_locked/<unique-run>/`. On Object Lock buckets, verify COMPLIANCE by version. Return a distinct sentinel from `s3/errors.go` only for a verified future deadline (`s3/version_protection.go:55–62`). Match it with `errors.Is` on both preflight and deletion. Intact bytes alone cannot distinguish retention from a permission failure.

For R2, save an ordinary file under the locked prefix with `ObjectLockDays` unset and `HasRequestedLock` false. Requesting S3 retention would force version inspection before deletion (`s3/inventory_scan.go:69–71`). Only the provider's [native refusal](https://developers.cloudflare.com/r2/buckets/bucket-locks/) on that key counts.

A one-day lock outlives CI. Reuse the worker and MinIO restart tests and the R2 HTTP fixture for partial deletion and resumption. The separate local restart check with R2 credentials verifies that cleanup stays pending.

After deletion is refused, read through the provider and fetch the exact listed version independently. Give each independent retention or content read two minutes through body consumption. Compare the bytes, reading at most one past the expected length. Report the key and lengths on a mismatch without printing the payload. A matching provider read alone cannot establish what was stored.

Register the two-minute run cleanup before writing. Disable removal only after lock classification, inventory and both readbacks pass. A failure leaves cleanup enabled unless history or ownership already blocked removal. Report the key if the provider refuses cleanup.

The gateway tests exercise the [06.01 retry policy](../2026-12-20-s3-06-01-cloud-compatibility/design.md#request-limits). Drop the first UpCloud location response, interrupt the next body and confirm both independent clients reuse the third response. For Supabase, send an otherwise valid ordinary listing for a version request. Count attempts only where retry limits apply.

## Risks / Trade-offs

The test deliberately leaves verified protected objects. Lifecycle rules and disposal after retention expires are outside the change.

## Migration Plan

Check the [bucket prerequisites](../2026-12-20-s3-06-cloud-checks/design.md#prepare-buckets-first) before writes. Require all four results in the final release workflow change.
