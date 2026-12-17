# Design

## Context

scripts/dependencies/desktop.py:20 pins the server. scripts/desktop/inventory.py:61 checks executables. docs/architecture.md:44 defines the movable bundle.

## Goals / Non-Goals

Extend the internal kit without changing the engine registry.

## Decisions

Use the same pinned PostgreSQL 17 distribution for pg_controldata and pg_resetwal. Share the server inventory across extractors. Filter archive extras and validate the entire output, including notices. A second source would duplicate an existing version pin.

## Risks / Trade-offs

An extra utility can bypass a directory filter → allow only the matching reset program in the internal server directory. During relocation run version probes only for these two tools.
