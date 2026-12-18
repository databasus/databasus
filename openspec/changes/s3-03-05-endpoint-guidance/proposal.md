# Proposal

## Why

Editors need to correct invalid S3 endpoints without sending pasted credentials or mistaking a hidden address for the AWS default.

## What Changes

- Retain field identifiers during API normalization. Validate drafts immediately and prevent unsafe tests and saves.
- Provide corrections for the form and saved views in seven languages.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Localized endpoint correction.

## Impact

Part 03.05 requires the generated response from s3-03-04-endpoint-validation. Follow frontend/AGENTS.md. Estimate 130 UI, 90 translation and 250 test lines. Part 03.06 applies the saved messages to the storage page.

Size rationale: reuse existing field controls and key notices. The draft and saved views each need coverage because only editors can correct settings.

**Out of scope**

- New provider choices, server changes or automatic URL repair.
