# Proposal

## Why

Desktop needs a local database without asking users to install or operate a server.

## What Changes

- Start, reuse and stop the packaged PostgreSQL 17 cluster on Linux. Let PostgreSQL perform ordinary crash recovery.
- Apply after `desktop-03-profile`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `runtime-configuration` — Ownership and lifetime of the local database process.

## Impact

Linux process supervision and shared integration fixture. Follow root `AGENTS.md`.

Size rationale: Reuse the profile checks and one cluster for restart tests. A successful restart cannot establish safe shutdown, refusal of a second writer or password file cleanup after cancellation.

Budget 240 implementation + 110 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- Running SQL in Electron, startup log analysis and emergency reset (step 09), config editing, saved cluster identities.
