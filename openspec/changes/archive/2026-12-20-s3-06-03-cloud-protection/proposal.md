# Proposal

## Why

A failed delete can indicate either active protection or an unrelated failure. A successful write and read through the same provider can also hide a content transformation.

## What Changes

- Verify four protected writes and read the stored bytes independently, by immutable version where applicable.
- Clean up eligible leftovers on failure. Keep confirmed locks and report uncertain ones.
- Test access refusals, malformed inventory, transient reads, single-attempt cleanup and reuse of the UpCloud region.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `managed-object-storage-tests` requires verified protection and deferred cleanup.

## Impact

Follow AGENTS.md and backend/AGENTS.md. Part 06.03 requires the independent clients from 06.01 and the run lifecycle from 06.02. Allow 500 lines for protected runs and failure fixtures.

**Out of scope**

Release CI follows in 06.04. Cloud lifecycle configuration and automatic removal after lock expiry remain outside the series.

Size rationale: Reuse the production provider, run teardown, existing restart checks and local gateway fixture. Hosted services cannot reliably produce malformed listings, throttling or a lost first response on demand.

Change baseline: f0290b85fd8878331ded0e8be553f8f00b93cc13

Owned paths:
- backend/internal/modules/storages/internal/providers/object_storage_gateway_test.go
- backend/internal/modules/storages/internal/providers/object_storage_protection_test.go
- openspec/changes/s3-06-03-cloud-protection/.openspec.yaml
- openspec/changes/s3-06-03-cloud-protection/design.md
- openspec/changes/s3-06-03-cloud-protection/proposal.md
- openspec/changes/s3-06-03-cloud-protection/specs/managed-object-storage-tests/spec.md
- openspec/changes/s3-06-03-cloud-protection/tasks.md
- openspec/changes/s3-06-03-cloud-protection/tests.md
