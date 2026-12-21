# Test plan

## Impact

- Run the [installed journey](specs/desktop-package-e2e/spec.md) on Debian 12 x64. Check encryption on the completed copy, compare both restores with the original snapshot and compare the re-exported key privately after reinstall.
- Shared actions can break native hidden-window backup and same-window recovery. Exercise both the default build and a versioned build supplied through `DATABASUS_DESKTOP_APP`.

## Verification

`mise run test-change 02-verify-desktop-recovery` passed on Linux x64 with the supplied versioned build. Parts 01 and 03 also passed with local preparation.

## Not selected

No browser UI, engine implementation or HTTP contract changes.

## Selection

```tests
suite desktop
suite desktop-e2e-debian-12
```
