# Design

## Context

AGENTS.md:204–208 can expand a local repair to cover adjacent defects.

## Goals / Non-Goals

Keep necessary cleanup in scope. Leave unrelated repairs and larger redesigns for a separate decision.

## Decisions

Prioritize deletion and reuse. Extract shared behavior when callers become simpler. Remove duplicated procedures and conflicting advice while retaining links to their owners. Keep pack consent and merge rules at the root.

## Risks / Trade-offs

Shortening can hide an obligation. Preserve commands, anchors, security, module boundaries, mandatory code shape, worktree isolation and verification. Look for repetition above 250 root lines without forcing cuts.
