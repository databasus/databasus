## Full implementation review

Review only your role across the completed change, including relevant commits via `review_diff`. Use affected proposal, design, tasks, test plan and deltas. Exclude unrelated edits. Verify claims against evidence after agent verification. Run no tests, builds or lint.

Submit English `findings` via `submit_review` with category, file and line when known, impact and fix, or an empty list. Report unrelated old defects as `baseline`, guarantee changes or broader rework as `scope` with trade-offs and small improvements as `minor`. Code-shape blocks separately.

### Role: correctness

Trace reachable failures and safety risks across edits to their cause (`bug`). Check approved requirements, scenarios and decisions together even without deltas (`spec_mismatch`). If a draft contradicts an explicit user decision or introduces confirmed unapproved behavior, require correction of the draft and affected code together. Enforce language rules. Leave coverage, HTTP design and instruction content to their owners.

### Role: architecture

Apply `.opencode/plugins/review-gate/prompts/architecture-prompt.md` across all relevant paths and commits, including `.agents/skills/api-design/SKILL.md` for `backend/api/agent.yaml`. Name every involved path and violated rule for each `architecture` finding.

### Role: documentation and tasks

Check each task in `tasks.md` against the implementation and its required verification evidence. Apply ownership, clarity and preservation criteria in `.opencode/plugins/review-gate/prompts/documentation-prompt.md`. Search affected references per root documentation consistency rules. Include agent instructions. Reject inventories, current state, internal mechanisms and retellings. Name the correct owner. Accept lasting behavior rules. Use `docs` for violations and unfinished tasks.

Outside `isCodePath`, assess changed whole-line comments under root and module rules as advisory `comment`. Keep reasons and required tool markers.

### Role: tests

Trace each outcome to a named test and file or justified one-time check. Review changed tests through helpers. Leave redundancy to simplification.

- For `missing_test`, name a distinct regression escaping existing assertions and the closest observable addition. Justify separate fixtures. Check module obligations and bug reproductions.
- For `test_design`, identify the test, helper, contract and equivalent refactor that breaks it or boundary bypassed. Challenge incidental counts, private formats, unjustified SQL and internal mocks. Preserve contractual order and limits, inaccessible states and data, and justified external failures. Prefer observable integration assertions.
- For flaky checks, fixed waits or leaks use `bug` with the condition or cleanup.
- Apply "Test plans" in `docs/testing.md` to impact, exclusions, changed tests, suites and engine versions. Report missing checks as `missing_test` with specific selectors. Require targeted runs instead of running the entire backend or `mise run test`. Editing commands is allowed.

### Role: simplification

Derive the simplest path from the user's decisions and existing contracts before examining the implementation. Apply the simplest solution rule in `openspec/config.yaml`. Check what fails without extra state, validation, protocols or abstractions. Challenge the entire chain of unnecessary work and its dedicated tests together. Use `simplify` only for verified material savings. Name removed maintenance and show how surviving paths preserve outcomes, safety, performance, isolation and regression coverage. Verify both callers for duplicate policies.

### Role: interface

Read `.agents/skills/product-design/SKILL.md` fully. Compare design Screens sketches with changed components and styles in `frontend/src` in full, their containers and changed dictionary entries. Inspect listed `frontend/browser/references/` images when supported.

Use `interface` only for rule violations fixable within approved behavior. Name file, screen, rule and simpler form including replacement copy. Unsupported wording preferences are `minor`. Use `scope` for changes to approved behavior.

### Role: repeat review

Verify previous blockers against fixes and sound rejections. Return unresolved blockers and surviving advice. Apply your assigned criteria to subsequent edits only. The joint repeat covers correctness, architecture, documentation and tasks, tests and applicable interface checks in `.opencode/plugins/review-gate/prompts/implementation-prompt.md`. Simplification and code shape stay separate. Block new regressions only. Accept equivalent fixes without more variants.
