# Design

## Context

The archive skill checks destinations after sync at .agents/skills/openspec-archive-change/SKILL.md:124–145. Root AGENTS.md:376–397 defines pack consent.

## Goals / Non-Goals

Apply the archive rule from the first member. Preserve standalone archive choices and pack consent.

## Decisions

Define a numbered change series in the glossary as explicitly grouped proposals in dependency order. A numeric name alone cannot identify membership. Use the stable suffix to find archived prerequisites.

After checking eligibility, compute the dated destination and check dependencies and collisions before sync or writes. Strip only the declared two-digit sequence and hyphen. Preserve existing dates and ordinary names. Use the active ID for lookup and sync.

## Risks / Trade-offs

Regenerating skills can remove the check. Include it in the root regeneration instructions.
