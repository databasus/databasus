# Proposal

## Why

Databasus checks a physical PostgreSQL backup by restoring it in a disposable container on the verification agent's machine. Today the container keeps the downloaded TAR, its compressed contents, the unpacked backups and a second, assembled database through recovery. Even a single full backup (FULL) gets copied again.

Before assigning work, the server reserves space for all those copies. In the example below, an idle agent configured for 24 GiB never receives the job. Reducing temporary storage on the agent alone would leave the job in the queue.

## What Changes

- Accept an optional staged restore capability. Estimate the largest simultaneous use only for agents that declare it alongside physical support. Keep the existing estimate for other physical agents and preserve shared allocation.
- For example, a 4,000 MiB FULL representing 10,000 MiB of data, a 500 MiB incremental and 300 MiB of archived WAL can require an estimated 23,134 MiB instead of 34,482 MiB under the segment assumptions in the spec. The 24 GiB agent now qualifies. These are forecasts. Growth, compression and changes between assignment and download can affect actual usage. Keep the running disk limit.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `physical-backup-verification` covers the agent capability and physical disk estimates. The shared allocation rule in `backup-verification` stays unchanged.

## Impact

Change baseline: 3e2ef6aa35ec5c374d4a367b7664e1540487fe50

Owned paths:
- backend/api/agent.yaml
- backend/internal/lib/agentclient/client.gen.go
- backend/internal/modules/backups/internal/physical/chains/restore_set_estimate_service.go
- backend/internal/modules/backups/physicalapitests/restoring/restore_set_estimate_linux_test.go
- backend/internal/modules/verification/internal/agentapi/api.gen.go
- backend/internal/modules/verification/internal/agentapi/handler.go
- backend/internal/modules/verification/internal/verifications/claim_request.go
- backend/internal/modules/verification/internal/verifications/claim_service.go
- backend/internal/modules/verification/internal/verifications/physical_method.go
- backend/internal/modules/verification/internal/verifications/physical_restore_plan.go
- backend/internal/modules/verification/internal/verifications/physical_restore_plan_linux_test.go
- backend/internal/modules/verification/internal/verifications/verification_method.go
- backend/internal/modules/verification/physical_claim_linux_test.go
- docs/glossary.md

Part 01 needs no earlier changes to build or test. Regenerate the agent bindings with `mise run generate-api`. Apply the root and backend rules to the claim API, restore catalog, planner, tests and glossary. The catalog supplies chain composition without a database migration. The optional capability keeps existing agents compatible. Part 03 enables it after verifying the file lifetimes.

Estimate 136 handwritten additions across the server, contract, tests and glossary. Generated bindings are excluded. Agent behavior, manual recovery, host free space and storage formats stay outside this part.
