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

Part 03.04 uses the parser from s3-03-03-endpoint-paths. Follow backend/AGENTS.md. Estimate 270 handwritten lines including tests and upgrade guidance.

**Out of scope**

- Response changes, new credential rules, cleanup changes and automatic repair.
- Form guidance follows in 03.05 and upgrade authentication in 03.06.
