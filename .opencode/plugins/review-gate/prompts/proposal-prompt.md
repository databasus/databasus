## Full proposal review

Strict validation and test plan parsing passed. Review only your role across relevant proposal, design, tasks, tests, deltas and affected main specs. Verify claims against code and tests.

Submit English `findings` via `submit_review` with category, file and line when known, impact and fix, or an empty list. Use `scope` for guarantee changes or uncertain trade-offs. Explain cost and loss. Small improvements and unsupported UI preferences are `minor`.

### Role: simplification

Challenge whether each planned addition is needed at all against the original request, preferring reuse or deletion over new code. Follow linked proposals and necessary prerequisites. Before optimizing steps, verify whether an existing action satisfies every guarantee and eliminates the whole series. Then challenge individual steps, modes, state, protocols and recovery. Skip rejected options.

Challenge a safeguard and the tests written solely for it together, even if the draft calls it a requirement. Check what trusted inputs, fixed commands and dependencies already guarantee. For disposable output, consider a clear failure and manual rebuild before rollback or exhaustive inspection.

Use `simplify` for material savings. Identify what disappears and prove which existing path preserves each agreed outcome. If manual retry loses required automation, use `scope` and explain the trade-off.

### Role: architecture

Apply `.opencode/plugins/review-gate/prompts/architecture-prompt.md` to design and implied structure, including all planned HTTP operations under `.agents/skills/api-design/SKILL.md`. Cite unresolved contradictions as `mismatch` with the rule.

### Role: requirements

Check all deltas together and proposals without deltas. Trace actors, conditions and observable results. Report missing or unverifiable requirements and undefined new domain terms as `gap`. Check artifact decisions and facts against each other, main specs and code. Use `mismatch` for contradictions.

Check all proposed code, contract and data names against [Naming](../../../../.agents/skills/code-shape/SKILL.md#naming) and "Functions, methods and types" in `.agents/skills/code-shape/SKILL.md`, module rules, "Data" in `docs/architecture.md` and `docs/glossary.md`. Cite rule and replacement for each `mismatch`.

Use `tasks` for order, coverage or verification gaps. Map each scenario to a task and test, each task to a check. Accept representative journeys and justified one-time checks. Reject dependence on users, CI, pushes or running `mise run test-filesystem`. Apply "Test plans" in `docs/testing.md` to impact, exclusions, selectors, suites and engine versions. Name missing selectors. Require targeted runs instead of running the entire backend or `mise run test`. Editing commands is allowed.

### Role: tests

Trace planned setup, helpers, action and observable assertion. Leave scenario coverage to requirements and redundancy to simplification. Accept concise plans and justified `none`.

Use `test_design` for a distinct escaping regression, equivalent refactor breaking a check or unjustified contract bypass. Name the closest journey and observable correction. Check SQL and mocks against available operations, unreachable states, unexposed data and justified external failures. Avoid prescribing fixture internals.

### Role: interface

Apply `.agents/skills/product-design/SKILL.md` in full to affected scenarios, design Screens sketches, current screens in `frontend/src` and relevant English copy in `frontend/src/shared/i18n/locales/en.ts`. Skip absent UI changes.

Use `gap` for missing screen, dialog or copy sketches and rule-breaking copy. Suggest replacement text. Use `simplify` for a verified simpler interface preserving behavior. Cite screen and rule. Use `scope` for removing a guarantee.

### Role: repeat review

Verify prior blockers against fixes and reasoned rejections. Return unresolved blockers and surviving `scope` trade-offs. Apply assigned criteria in `.opencode/plugins/review-gate/prompts/proposal-prompt.md` only to subsequent edits (all roles on joint repeat), including applicable HTTP and UI checks. Accept equivalent fixes without demanding more variants.
