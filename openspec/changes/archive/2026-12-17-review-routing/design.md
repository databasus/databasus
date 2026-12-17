# Design

## Context

At .agent-hooks/review_gate.py:1560–1598 each completed change sees the same fingerprint and files. Lines 1251–1319 create jobs per delta and accept any stage category. Manual dispatch at lines 1817–1838 repeats quick checks.

## Goals / Non-Goals

Use the patch already measured in review-change-budget. Preserve applicable decisions across staged, untracked and committed work, without another orchestrator or client.

## Decisions

The short repair reply gives the repeat reviewer evidence. Once accepted, the user gets the same summary whether the first review passed or a repair was needed.

- Define **Scoped patch** in docs/glossary.md as all edits belonging to one change relative to its change baseline, including committed and pending edits and its own OpenSpec artifacts. Apply size exclusions only for counting. Artifacts affect review even though they cost no lines. Both entry points use the starting revision and paths the agent maintains in the change under review-change-budget. Key acceptance by scoped content and the existing profile. Keep manual selection explicit or all completed changes. Reuse scoped evidence for repeats, including committed changes and removals. Invalidate incompatible role caches.
- Save the request’s starting Git revision alongside pending path hashes. Compare that revision with the final revision for committed paths, including both sides of renames. Combine those candidates with paths pending at either end and newly attributed paths. For each change, compare its actual starting and final content, using pending hashes over the corresponding Git versions. This detects a commit between clean states without reopening an unrelated change. The change baseline still determines the complete review patch.
- Plan with scope and savings (including test cost), requirements (all deltas, names, consistency, tasks and selection), architecture, test design, and conditional interface review. Eliminate per-delta worker growth. Keep material scope trade-offs for the user.
- At completion assign correctness, independent simplification of code and tests, coverage and test design, architecture, mandatory code shape, documentation and relevant UI. The documentation reviewer always checks task completion and promised verification, even when no documentation changed. Check every eligible file in the scoped patch for code shape even when only a task changed in the last request. Give the shape reviewer the scoped diff or the revisions and paths needed to reconstruct it. A diff against HEAD alone hides earlier commits. Retire the advisory comment pass only with this coverage. Keep full coverage even without deltas. Use one prompt per responsibility group.
- Retain the same client and effort settings. Automatic quick checks cover only current-request edits outside full review. Decide ownership before dispatch, independent of which Stop hook finishes first. Manual review limits all checks to the selected scoped patches. Keep the shape gate responsible for structure and comments and consolidate each completed change’s interface decision.
- Full architecture checks proposed HTTP operations during planning and eligible contract edits during implementation. Full documentation checks instruction edits. Outside full review, quick architecture and diff own those decisions respectively. Keep the API design rules, instruction criteria and blocking effects. Exclude generated files and the user API contract from every review as before.
- Validate full findings against the role as well as the stage. Allow applicable advice and scope decisions. Planning permits gap, mismatch and tasks for requirements, mismatch for architecture, test_design for tests and simplify for savings. Implementation permits bug and spec_mismatch for correctness, architecture for boundaries, `docs` for documentation and task verification, missing_test, test_design and bug for test defects such as leaks and flaky waits, and simplify for savings. Preserve the existing UI and documentation categories, advice and the relevant union on a joint repeat. A wrong category is an unavailable verdict. Retain confirmed blockers and retry only the necessary work. Keep one copy of each identical finding per change in the report and unresolved set. Keep distinct consequences on the same path and retain bug verdicts for test defects on joint repeats.

## Risks / Trade-offs

Merging decision owners can erase evidence. Inspect the combined assignments and exercise mixed changes through both entry points. Reserve the existing client isolation and deadline mechanisms. Split this work further if it would exceed the budget.

## Verification

The shared dispatcher lets the automated suite check shape rejection and deadlines once. The existing UI, concurrent dispatch and retry journeys cover the conditional roles, mixed requests, invalid verdicts and duplicate findings. For a one-time manual check, use HookRepository with a completed change owning a component, reject code shape, then rerun the named command with only baseline and comment advice. The first run exited 1 and the repeat printed both findings and exited 0. The suite does not separately pin this combination or the wording of advisory labels.

The four Codex calls in .agent-hooks/test-review-cases.md matched the answer key. In a separate documentation exercise Codex reported the backend module inventory as docs and accepted a new rule requiring the agent to ask about the recovery window before changing backup settings.

A one-time mixed proposal run blocked missing pagination in quick architecture before completion and full architecture afterward. The requirements reviewer received both deltas. Quick necessity received the draft and quick documentation received the guide. No quick reviewer received the completed proposal. The permanent suite checks ownership across mixed implementation edits and concurrent proposal assignments, without repeating this proposal fixture.

In a separate run, named manual review saw the first change’s committed UI and reference, skipped UI for the second change and excluded an unrelated pending component. Unnamed review covered both changes independently. The suite retains the named UI and skip checks. Reopening one task during a blocked implementation and deleting a committed delta triggered no necessity review. After completion the repeat listed the deletion in its scoped patch.
