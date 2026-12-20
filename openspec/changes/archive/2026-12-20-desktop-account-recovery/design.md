# Design

## Context

`desktop/build.js:18` packages the Go executable under `resources`. The [console contract](../../../specs/host-console-commands/spec.md#requirement-account-commands-use-the-selected-desktop-profile) already covers profile selection and account recovery.

## Goals / Non-Goals

Explain how to recover access with the existing CLI. Keep the launcher and the command contract unchanged.

## Decisions

Invoke the bundled binary directly. It validates arguments and runs console commands independently of the HTTP server (`backend/cmd/databasus/main.go:41-99`). An Electron wrapper would duplicate command routing and add a dependency on a running backend.

## Risks / Trade-offs

The CLI uses the chosen profile's database settings without checking which processes own the ports. Run it against a trusted profile after [installation recovery](../../../../docs/architecture.md#recovery) finishes. An unavailable database produces the existing connection error.
