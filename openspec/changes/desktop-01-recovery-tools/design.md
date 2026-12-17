# Design

## Context

scripts/dependencies/desktop.py:20 pins the server. scripts/desktop/inventory.py:61 checks executables. docs/architecture.md:44 defines the movable bundle.

## Goals / Non-Goals

Extend the internal kit without changing the engine registry.

## Decisions

Extract pg_resetwal from the pinned PostgreSQL 17 server distribution to avoid a second version pin. Share the server inventory across extractors. Filter archive extras and validate the entire output, including notices.

## Risks / Trade-offs

An extra utility can bypass a directory filter → allow pg_resetwal only in the internal server directory. During relocation run only `pg_resetwal --version` to avoid changing the cluster.
