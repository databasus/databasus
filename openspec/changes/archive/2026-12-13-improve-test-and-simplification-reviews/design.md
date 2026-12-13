# Design

## Context

The proposal task reviewer checks scenarios, sequencing and test selection (`.agent-hooks/proposal-prompt.md:57-64`). Implementation already has a tests reviewer checking whether tests detect missing behavior, wait correctly and run in the plan (`.agent-hooks/implementation-prompt.md:46-54`). The quick code-shape check covers structure and style (`.agent-hooks/code-shape-prompt.md:5-15`). None of these roles owns the cost of the finished solution as a whole.

## Goals / Non-Goals

Keep the implementation free to change behind its contract. Give the author a specific correction when a test constrains that freedom or the change adds avoidable maintenance. The root review and refactoring rules apply (`AGENTS.md:158-205`). No module-specific instructions govern the hook files. Reviewers still consult the instructions of the module being reviewed. Application boundaries in `docs/architecture.md:81-105` and the screen testing rule at line 671 stay intact.

## Decisions

### Extend the two full reviews

Add `tests` to the proposal roles and `simplification` to the implementation roles. Expand the existing implementation `tests` role. Each first review gets one extra read-only call, including plans selecting `none`. A justified absence of tests is no defect. Keep selectors and scenario coverage with proposal tasks and retain all current implementation coverage checks. A second implementation tests agent would duplicate work. A separate Stop hook would miss the manual review path and need its own retry state.

Use the current role lists and prompt sections (`.agent-hooks/review_gate.py:1191-1208,1273-1284,1650,1684`). All reviewers receive the gate prompt with their role identified. Keep each role's duties explicit. Codex uses `gpt-6.3-astra` at medium effort and Claude uses Opus at medium effort (`.agent-hooks/review_client.py:20-21`). Keep quick checks, registrations, read-only restrictions and failure handling unchanged.

### Review the evidence a test provides

Use the testing skill as the common source for the two questions. Would removing the behavior break the test? Could a different implementation satisfy the same contract and break the test anyway? Add only the missing guidance to its main rules. Keep the existing exceptions for direct SQL and fakes there (`.agents/skills/testing/SKILL.md:12-15,66,88-99`).

During planning, read the scenario, tasks, impact map and available test facilities together. Ask for the smallest observable check or reuse existing coverage. Avoid inventing an implementation when the plan leaves it open. During implementation, trace the setup and assertions through fixtures. A query hidden behind a helper can bypass authorization just as a direct query can. A blanket ban on SQL would break migration tests and fault injection. A count used to induce a failure can be legitimate even when asserting the same count as the result would couple the test to the algorithm.

During planning, a scenario without a test belongs to the task reviewer (`tasks`). A proposed check that would pass despite a concrete regression belongs to the tests reviewer (`test_design`). During implementation, use `missing_test` for insufficient evidence. Use `test_design` for avoidable coupling or an unsupported boundary, including internal mocks, even when the mock also hides the outcome. Identify independent expected results when a test copies the implementation. Avoid duplicate findings for the same defect. A failure only the external service can produce may require a fake. A reviewer proposing its removal must account for that failure.

### Require a concrete simplification

Read the complete implementation belonging to the change, including tests and earlier commits, within existing review exclusions (`.agent-hooks/implementation-prompt.md:5`). Look for duplicate policies, redundant stored state, pass-through layers, unnecessarily general abstractions and test machinery already supplied by the repository or a dependency. Compare the proposed replacement with the same edge cases, isolation, performance and failure guarantees. Explain which maintenance burden disappears. Shorter code alone proves nothing.

Keep preferences and small consolidations optional. Classify weaker guarantees or broader rework requiring consent as `scope`. Keep unrelated existing issues under `baseline`. A reviewer can recommend removing duplicate tests only with evidence that remaining coverage detects the same regressions. Splitting a function for style stays with code-shape review.

### Reuse the finding and repeat contracts

Add `test_design` to both result schemas and category lists and `simplify` to implementation. Proposal already supports `simplify`. Preserve the existing finding fields and advisory lists (`.agent-hooks/review_gate.py:1169-1185,1288-1296,1630-1649,1680-1683`). Require the evidence in the summary via the prompts. The schema checks shape and categories. It cannot certify that two implementations are equivalent. The author must correct a blocker or explain a false finding for verification.

Keep the existing single repeat over findings and subsequent edits, including reasoned rejections. Partial reviewer failures retain the existing per-role recovery path (`.agent-hooks/review_gate.py:1238-1267`). Let manual implementation review use the same roles and outcomes. No new state format is needed because prompts and schemas already contribute to review identity (`.agent-hooks/review_profile.py:16`).

## Risks / Trade-offs

- Start all eligible reviewers concurrently, including quick and full reviewers in manual runs. Size execution capacity to the actual jobs. A four-spec proposal with interface review starts eleven calls together. Large changes can hit client or host resource limits. Keep the existing review deadlines and report unavailable reviewers.
- Overzealous reviewers could demand extra fixtures. Require a feasible alternative and an affected scenario. Exercise the delivered reviewer instructions and hook decisions with the existing CLI substitutes. These tests establish what reviewers receive and how findings are handled. They cannot guarantee model judgment.

## Migration Plan

Ship the prompts, categories, schemas, tests and role lists together. The changed review profile prevents reuse of earlier acceptance. Reverting the change restores the prior profile without migrating user data or changing hook trust.
