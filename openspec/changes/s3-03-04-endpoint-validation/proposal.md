# Proposal

## Why

Storage responses expose credentials embedded in old endpoints. An omitted address could also select AWS by mistake.

## What Changes

- **BREAKING** Reject any user information, query or fragment even in previously accepted root URLs. Hide rejected saved endpoints and unsafe regions used to derive AWS addresses from responses. Require explicit replacement with both keys before reuse, even for an identical URL. Block unsafe actions in the same UI release.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Safe endpoint validation and replacement.
- `secret-handling` — A rejected saved endpoint cannot supply credentials during correction. The API and editor depend on this exception.

## Impact

Part 03.04 requires the endpoint parser in s3-03-03-endpoint-paths. Add optional `Storage.hasInvalidS3Endpoint` and regenerate both clients. Estimate 310 backend and 180 frontend lines including tests, translations and migration guidance. Follow root, backend/AGENTS.md and frontend/AGENTS.md.

Size rationale: reuse the gateway from 03.03 for saved and draft checks. Reuse the rejection checks for edits and legacy correction. The restart cases need persisted checkpoints to distinguish blocked cleanup from a successful retry.

Drain pending cleanup before correction where safe. See [migration steps](design.md#migration-plan).

**Out of scope**

- Detailed input guidance and late rename responses follow in 03.05–03.06. Never rewrite a cleanup checkpoint.
