# Proposal

## Why

Invalid S3 addresses can be saved before a connection fails. A malformed region can also change the AWS address.

## What Changes

- **BREAKING** Reject invalid endpoints and derived AWS addresses before persistence or contact. Previously accepted invalid settings stop working until edited. Saved values remain visible.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Validate S3 addresses consistently.

## Impact

Change baseline: 5c9427b72a4094affe269cbeb10f4d18f51135b1

Owned paths:
- backend/api/openapi.yaml
- backend/internal/lib/apiclient/client.gen.go
- backend/internal/modules/storages/internal/httpapi/api.gen.go
- backend/internal/modules/storages/internal/providers/s3/bucket.go
- backend/internal/modules/storages/internal/providers/s3/bucket_test.go
- backend/internal/modules/storages/internal/providers/s3/destination.go
- backend/internal/modules/storages/internal/providers/s3/provider.go
- backend/internal/modules/storages/internal/providers/s3/region.go
- backend/internal/modules/storages/s3_cleanup_fixture_test.go
- backend/internal/modules/storages/s3_compliance_test.go
- backend/internal/modules/storages/s3_endpoint_test.go
- docs/architecture.md
- frontend/src/shared/api/schema.gen.ts

Part 03.04 uses the parser from s3-03-03-endpoint-paths. Follow backend/AGENTS.md. Estimate 330 handwritten lines including tests and upgrade guidance.

Size rationale: Reuse the existing cleanup and credential tests. Limit update and draft checks to representative failures. The remaining cases cover both draft validation paths, distinguish discovery from regional requests and check that saved probes fail without disclosing addresses.

**Out of scope**

- Response changes, new credential rules, cleanup changes and automatic repair.
- Form guidance follows in 03.05 and upgrade authentication in 03.06.
