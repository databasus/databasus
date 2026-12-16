# Proposal

## Why

Windows needs the same offline behavior and private data guarantees under an ordinary local account.

## What Changes

- Complete Windows x64 support for the shared launcher, including private storage, process checks and Unicode paths.
- Apply after `desktop-09-wal`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `runtime-configuration` — Windows profile access and service isolation.

## Impact

Windows adapters, native packaging and shared platform scenarios. Follow root `AGENTS.md`.

Budget 205 implementation + 75 test lines. Cap at 500 additions against the preceding step, including replacements, new files, build code, config and fixtures. Deletions are unlimited and give no credit. Exclude prose, generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- Separate Windows launcher, administrator privileges, installation services, Windows ARM.
