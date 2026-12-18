# Proposal

## Why

Editors need to catch invalid addresses before submitting a draft.

## What Changes

- Validate drafts immediately and prevent unsafe tests and saves.
- Show field corrections in seven languages.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Localized endpoint correction.

## Impact

Part 03.05 requires the endpoint and region rules from s3-03-04-endpoint-validation. Follow frontend/AGENTS.md. Estimate 85 UI, 60 translation and 145 test lines.

**Out of scope**

- Changes to API error handling, new providers, server changes and automatic URL repair.
