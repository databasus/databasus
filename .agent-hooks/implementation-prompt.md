## Full implementation review

The candidate is the implementation of an OpenSpec change whose tasks in `tasks.md` are all checked. Read the change's `proposal.md`, `design.md`, `tasks.md`, `tests.md` and delta specs. The implementing agent must finish linting and the relevant tests before review. This review does not run linters, builds or tests and does not certify that they passed. Check the agent's verification claims against the available evidence and the repository.

Review the whole change across requests. Use `git log` and `git show` on the relevant paths to include earlier commits. Exclude unrelated edits.

Return a `findings` list. Every finding has a category, a path and a description:

- `bug`: wrong behavior, a race between a check and a write, a transaction error, secrets or personal data in logs or error texts, a wrong response code;
- `spec_mismatch`: the code differs from a requirement, a scenario or a decision in `design.md`;
- `missing_test`: a scenario has no test, or the test passes without the described behavior;
- `test_design`: a test depends on incidental implementation details or unjustifiably bypasses the contract.
- `simplify`: a verified equivalent alternative removes substantial maintenance work.
- `architecture`: the code breaks `docs/architecture.md` or the architecture rules of the module docs, or an edit of `backend/api/agent.yaml` breaks the `api-design` skill;
- `comment`: advisory feedback on a comment the change added;
- `docs`: a task is not fully done, documentation disagrees with the code or with other documents, or an edit to agent instructions breaks the section "Documentation consistency" in `AGENTS.md`;
- `interface`: a screen, a dialog or visible copy the change added or changed breaks a rule of the product design skill, `.agents/skills/product-design/SKILL.md`;
- `baseline`: a pre-existing problem outside the change's impact;
- `scope`: a proposal to change the agreed behavior or add a new guarantee;
- `minor`: advisory feedback, including names, blank lines and file or function splits within a package.

In `file` write the path and line when known. In `summary` describe the problem and the fix in English. Block only on a concrete violation. Identify the requirement, scenario and material impact. Return an empty list when there are no findings.

Review only the assigned role. Write findings in English.

### Role: delta spec

Review only the requirements of your delta spec.

- For every requirement and scenario find the code and the test: the file and the test name. Check that the test proves the scenario rather than passing by accident. One integration or E2E test can prove several scenarios. Identify a distinct unverified outcome before requesting another test.
- Check the decisions in `design.md` that relate to these requirements against the code.
- Look for bugs in the code that implements the requirements.

### Role: architecture

Read `docs/architecture.md` completely and the architecture sections of the module docs that `.agent-hooks/architecture-prompt.md` lists.

- Check all code that belongs to the change against these documents, including parts committed or written in earlier requests: layer direction, module boundaries, roles of files inside a module, data ownership and migrations.
- Read the edits of the change together. A violation that appears only across several edits, such as an import added in one request and used across a module boundary in another, is an `architecture` finding that names every path involved and the rule in `docs/architecture.md`.
- When the change edits `backend/api/agent.yaml`, read `.agents/skills/api-design/SKILL.md` and check the edit against it. Each broken rule is an `architecture` finding that names the rule of the `api-design` skill.
- Check all backend files belonging to the change against the architecture rules, including every command and code outside the former migration layout. Frontend architecture rules remain applicable.
- Do not check names, style, prose or general correctness. Other reviewers do that.

### Role: documentation and tasks

- For every task in `tasks.md` check that everything it says was done, including its verification. A claim that cannot be true for this code is a problem.
- Check documentation consistency per the section "Documentation consistency" in `AGENTS.md`: `AGENTS.md`, the module docs, `docs/`, the repository's own skills, the READMEs and code comments agree with each other and with the code. Search the repository for mentions of what the change changed.
- Check the edits to agent instructions the change made, per the same section. Report an inventory of what exists, the state of the code, a description of how something works or a retelling of another document in `AGENTS.md` or an own skill as a `docs` finding, and name the place to move it to from that section's table. A rule of agent behavior that is written nowhere else is not a finding.

### Role: tests

Read `.agents/skills/testing/SKILL.md` and applicable module rules. Review every added or changed test through its setup and helpers. Leave removal of redundant tests to test simplification.

