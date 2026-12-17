# Design

## Context

backend/cmd/databasus/main.go:64,96 starts the server. backend/internal/app/server.go:64 binds it and backend/internal/engines/clienttools/checker.go:65 caches probes.

## Goals / Non-Goals

Keep invocation in cmd and lifecycle wiring in internal/app under docs/architecture.md:55 and backend/AGENTS.md.

## Decisions

Use internal launch mode plus a live control pipe. Send the ready address or a safe stage error separately from logs. EOF initiates bounded draining even during startup. Preserve profile exclusion through drain, including after launcher death. Prefer inheriting the existing lock on Linux. Reuse Go client checks before database access and cached results for health. HTTP polling could accept a competitor.

## Risks / Trade-offs

The local account can imitate this convention → document that it prevents accidental standalone launches. Adapt Go process fixtures to play the launcher. Keep Docker and console dispatch independent.
