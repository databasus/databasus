# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Archive extraction, checked-in server inputs, checksums and notices | suite scripts | Existing offline and vendor fixtures exercise wrong paths, unwanted utilities and a failed replacement |
| Relocation and guide | Native relocation on all three targets | The utility can depend on an unavailable library or load a system copy |

For each target compare `verify/manifest.json` byte for byte between the refreshed and offline builds of the same revision. In the existing relocation fixture reject a missing utility, a failed probe and a wrong major.

Follow the [relocation procedure](../../../scripts/desktop/README.md#relocation-check) on each target. Move the offline bundle and independent refresh reference to separate paths. Run `python3 <verify>/relocate.py <bundle>` on Linux x64 and arm64 and `python <verify>/relocate.py <bundle>` on Windows x64. Check loaded library paths, require `pg_resetwal --version` to report PostgreSQL 17 without resetting and verify the saved row survives restart. Keep verification pending until all three runs pass.

## Not selected

Docker and logical engine tests use unchanged programs. Native relocation runs separately from the script suite.

## Selection

```tests
suite scripts
```