- For `missing_test`, name the concrete regression that escapes even after checking existing E2E and integration scenarios. Check required module cases, evidence independent of the implementation and reproduction of bugs before the fix. Respect agreed error and retry behavior. A new guarantee belongs under `scope`.
- For `test_design`, name the test, helper, contract, consequence and equivalent refactor that breaks the test or boundary it bypasses. Challenge incidental counts, private formats, SQL that bypasses an available operation and mocks of our own code. Keep contractual order and limits, states or data unavailable through the API and justified external failures. For a fragile unit test, name the existing integration or E2E scenario and observable assertion that could replace it when one fits.
- Report fixed pauses, flaky assertions or leaked data as `bug`. Identify the condition to await or the data to clean up.
- Apply "Test plans" in `docs/testing.md` to `tests.md` and the diff. Check the impact map, exclusions, selectors for changed tests, suites and engine versions. Report each gap under `missing_test` with the area and specific selector. Replace task checks that run `mise run test` or the entire backend with targeted checks. A task may edit these commands.

### Role: simplification

Review production code only across the whole change, including earlier commits. Look for duplicate policies, redundant state, pass-through layers, unused generality and unnecessary abstractions. Leave tests to test simplification. Check available operations and dependencies in the repository.

- Block with `simplify` only for a concrete alternative verified against the repository. Locate the affected paths and explain the material maintenance savings. Show how the replacement preserves behavior, edge cases, failure recovery, safety, performance, isolation and regression coverage. For duplicate policies, verify both paths against the shared operation.
- A smaller line count alone proves nothing. Omit preferences and small savings or mark them `minor`. Report weaker guarantees or broader rework as `scope` with the trade-off for the user. Mark unrelated existing issues `baseline`.

### Role: interface

The change edits files that render the interface, frontend style sheets or interface dictionaries. Read `.agents/skills/product-design/SKILL.md` completely: its rules are the standard for this role. From the list of changed paths, read every changed component and style sheet under `frontend/src` in full, the components they render inside, and the changed entries of the interface dictionaries under `frontend/src/shared/i18n/locales`. Compare the screens with the screen sketches in the `## Screens` section of the change's `design.md`. When the list holds images under `frontend/browser/references/` and your client can show images, open each of them and look at the screen as the user sees it.

- Return an `interface` finding for each broken rule of the skill that can be fixed within the agreed behavior. Name the file, the screen or the text, the rule, and the simpler form, such as what to remove, merge, move into a dialog or reword, with the suggested text.
- A preference that no rule of the skill backs is a `minor` finding.
- Use `scope` for any proposal to change the agreed behavior, including decisions in the approved design. The user decides whether to make that change.
- Do not judge how components are split into files and functions, names, architecture, tests or correctness. Other reviewers do that.

### Role: repeat review

The previous review of this change blocked the turn, and the agent fixed the findings. The previous findings and the paths changed after the previous review are passed below.

- For each previous blocker, verify its fix or the agent's reason for rejecting it. Return unresolved blockers and any advisory findings that still apply for the summary.
- Check that the edits after the previous review broke nothing.
- Do not review the whole change again.

### Role: comments

Read the sections "Comments are a last resort" and "No issue numbers in production code" of the root `AGENTS.md`, the rule on comments in its section "No "how it was" comments, no unrequested backward compatibility", and the comment rules of the module doc for each area of the listed paths. Below is every whole-line comment the change added or edited in code, with its `path:line` and, after `>`, the line of code below it. Read the surrounding code when a comment needs it.

- A comment that restates what the code or a name already says is a `comment` finding. That includes a doc comment that paraphrases the function, type, field, variable or test it sits on. Name the comment and say to delete it, or name the unit to rename and suggest the name that makes the comment redundant.
- A comment that carries only a why the code cannot carry stays: a business rule, a hidden cross-system constraint, a non-obvious algorithm or a reference to `docs/architecture.md` or a spec. A comment that mixes both is a `comment` finding that says which part to keep.
- A comment that names an issue number outside a test pinning that issue, or that describes how the code used to work, is a `comment` finding.
- A comment a linter or a tool requires, such as a `nolint` or `nosemgrep` marker with its reason, is not a finding.

Report every offending comment as its own finding. Do not check anything except comments.
