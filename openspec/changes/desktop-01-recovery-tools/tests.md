# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Archive extraction, checked-in server inputs, checksums and notices | suite scripts | Existing offline and vendor fixtures exercise wrong paths, unwanted utilities and a failed replacement |
| Relocation and guide | Linux x64 relocation | An extra utility can depend on an unavailable library |

Use the existing target matrix for file selection. On Linux x64 copy the prepared bundle and independent verify directory to different temporary paths and run `python3 <verify>/relocate.py <bundle>`. Check each utility’s version without running a reset. Extend the existing relocation fixture with a failed probe and a wrong major, expecting rejection for either utility. Retain the successful restart with the row intact.

## Not selected

Docker and logical engine tests use unchanged programs. Do not execute arm64 or Windows binaries.

## Selection

```tests
suite scripts
```
