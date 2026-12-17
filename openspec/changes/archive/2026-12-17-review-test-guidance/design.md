# Design

## Context

The testing skill at lines 17, 25, 70–76 and 87 combines risk decisions with blanket instructions.

## Goals / Non-Goals

Follow root AGENTS.md. Keep test selection in docs/testing.md and writing rules in the testing skill.

## Decisions

Start with the nearest real scenario. Reuse an existing failing test for a bug and preserve red/green evidence. A single Go case can stand alone. Extract setup when it simplifies callers.

Select relevant async outcomes and preserve cleanup. Map API cases to actual success, validation, authentication, authorization and conflict risks.

## Risks / Trade-offs

A shared check may miss a route losing protection. Credit it only if the regression would fail that check.
