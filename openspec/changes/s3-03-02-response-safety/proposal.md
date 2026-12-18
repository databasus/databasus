# Proposal

## Why

An S3 refusal can echo a signed URL. A misleading successful response can hide protection. Address both before enabling new endpoint paths.

## What Changes

- Keep sensitive provider text out of diagnostics and require consistent evidence before skipping protection checks.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Safe S3 failures and protection evidence.

## Impact

Part 03.02 uses the AWS client from 03.01. Follow backend/AGENTS.md. Estimate 65 provider and 215 test lines. Reuse root fixtures for reads, multipart completion, deletion and copy delivery.

**Out of scope**

- Endpoint syntax, custom signing, new retry policy, new provider exceptions and UI.
