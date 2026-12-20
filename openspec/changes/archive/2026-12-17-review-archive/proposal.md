# Proposal

## Why

Sequence numbers help during development but obscure archive names. Discovering a collision after sync can leave the main specs changed.

## What Changes

- Start the numbered review series described in the root audit at `testing.md`. This member has no prerequisites.
- Check prerequisites and collisions before writing. Drop the series prefix at the destination, starting with this change.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `agent-workflow` — Safe archive and pack for numbered changes.

## Impact

Estimate 25 added lines across root AGENTS.md, the archive skill and glossary.

**Out of scope** — CLI changes, renaming existing archives or expanding commit consent.
