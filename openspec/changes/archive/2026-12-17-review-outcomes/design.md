# Design

## Context

Proposal review specifies counts in openspec/specs/proposal-review/spec.md:65–94 and 160–163. Implementation review ties comment checks and time limits to worker layout at openspec/specs/implementation-review/spec.md:64–110 and 369–381.

## Goals / Non-Goals

Separate review obligations from the number of workers. Keep the manual command and its working-tree selection unchanged until review-routing.

## Decisions

- Treat role names as responsibilities. Preserve every distinct outcome across all deltas, including architecture, task feasibility, names and UI. Related responsibilities may share a reviewer. Keep coverage independent of the decision to remove work.
- Judge necessity against the original outcome and the work proposed to reach it. A useful intermediate step can belong to a wholly unnecessary series.
- Check the entire affected boundary. Compare old and new behavior before attributing a violation. Cite the applicable rule when a local repair is required now. File membership alone proves no such obligation.
- Require evidence of applicable checks and handling of violations. Do not prescribe worker totals, exact sentences or another comment process. The automatic shape gate covers current-request edits (.agent-hooks/review_gate.py:839–857,1015–1019). Keep the advisory full comment obligation for earlier edits. Move to mandatory whole-patch coverage in review-routing before retiring that fallback. Preserve concurrency, interface reference access, deadlines, failure handling and category effects.
- Replace broad reviewer inventories with decision-specific requirements. Merge equivalent examples and keep contrasting cases where the verdict changes. Use `change-test-plans` for selection rules. Credit existing reproductions.

## Risks / Trade-offs

An overbroad rewrite could silently drop a check. Compare the old and proposed scenarios by outcome and distinguish retained checks from pending dispatch work. No main spec edits during apply. Sync during pack.
