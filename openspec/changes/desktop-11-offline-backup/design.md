# Design

## Context

backend/cmd/databasus/desktop_backups_test.go:24 covers engine round trips. docs/testing.md:20 calls for a distinct observable outcome.

## Goals / Non-Goals

Prove the installed launcher keeps working with the window hidden. Keep the engine matrix in its existing suites.

## Decisions

Run one scheduled encrypted backup against a pre-provisioned disposable PostgreSQL endpoint. Check the connected version and distinct restored rows. Share the window fixture. Starting Docker from the offline account would invalidate the check. Keep manual backup and other engine checks in the existing Go suites.

## Risks / Trade-offs

One major cannot establish cross-version compatibility → use PostgreSQL 17 as a packaging smoke check only. No engine behavior changes.
