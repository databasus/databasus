# Design

## Context

At `2ad620ea`, `backend/cmd/databasus/main.go:208` calls through `backend/internal/app/lifecycle.go:51` and `backend/internal/modules/instancebackups/module.go:92`. The console function in `backend/internal/modules/instancebackups/internal/recovery/startup.go:123` prepares the directory, reads the journal and checks publication and key identity.

## Goals / Non-Goals

Remove that entire call chain. Preserve the server boundary in [Recovery](../../../docs/architecture.md#recovery) and module ownership under `backend/AGENTS.md`.

## Decisions

- Let both installation modes proceed directly to normal application initialization after validation. Keeping a key-only comparison would still require reading the journal. Ordinary key access and migration remain in `backend/internal/app/app.go:119`.
- Delete the refusal matrix at `backend/cmd/databasus/binary_test.go:69`, the console-only lifecycle case and only the console parts of the mixed Desktop and publisher tests. A replacement test for commands during recovery would promise behavior outside the supported workflow.
- Retain the server's unfinished-publication error and key comparison. Server startup resumes recovery and checks the published key at `startup.go:107`, and configured recovery still uses the error at `startup.go:348`.

## Risks / Trade-offs

Running a command during replacement could update the database about to be discarded or use the wrong key. Document that operators must finish recovery first, including after a crash. A missing key follows ordinary initialization rules.

## Migration Plan

Remove reliance on console recovery diagnostics. Start the server to resolve interrupted recovery. No data conversion is required.
