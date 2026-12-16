# Design

## Context

backend/internal/lib/config/desktop.go:42 selects local app data. backend/internal/lib/privatefiles/access_windows.go:16,53 defines account-only storage. docs/architecture.md:546 requires installation-relative resources.

## Goals / Non-Goals

Adapt the OS boundary only. Share window, lifecycle and recovery decisions.

## Decisions

Require a fully qualified local data path, owner-only permissions and no redirected private storage. Reject nonlocal and incomplete roots before filesystem changes. Inspect existing permissions before any operation that could rewrite them. Reuse compatible OS primitives, with a small Windows adapter for unsupported operations. Support Unicode without depending on 8.3 names. Check the actual server process and preserve lock ownership through backend drain and WAL reset. A separate launcher would duplicate all recovery decisions.

## Risks / Trade-offs

Cross-compilation cannot prove file sharing or ACL behavior → mark native Windows checks pending until separately authorized. Verify contents and host regressions on Linux x64.
