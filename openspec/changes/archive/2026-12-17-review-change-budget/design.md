# Design

## Context

The snapshot at .agent-hooks/review_gate.py:450–465 lasts one request.

## Goals / Non-Goals

Measure one complete change across commits without a local registry. Follow root AGENTS.md.

## Decisions

- Keep sizing guidance in OpenSpec proposal and apply instructions. Before writing proposals, compare the whole request with existing behavior and tests. Drop unnecessary steps and fixtures. Ask before changing a guarantee. For a series, use the existing proposal sections to connect each part to the original outcome and its prerequisites. Reconsider the design before splitting again.
- Define **Change budget** in docs/glossary.md as the allowance for counted additions across one change, distinct from review time. **Change baseline** is its starting state across requests and commits. **Owned paths** are the files assigned to one change, including new and deleted paths and both sides of renames. Other working-tree edits stay outside its scope.
- Before implementation record the starting Git revision and owned paths under Impact in proposal.md. Start this change the same way. Maintain both rename paths and new files. Review-routing reuses this scope. Submit only an isolated comparison. Unrelated shared-file edits must already be in the base or outside the submitted patch. Never subtract by hand or advance the base on retry.
- For progress and both reviews, populate a temporary Git index from the baseline. Apply final owned paths including deletions and nonignored untracked files before running numstat with rename detection. Counting untracked files separately misclassifies moves as additions. Leave the real index untouched. Count blank lines and handwritten contracts except backend/api/openapi.yaml. Exclude dependency locks including mise sidecars. Keep deleted paths for review.
- Both commands report every total. Above 300, try removing work and remeasure even if the plan already justified the estimate. Only for a remaining 301–500 lines, explain the attempted reduction and what further cuts would lose. The hook checks presence. Existing reviewers judge alternatives. Above 500 they block on size unless the proposal declares a behavior-preserving refactor. A fresh checkout lacks chat history, so the agent checks explicit advance consent and splits the refactor if it cannot verify that consent.

## Risks / Trade-offs

The agent maintains the path list. Both review commands must reproduce its comparison.
