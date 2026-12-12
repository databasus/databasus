# Proposal

## Why

A PostgreSQL logical backup can contain a row-level security (RLS) policy that names a role absent from the disposable verification database. In a PostgreSQL 17 reproduction of the error in [#959](https://github.com/databasus/databasus/issues/959), the rows loaded but the policy failed to restore, producing an exit code that would fail verification.

## What Changes

- When the archive listing shows a row-level security policy or a separate instruction to enable row security, skip both kinds of entries and all object comments in the disposable restore. This applies to existing and new PostgreSQL logical backups. Archives without either kind of entry keep their comments.
- Keep checking the remaining schema and data. A missing role required by another object or by data can still fail verification.
- Document the limits of a successful check. For a filtered archive it says nothing about whether roles exist, policies restore or object comments can be applied.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-verification` limits the exclusion of RLS and comments to logical verification and preserves the existing rules for restore failures.

## Impact

Only the verification agent's logical restore behavior changes. The shared PostgreSQL command builder gains an explicit option to skip comments, disabled by default. The work includes builder and agent tests and a clarification in `docs/architecture.md`. The applicable rules are `AGENTS.md` and `backend/AGENTS.md`.

### Out of scope

- Changing backup credentials, source RLS checks, backup contents or stored metadata.
- Creating roles for policies, parsing SQL or treating missing-role errors as ignorable.
- Changing restores into user databases, physical verification or the server's verification decisions.
- Adding settings, user interface changes, API changes, migrations or dependencies.
