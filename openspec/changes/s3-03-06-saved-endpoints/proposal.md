# Proposal

## Why

Stored values can survive an upgrade even if the new S3 client cannot authenticate with them.

## What Changes

- Verify a saved connection to a reachable S3 service after upgrading from the previous release.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Verify authentication for valid saved S3 endpoints under the new validation rules.

## Impact

Part 03.06 follows 03.05 and verifies 03.04 against the previous release. Follow backend/AGENTS.md. Estimate 130 handwritten lines in the upgrade suite.

**Out of scope**

- Storage UI, new providers, credential migration and automatic repair.
