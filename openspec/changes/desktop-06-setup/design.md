# Design

## Context

backend/internal/app/app.go:68,82,119 opens the database, migrates and loads the key. backend/internal/app/lifecycle.go:20 resolves recovery. backend/internal/engines/postgresql/internaldb/staging_database.go:125 executes maintenance statements.

## Goals / Non-Goals

Keep process control in Electron and application setup in Go under backend/AGENTS.md and docs/architecture.md:55.

## Decisions

Write an initializing marker before the first settings write. Pass an explicit first-launch mode only on that invocation. After client checks Go requires the marker and no existing recovery journal. Create the fixed databasus database once using the maintenance connection, never the staging drop path. This avoids another SQL driver. Clear the marker only after successful setup. On reopen resolve accepted recovery first, then verify recorded migrations and the owner-only, unlinked master key before migration. Keep that validated key in memory for the application. The create-on-missing path in backend/internal/app/app.go:411–417 is unsafe on reopen. Only authorized first setup may create a Desktop master key.

## Risks / Trade-offs

An interruption can strand a new profile → retain it and explain starting fresh. A marker alone never authorizes creation. Adapt the fixture that precreates databasus (backend/internal/lib/testcontainers/postgres.go:158).
