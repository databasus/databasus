# Design

## Context

The builder shares Linux clients with Docker. Windows setup copies tools from the Desktop inputs.

## Goals / Non-Goals

Extend the internal kit without changing the engine registry.

## Decisions

Use pg_resetwal from the same PostgreSQL 17 server package to avoid a second version pin. The person or agent updating dependencies verifies fresh and cached downloads, compares releases across targets and stages the selected programs and libraries manually. The repository has no Desktop archive updater.

The builder and Windows installer share client copying and use the backend command list. The builder reads reviewed files from the checkout without opening vendor archives or package records. Run `mise run desktop:build` locally and in release CI. Recognize existing targets by their SQLite reader directory and roll back all replacements on failure.

## Risks / Trade-offs

The build cannot detect package conflicts, missing resources or incompatible binaries before use. Application startup checks required clients. PostgreSQL restart belongs to step 04. Desktop distribution awaits a separate change for licenses and notices.
