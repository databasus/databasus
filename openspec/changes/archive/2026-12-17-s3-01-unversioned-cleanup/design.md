# Design

## Context

The single S3 provider uses batches for every destination (backend/internal/modules/storages/internal/providers/s3/file_deletion.go:284–362). In #987, Garage returned both an internal version and a marker ID for a successful batch. The worker subsequently needed an unsupported version scan. See [Garage deletion](https://github.com/deuxfleurs-org/garage/blob/main-v2/src/api/s3/delete.rs).

## Goals / Non-Goals

Keep the existing inventory, protection checks, destination binding and worker. Decide from fresh evidence per operation, with no persisted capability switch.

## Decisions

Use individual DELETE requests only after ordinary clearance. Sending a batch first can already strand a request. After shared discovery and protection checks, dispatch once by deletion mode. Keep batch result matching only for version-specific deletes. Use a single-attempt signed request through the existing transport and read marker and version headers. The public RemoveObject wrapper discards them (minio-go v7.4.1 api-remove.go:140–150). Reject redirects and ambiguous acknowledgements.

Reconfirm ordinary mode before each request. Persist the in-flight state before sending and clear it only after acknowledgement or definitive refusal. Retain prior acknowledgements. Stop on marker evidence or uncertainty and require version discovery. On interrupted passes rediscover remaining keys. Keep the final scan and versioning recheck. A failed version request never justifies switching to keys.

Keep resumable page data during discovery. Once cleared, keep the list in memory for this pass. Rewriting it before each key would serialize the entire inventory once per object (file_deletion.go:157–178,284–310 and internal/files/pending_deletion_repository.go:393–414).

For each ordinary DELETE persist only the destination, ordinary mode, prior deletion evidence and in-flight flags. Set the required completion and multipart flags together with the deleting flag (20261213142547_s3_cleanup_checkpoint.sql:59–81). Clear entries, cursors and recheck counters. Never send if persistence fails. A resumed in-flight record requires versions even with empty arrays. After acknowledgement or definitive refusal persist the reset state with prior success preserved. Never resume from an index into a stale listing.

In the shared S3Bucket fixture reproduce both IDs in one batch reply and a 501 version listing. Model later refusals as separate requests. A marker on the first key ends ordinary work immediately, even when the second key would be denied. A legacy acknowledgement plus definitive refusal without marker evidence permits fresh ordinary retry. An unresolved legacy marker still requires version discovery.

Keep existing Neon and Garage evidence rules (inventory.go:89–103). An unknown host with a valid empty versioning configuration needs no identification.

Follow the provider boundary and stored-file rules in docs/architecture.md:203–235,326–343 and backend/AGENTS.md.

## Risks / Trade-offs

Extra round trips cost time. Check the remaining attempt budget before starting another delete. Retain completed progress across short claims. Test cancellation and restart with a large inventory.

## Migration Plan

No schema change. Existing version requirements lack provenance (file_deletion.go:16–34). Resume ordinary work where safe. Document how to inspect pending work and reconcile it independently. Where history cannot be verified keep it pending. Existing explicit abandonment on storage removal is destructive and never automatic. Rollback retains checkpoints but restores batch incompatibility.
