# Test plan

## Impact

- The [installed journey](../02-verify-desktop-recovery/specs/desktop-package-e2e/spec.md) exposes missing dependencies, incorrect package identity and data loss.
- Check each build’s declared entry, version and installation type. Verify the UI and API on native Linux x64 and in the installed windows.
- Script tests cover build commands, tool bundles and rejection of a missing declared entry before launch.

## Verification

`mise run test-change 01-package-desktop-deb` passed on Linux x64. The versioned build and launcher checks passed for all targets. Only Linux x64 ran. The installed E2E built both packages. The standalone packaging command passed before simplification and was not repeated.

## Not selected

No other package format, database engine or browser application changes.

## Selection

```tests
suite desktop
suite desktop-e2e-debian-12
suite scripts
```
