# Proposal

## Why

minio-go rejects base paths. Move existing S3 operations to AWS SDK for Go v2 before enabling gateways so the SDK signs the final URL once.

## What Changes

- Replace the production S3 client. Keep stored settings, HTTP responses, permissions, object formats, retries and cleanup guarantees unchanged.
- Keep MinIO and Garage as test servers and minio-go as an independent test reader.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This refactor preserves the storage contract.

## Impact

Behavior-preserving refactor: yes

Part 03.01 follows S3 02 and precedes 03.02 response safety. Follow backend/AGENTS.md and docs/how-to-upgrade-deps.md. Estimate 850 provider and 450 test and fixture additions across the shared client, transfers, probes and cleanup.

Size rationale: reuse storage orchestration, object layout, checkpoints and integration fixtures. The 15 production files importing minio-go share client and response types. Switching them together avoids two production clients and makes compatibility verifiable end to end.

**Out of scope**

- New endpoint syntax, validation, UI, cloud providers, changed error policy, data migration and a runtime SDK switch.
