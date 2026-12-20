# Design

## Context

`backend/cmd/databasus/main.go:99,141` checks clients before opening the database but detaches application creation from cancellation. `backend/internal/app/server.go:53,64,98` detaches module startup, binds HTTP and drains work.

## Goals / Non-Goals

Keep invocation in the command and service lifetime in the application per `docs/architecture.md:55` and `backend/AGENTS.md`. Leave Docker and console dispatch independent.

## Decisions

Require internal mode and a live control pipe before Desktop server database access. HTTP polling could reach another process. Report the bound address only after the application starts, or send a safe stage error with the affected tool or port. Keep these messages separate from logs. Reuse the Go checks and cached verdicts in `backend/internal/engines/clienttools/checker.go:65` to avoid probing twice.

Watch for EOF before client checks. Propagate cancellation through managed startup, including application creation and module startup. Suppress readiness on cancellation. Once serving, use the existing bounded drain so accepted work can finish. Bound both launcher waits and enforce the child's exit deadline even if the launcher dies.

On Linux pass the locked directory descriptor from `desktop/profile.js:62-69,105` to the backend until exit. A parent-only lock would let a second launcher enter during drain. On orderly shutdown wait for backend exit before returning from the operation that keeps PostgreSQL running.

## Risks / Trade-offs

The launch convention prevents accidental standalone startup. A local user can imitate it, so it cannot authenticate the parent.
