# Proposal

## Why

A saved address may be hidden after upgrading. Editors and viewers need different instructions.

## What Changes

- Explain rejected saved endpoints and prevent renames that would resubmit them. Verify saved authentication after upgrade.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Explain rejected saved endpoints and prevent renames that would resubmit them. Verify saved authentication after upgrade.

## Impact

Part 03.06 follows 03.05 and extends its storage adapter and translations with name-specific corrections. Follow frontend/AGENTS.md and backend/AGENTS.md. Estimate 410 lines including the upgrade fixture, narrow browser layouts and rename journeys.

Size rationale: reuse the previous release storage list and current revision for a single authentication check. Removing the upgrade fixture would leave previous-release credentials untested. The UI checks cover cancellation and role-specific guidance that the API cannot verify.

**Out of scope**

- New providers or authentication methods.
