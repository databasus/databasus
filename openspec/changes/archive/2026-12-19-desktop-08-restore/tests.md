# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Packaged window test | `test:window` | Both scenarios must start and close Electron cleanly with isolated profiles. |

Run the [Desktop window suite](../../../docs/testing.md#what-runs-separately) on Linux x64. In a disposable profile, export the master key and download the first automatic Databasus backup, then confirm the workspace rename. Keep the key out of logs and assertions.

Upload the archive and supply the key in the recovery form. Confirm replacement once. Wait for sign-in in the same window without relaunching Desktop. Sign in with the account from the backup and verify that the workspace shows its original name.

## Not selected

Desktop tests run separately because the repository runner has no Desktop selector. No production code or runner-selected tests change.

## Selection

```tests
none
```
