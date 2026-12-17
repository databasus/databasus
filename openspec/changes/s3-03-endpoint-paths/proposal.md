# Proposal

## Why

The S3 client rejects a path in the endpoint before sending a request. Supabase Storage requires one.

## What Changes

- Support HTTPS base paths through the existing path-style S3 settings. Sign the actual destination for every operation.
- Consolidate endpoint parsing, client construction and signed requests inside the S3 provider.
- Guide editors through correcting invalid endpoints after a failed rename, test or save.
- Exercise the Supabase responses and an unrelated host in release tests.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Signed endpoint paths and response validation.

## Impact

Build on 01 and verify with 02 before 04. Document endpoint validation in the S3 settings contract without changing the request shape. Estimate 220 provider lines including moves, 210 test, 30 UI, 14 translation and 20 guide lines. Size rationale: reuse the SDK, signer and connection pools. Checking only uploads would miss a wrong signature during inspection or cleanup.

Follow root, `backend/AGENTS.md` and `frontend/AGENTS.md`. **BREAKING** S3 rejects user information, queries or fragments even on root URLs previously accepted. Where safe, finish pending cleanup before upgrading or correcting the URL. A changed checkpoint hash blocks retries indefinitely even if the normalized destination still matches. Follow the reconciliation steps in the design. Remove rejected components and resubmit credentials in the key fields. For gateway paths use HTTPS, path-style addressing and plain segments. No silent rewriting.

**Out of scope**

- Provider-specific routing, new credential types, new storage types and implementing the Supabase native API.
