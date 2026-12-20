# Design

## Context

At `2ad620ea`, `desktop/src/main.cjs:17` claims the window and `desktop/src/backend.js:14` starts the managed HTTP service. `backend/cmd/databasus/main.go:43` already validates commands and reserves launcher readiness for server startup.

## Goals / Non-Goals

Keep account policy in Go. Follow root and `backend/AGENTS.md` and [Configuration](../../../docs/architecture.md#configuration) for ownership, service lifetime and private settings.

## Decisions

- Route account flags and help before window handling. Preserve ordinary Electron switches and relaunch. Add a private validation invocation of the bundled backend. Run the same `parseOptions` and `selectCommand` in `backend/cmd/databasus/main.go:41-55`. Return help and argument errors immediately. Only a selected account command returns its absolute profile path from `backend/internal/lib/config/desktop.go:22` on a private output stream. Stop before loading settings or initializing the application.
- Read the validated profile's existing private settings without preparing directories, locking the profile or selecting ports. Reuse `desktop/src/postgres-owner.js:10` for PostgreSQL and the platform process and listener checks for the bundled backend. Match the user, executable, profile working directory and loopback port (`desktop/src/backend.js:14`). A surviving PostgreSQL process alone cannot establish that Desktop is running. Avoid network probes, which could reach another listener.
- If Desktop is stopped, print “Start Databasus Desktop and retry the command.” and exit nonzero. Otherwise run the existing console command once with the same arguments, working directory and Desktop environment, omitting the validation prefix and server launch marker. Refuse to dispatch unless both ownership checks pass. Once dispatched, forward the console process’s actual output and exit status even if either service exits. Never restart services or retry the command.

## Risks / Trade-offs

Desktop must be running, even for scripts. No sign-in is needed. The console process can commit a password change independently of the HTTP service (`backend/internal/modules/users/internal/accounts/console_service.go:127`). Inferring failure from the window closing could misreport a successful reset. Keep secrets out of diagnostics and window events. Explain shell history exposure in the command guide.
