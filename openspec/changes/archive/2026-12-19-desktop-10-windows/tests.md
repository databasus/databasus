# Test plan

## Impact

| Changed | Checks | Why |
|---|---|---|
| Profile and adapters | Profile, PostgreSQL and backend tests | Permissions, ownership and locks protect secrets and prevent a second writer |
| Layout, discovery and packaging | Desktop build and suite | Missing tests, child scripts or resources can go unnoticed |
| Electron | Window tests | Relaunching must focus the original window without starting another server |
| Architecture, testing and dependency guides | Build, version pins and commands below | Instructions must match both runners |

Inspect all three builds from task 1.2 for the manifest entry, complete `src/` tree and PostgreSQL 17 tools. Exclude tests, test dependencies and build scripts. Require Koffi and its binding only on Windows.

Run `pnpm --dir desktop test` on each host against a fresh matching package. Require discovery of profile, PostgreSQL, backend and window tests. Confirm shared and host cases run and foreign cases skip before setup. Missing package resources must fail the run.

On Linux x64 use the build from task 1.2. Provide Xvfb and the [Ubuntu AppArmor profile](../../../docs/testing.md#what-runs-separately) where required.

```sh
aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test
```

Retain Linux recovery, stalled startup, port conflict, signup, shutdown and persistence assertions. On Linux count successful `pg_resetwal` spawns via Node's `diagnostics_channel` and check the data-loss warning separately.

On both platforms, relaunch the package during startup and again after hiding the window. Require the original window to take focus when ready and the second launcher to exit successfully. Verify the original page still responds and remains the only window.

On Windows x64 place the same revision's package at `temp/desktop/win32-x64` on NTFS. Use pinned Node and pnpm in an ordinary user's interactive PowerShell session without Go. Install the frontend dependencies for the window tests.

```powershell
pnpm --dir frontend install --frozen-lockfile --ignore-scripts
pnpm --dir desktop install --frozen-lockfile --ignore-scripts
pnpm --dir desktop test
```

Record Windows results separately.

- Reject missing, empty, relative, drive-relative, drive-less and UNC roots before access. Separately reject a shared profile, a browser junction and a private profile with a valid `desktop.json` readable by others. Write no secrets. Preserve contents and ACLs including junction targets.
- Reuse the verified server. For a mismatched process under the same account and a live server with a missing PID file, require refusal. Verify the original process stays alive, settings remain byte-for-byte unchanged and no second writer starts.
- Reopen a committed row after normal shutdown. Remove a required WAL segment from the stopped cluster. Require startup failure before the backend callback, unchanged settings and zero resets throughout the Windows scenario.
- Hold signup in the backend test. Kill the launcher and confirm exit. Require refusal before the service callback runs and unchanged pending `desktop.json.tmp` bytes. Release the request, require HTTP 201 and verify the persisted account on reopen. Check the busy dialog visually when testing contention manually.
- Use Unicode paths with spaces for both installation and profile on standard NTFS settings. Check the adapter passes full executable and profile paths directly. Only the PostgreSQL share path for initialization can use a short name. Verify the binding loads and Quit releases files. Reopen the same workspace and confirm the installation stayed unchanged.

## Results

- Build inspection passed on all three targets. Only Windows shipped Koffi. Linux arm64 was build-only.
- Linux x64 passed 11 tests with AppArmor and Xvfb. Two Windows cases skipped. Forced recovery still ran exactly once for missing WAL.
- Native Windows x64 passed seven tests as an ordinary user. Six Linux cases skipped. The installation and profile paths contained spaces and `é`. All 1,127 installed files retained their paths and SHA-256 hashes. Missing WAL stopped startup with zero resets. The busy dialog appearance was not retested.
- A separate native experiment confirmed that normal recovery preserved a committed row after immediate shutdown. A directly spawned server inherited the lock. A separately started PostgreSQL under the same account could coexist with another profile. With its PID file hidden, the profile lock was available while the server was live. The process check rejected the competing launch before starting another writer.

## Not selected

Run Desktop tests directly. The backend journey covers unchanged Go settings and signup interruption. The Unicode journey uses the runner's default NTFS settings. It does not establish how bundled tools behave on volumes without 8.3 aliases. Only bundled PostgreSQL 17 is affected. Linux arm64 is build-only.

## Selection

```tests
none
```
