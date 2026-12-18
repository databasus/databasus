# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Process ownership, cleanup and guide | test:postgres | A stopped or surviving server must preserve rows and credentials |
| Profile and ports | test:profile, TestDesktopSettings | A wrong port can select another service |

Prepare the bundled tools with `python3 scripts/desktop_tools.py`. Run `pnpm --dir desktop test:profile` for port selection, atomic publication and isolation from competing listeners. Reuse its listener check in `pnpm --dir desktop test:postgres` for one disposable cluster.

1. Run as an ordinary Linux user other than `postgres`. Verify IPv4 loopback only and JIT off. Connect as `postgres` with the generated password and verify rejection of a wrong password for that same role. Commit a row. Check refusal with a mismatched saved port and a visible PID file. Verify the original server still answers. Repeat with the PID file hidden, then restore it and reopen with the same process and port.
2. Verify the server exits and removes its PID file, occupy the saved port and reopen. Verify that the same private `postgres.log` retains earlier output and grows. Commit a second row.
3. Crash PostgreSQL with WAL intact. Wait for all cluster processes to exit and reopen without touching the directory or PID file.
4. Repeat the crash and wait. Remove any stale PID file, occupy the saved port and reopen.
5. Stop and move the cluster aside. Require refusal without `initdb`, new data or settings changes. Restore it and reopen.

After each successful reopen, verify JIT remains off and read all committed rows as `postgres` using the port and password from `desktop.json`. Check the published port against the running server and compare passwords without logging them. In steps 2 and 4 require a new port and zero connections to the competing listener.

In fresh profiles, fail each access check (profile directory, empty password file). Track writes without contents. Require no secret write, `initdb` launch or leftover file. At `initdb` handoff verify the actual `--pwfile` is private and directly inside the profile. Check removal after success, failure and cancellation.

With another installation’s server binary, refuse reuse and verify the original server still answers. With conflicting process evidence, require reopen and shutdown to preserve settings and leave the unrelated process alive without reuse or signals. Shutdown must report uncertainty and exit nonzero within its deadline.

Reuse step 1's missing-PID check with PostgreSQL on another port. Try the saved port free, then occupied by a competing listener. Each time, suspend PostgreSQL before hiding the file and restore it before resuming. Monitor writers throughout. Require refusal, unchanged settings, no second writer, no listener contact and all processes still alive.

For a manual Linux check, start the stopped cluster through a `postmaster` symlink and repeat the hidden PID check with a free saved port. Separately, leave the verified server running, occupy all remaining ports in 47300–47499 and reopen. Require a port error, unchanged settings and server exit.

## Not selected

Only the bundled internal PostgreSQL 17 is affected. No external engines or UI. Run the new package scripts separately on Linux x64.

## Selection

```tests
backend ./internal/lib/config -run '^TestDesktopSettings$'
```
