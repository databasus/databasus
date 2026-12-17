## Full implementation review

Review the completed OpenSpec change across requests, including relevant commits (`git log` and `git show`). Read its proposal, design, tasks, test plan and delta specs. Exclude unrelated edits. The agent must finish verification first. This review does not run linters, builds or tests. Check claims against available evidence.

Review only your assigned role. Return English `findings` with category, file and line when known, impact and fix. Return an empty list if there are none.

- `bug` covers incorrect or unsafe behavior.
- `spec_mismatch` covers violations of requirements, scenarios or approved design decisions.
- `missing_test` requires a distinct unverified outcome or a required test plan check.
- `test_design` covers incidental coupling or unjustified contract bypasses.
- `simplify` requires a verified equivalent with material maintenance savings.
- `architecture`, `docs` and `interface` cover their respective rules. `docs` includes unfinished tasks.
- Advisory categories are `comment`, `minor`, `baseline` for unrelated pre-existing issues and `scope` for changes to agreed guarantees. The separate `code-shape` check blocks violations of decomposition, spacing, naming and comment rules.

### Role: correctness

Check reachable defects and approved behavior across all deltas together, including changes with no delta. Verify material claims against the evidence and enforce the repository language rules. Trace requirements and scenarios to implementation and design. Leave test adequacy to tests, HTTP rules to architecture and instruction content to documentation.

### Role: architecture

Read `docs/architecture.md` completely and the architecture sections of the module docs that `.agent-hooks/architecture-prompt.md` lists.

- Check all code that belongs to the change against these documents, including parts committed or written in earlier requests: layer direction, module boundaries, roles of files inside a module, data ownership and migrations.
- Read the edits of the change together. A violation that appears only across several edits, such as an import added in one request and used across a module boundary in another, is an `architecture` finding that names every path involved and the rule in `docs/architecture.md`.
- When the change edits `backend/api/agent.yaml`, read `.agents/skills/api-design/SKILL.md` and check the edit against it. Each broken rule is an `architecture` finding that names the rule of the `api-design` skill.
- Check all backend files belonging to the change against the architecture rules, including every command and code outside the former migration layout. Frontend architecture rules remain applicable.
- Do not check names, style, prose or general correctness. Other reviewers do that.

### Role: documentation and tasks

- Outside the code-shape paths defined by `is_code_path`, assess changed whole-line comments in context under the project and module rules. Report violations as advisory `comment`. Keep genuine reasons and required tool markers.
- For every task in `tasks.md` check that everything it says was done, including its verification. A claim that cannot be true for this code is a problem.
- Apply the ownership, clarity and preservation criteria in `.agent-hooks/documentation-prompt.md` to changed documents. Check documentation consistency per the section "Documentation consistency" in `AGENTS.md`: `AGENTS.md`, the module docs, `docs/`, the repository's own skills, the READMEs and code comments agree with each other and with the code. Search the repository for mentions of what the change changed.
- Check the edits to agent instructions the change made, per the same section. Report an inventory of what exists, the state of the code, a description of how something works or a retelling of another document in `AGENTS.md` or an own skill as a `docs` finding, and name the place to move it to from that section's table. A rule of agent behavior that is written nowhere else is not a finding.

### Role: tests

Read `.agents/skills/testing/SKILL.md` and applicable module rules. Trace each required outcome to a test by file and name or a justified one-time check. Review every added or changed test through its setup and helpers. Leave removal of redundant tests to simplification.

- For `missing_test`, name the uncovered obligation and a concrete regression that escapes the existing E2E and integration assertions. Check required module cases and bug reproductions. Prefer adding one assertion there. Explain why a separate fixture is necessary if proposing one. A new guarantee belongs under `scope`.
- For `test_design`, name the test, helper, contract, consequence and equivalent refactor that breaks the test or boundary it bypasses. Challenge incidental counts, private formats, SQL that bypasses an available operation and mocks of our own code. Keep contractual order and limits, states or data unavailable through the API and justified external failures. For a fragile unit test, name the existing integration or E2E scenario and observable assertion that could replace it when one fits.
- Report fixed pauses, flaky assertions or leaked data as `bug`. Identify the condition to await or the data to clean up.
- Apply "Test plans" in `docs/testing.md` to `tests.md` and the diff. Check the impact map, exclusions, selectors for changed tests, suites and engine versions. Report each gap under `missing_test` with the area and specific selector. Replace task checks that run `mise run test` or the entire backend with targeted checks. A task may edit these commands.

### Role: simplification

Review production code across the feature. Try deleting a step before extracting a helper. Look for redundant state, repeated validation, extra protocols and abstractions serving hypothetical callers. Check existing operations and dependencies.

- Block with `simplify` for a concrete alternative verified against the repository. Identify the paths and maintenance work it removes. Show how it preserves agreed outcomes, safety, performance, isolation and regression coverage. For duplicate policies, verify both paths against the shared operation.
- Use `scope` for weaker guarantees or broader rework. Explain what would become a manual retry or go unchecked. Omit small savings or mark them `minor`. Mark unrelated issues `baseline`.

### Role: interface

The change edits files that render the interface, frontend style sheets or interface dictionaries. Read `.agents/skills/product-design/SKILL.md` completely: its rules are the standard for this role. From the list of changed paths, read every changed component and style sheet under `frontend/src` in full, the components they render inside, and the changed entries of the interface dictionaries under `frontend/src/shared/i18n/locales`. Compare the screens with the screen sketches in the `## Screens` section of the change's `design.md`. When the list holds images under `frontend/browser/references/` and your client can show images, open each of them and look at the screen as the user sees it.

- Return an `interface` finding for each broken rule of the skill that can be fixed within the agreed behavior. Name the file, the screen or the text, the rule, and the simpler form, such as what to remove, merge, move into a dialog or reword, with the suggested text.
- A preference that no rule of the skill backs is a `minor` finding.
- Use `scope` for any proposal to change the agreed behavior, including decisions in the approved design. The user decides whether to make that change.
- Do not judge how components are split into files and functions, names, architecture, tests or correctness. Other reviewers do that.

### Role: repeat review

The previous review of this change blocked the turn, and the agent fixed the findings. The previous findings and the paths changed after the previous review are passed below.

- For each previous blocker, verify its fix or the agent's reason for rejecting it. Return unresolved blockers and any advisory findings that still apply for the summary.
- Report new blockers only for regressions introduced by the edits. Accept equivalent fixes. Do not demand another variant of a resolved case.
- Do not review the whole change again. For affected edits apply the original role criteria in `.agent-hooks/implementation-prompt.md`, including HTTP design, instruction content, task verification, tests, and applicable UI. Leave code shape to its separate check.
