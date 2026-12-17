# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Windows paths, private files and profile selection | test:profile and Go settings tests | The two processes must agree on one protected directory |
| Process ownership, locking and bundled dependencies | test:package, test:postgres, test:backend and test:window | A wrong native asset or lock lifetime can prevent startup or allow a second writer |
| Windows guide and prerequisites | cross-build and installation instructions | Packaging must include all dependencies without a host installation |

On Linux x64 run the Windows cross-build and `pnpm --dir desktop test:package`. Repeat test:profile, test:postgres, test:backend and test:window on Linux x64. Keep native Windows results separate. When authorized, run the shared window journey from a relocated installation with spaces and Unicode under an ordinary Windows x64 account without short names. Check surviving process reuse and reopening the same workspace after Quit. Compare the installation tree before and after, then verify file release.

In the native profile journey supply a relative, drive-less or remote root, a shared directory and a junction. Require refusal before secrets and identical destination contents and ACLs, including junction targets. Repeat the step 05 held backend drain and step 09 held reset checks. A competing launch must fail without changes until the operation finishes, then regain access.

## Not selected

Native Windows execution requires separate permission. Linux checks cannot establish Windows ACL or handle behavior. No arm64 execution or engine changes.

## Selection

```tests
backend ./internal/lib/config -run '^TestDesktopSettings$'
```
