# Proposal

## Why

The S3 client rejects a path in the endpoint before sending a request. Supabase Storage requires one.

## What Changes

- Support HTTPS base paths through the existing path-style S3 settings. Sign the actual destination for every operation.
- Use the same gateway path for region discovery, transfers, inspection and cleanup.
- Guide editors through correcting invalid endpoints after a failed rename, test or save.
- **BREAKING** Reject credentials, queries and fragments even in previously accepted root URLs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Signed endpoint paths and response validation.

## Impact

Build on 01 and verify with 02 before 04. Keep the S3 settings shape. Estimate 135 provider, 245 test, 35 UI, 14 translation and 15 guide lines. Size rationale: keep client setup in place and extend existing checks. Both the independently verified signature and the upgrade journey matter because a working upload can still leave cleanup blocked.

Follow root, `backend/AGENTS.md` and `frontend/AGENTS.md`. Drain pending cleanup where safe before correcting URLs. Resubmit both keys after changing an endpoint. A mismatched checkpoint remains pending even with fresh keys. See [migration steps](design.md#migration-plan).

**Out of scope**

- Provider-specific routing, new credential types, new storage types and implementing the Supabase native API.
