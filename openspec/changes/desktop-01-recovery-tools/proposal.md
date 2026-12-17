# Proposal

## Why

The offline kit lacks pg_resetwal for emergency recovery of the internal database.

## What Changes

- Ship pg_resetwal only with the matching PostgreSQL 17 server. Preserve the existing client inventory.
- Start from the committed tool builder. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `client-tool-bundles` — Allow the internal server's WAL reset utility.

## Impact

Desktop inputs, Python builder, notices and relocation checks. Follow root `AGENTS.md`.

Budget 125 implementation + 85 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- Running a reset, new database versions, Docker tools.

## Series

Start from the committed repository and implement one numbered change at a time. Each step builds on the previous result. No draft launcher or previous verification result is an input. Keep review policy and shared lint and format tasks separate.

| Step | Deliverable | Implementation | Tests |
|---|---|---:|---:|
| 01 | pg_resetwal in the offline kit | 125 | 85 |
| 02 | Verified application package | 190 | 50 |
| 03 | Private profile and port selection | 170 | 80 |
| 04 | Local PostgreSQL process | 240 | 110 |
| 05 | Managed backend and channel lifetime | 255 | 105 |
| 06 | First setup and safe reopen | 165 | 90 |
| 07 | Usable Linux window and tray | 265 | 155 |
| 08 | Databasus recovery on reopen | 65 | 105 |
| 09 | Automatic WAL recovery | 205 | 125 |
| 10 | Windows integration | 205 | 75 |
| 11 | Offline scheduled restore journey | 0 | 170 |

These are planning estimates, not quotas. Count additions including untracked source when reviewing each step. Extend the same disposable installation and packaged journeys as features land. Delete transitional fixtures when a real journey covers their distinct outcomes.

Run application journeys on Linux x64 only unless separately authorized. Step 01 requires native tool relocation checks on all three targets under the [upgrade guide](../../../docs/how-to-upgrade-deps.md#desktop-tool-bundles). Record any unavailable or unauthorized target as pending. Cross-builds cannot establish runtime support.
