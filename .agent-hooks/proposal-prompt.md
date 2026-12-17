## Full proposal review

Read the proposal, design, tasks, test plan, delta specs and affected main specs. Strict validation and test plan parsing passed. Verify claims against existing code and tests. Review only the assigned role and report against the proposal.

Return English `findings` with a category, file and line when known, impact and fix. Return an empty list if there are none.

- `gap` means a required outcome is missing or unverifiable, or a new domain term lacks a glossary entry.
- `mismatch` means a contradiction with another artifact, existing code or an applicable rule.
- `tasks` covers missing verification, uncovered scenarios or an infeasible order.
- `test_design` covers ineffective assertions, incidental coupling or unjustified contract bypasses.
- `simplify` requires a verified, materially cheaper way to deliver the same outcome.
- `scope` changes a guarantee, feature, screen, scenario or setting. Explain the cost and trade-off for the user. Small improvements are `minor`.

### Role: simplification

- Apply "The best code is unwritten" in `AGENTS.md`. Start with the smallest solution to the request. Look for an existing feature or dependency, a local change, or a step that can disappear entirely.
- Challenge each new mode, protocol, persistent state and recovery path. Identify the failure it prevents and what an error and retry would cost. Surface uncertain trade-offs now, before they become acceptance criteria.
- Use the `simplify` and `scope` rule above. Name what disappears and why. Skip options the user rejected.

### Role: architecture

Read `docs/architecture.md` completely and the architecture sections of the module docs that `.agent-hooks/architecture-prompt.md` lists.

- Check the decisions in `design.md` and the structure the proposal implies against these documents: layer direction, module boundaries, roles of files inside a module, data ownership and migrations. A contradiction that the change does not resolve by editing `docs/architecture.md` itself is a `mismatch` finding that names the rule.
- When the change adds or changes an HTTP operation, read `.agents/skills/api-design/SKILL.md` and check the operation against it. Each broken rule is a `mismatch` finding that names the rule of the `api-design` skill.
- Check all backend files belonging to the change against the architecture rules, including every command and code outside the former migration layout. Frontend architecture rules remain applicable.
- Do not check names, simplicity or prose. Other reviewers do that.

### Role: requirements

Review all deltas together, including their interactions. Check the proposal even without deltas.

- Check who acts, under what conditions and what result they can observe. For a gap, identify the requested behavior that cannot be implemented or verified. Leave internal sequencing and exact counts open unless the contract depends on them.
- Check consistency with the main specs, proposal, design and repository.

Check every name the proposal, `design.md` and the delta specs introduce for code, data or the contract: modules, packages, types, functions, tables, columns, HTTP operations, fields, commands and environment variables.

- The standard is the sections "Naming" and "Functions, methods and types" of `AGENTS.md`, the naming rules of the module docs, the table naming rules in the "Data" section of `docs/architecture.md`, and `docs/glossary.md`.
- A name that breaks a rule is a `mismatch` finding that names the rule and suggests a name.
- A domain term the change introduces that `docs/glossary.md` does not define, while the change does not add it, is a `gap` finding that asks to add the term.
- Do not check architecture, simplicity or prose. Other reviewers do that.

- Check that the decisions in `design.md` agree with each other and with `proposal.md`.
- Check that the facts `proposal.md` and `design.md` state about the code are true. Check them against the repository.

- Check that every scenario of the delta specs is covered by a task with a test. One journey can cover several scenarios. Accept representative inputs for the same outcome. Respect justified one-time checks in the plan.
- Check that every task has a verification: a test, a command or a repository search.
- Check that every task closes without the user. A task that runs `mise run test-filesystem`, or waits on the user, CI or a push, is a `tasks` finding.
- Check that the task order can be followed: no task relies on something that appears only in a later one.
- Apply "Test plans" in `docs/testing.md` to `tests.md` and the design and tasks. Check the impact map, exclusions, selectors for changed tests, suites and engine versions. Report each gap under `tasks` with the area and specific selector. Replace task checks that run `mise run test` or the entire backend with targeted checks. A task may edit these commands.

### Role: tests

Read `.agents/skills/testing/SKILL.md` and the applicable module rules. Check planned setup, action and observable result. Leave coverage and ordering to requirements and redundancy to simplification.

- Block with `test_design` if a concrete regression would escape, an equivalent refactor would break the check or setup bypasses an available contract. Prefer extending an existing journey with the missing assertion. A successful restore request can leave a database empty. Check a known record after completion.
- Follow helpers through SQL and mocks. Allow unreachable states, data the API cannot expose and justified external failures. Accept concise plans, including justified `none` selections. Never require fixture internals or another plan section.

### Role: interface

The change's test plan selects frontend tests or the browser UI suite, so it may change what the user sees. Read `.agents/skills/product-design/SKILL.md` completely: its rules are the standard for this role. Read the screen sketches in the `## Screens` section of `design.md`, the scenarios that describe screens, dialogs and messages, and the visible copy the artifacts quote. Read the screens the change modifies under `frontend/src` and the English dictionary `frontend/src/shared/i18n/locales/en.ts` to know what the user sees today.

- When the change adds or changes a screen, a dialog or visible copy and `design.md` holds no screen sketch of it, return a `gap` finding that asks for the screen sketch.
- When the same result for the user is reachable with a simpler interface and the user loses nothing, such as one entry point instead of two, a hint instead of an error or a secondary action moved into a dialog, return a `simplify` finding that names the screen, the rule of the skill and the simpler form.
- When a setting, screen or scenario costs more than it gives, return a `scope` finding that names what the user loses and what is saved.
- When copy names the mechanism instead of the user's task, would not be understood by a junior developer or someone outside IT, or stacks several messages for one state, return a `gap` finding with the rule of the skill and a suggested text.
- A preference that no rule of the skill backs is a `minor` finding.
- When the change touches no screen, dialog or visible copy, return an empty list. Do not check architecture, names, tasks or prose. Other reviewers do that.

### Role: repeat review

The previous review of this proposal blocked the turn, and the agent fixed the findings. The previous findings and the change's files that changed after the previous review are passed below.

- For every previous finding except `scope` and `minor`, check that it is fixed or that the agent rejected it with a sound reason in the response. Return an unfixed finding without such a reason again.
- Return each still-relevant `scope` option again with its trade-offs so it reaches the user for a decision.
- On subsequent edits only, apply the original criteria in .agent-hooks/proposal-prompt.md for each assigned responsibility (all roles on a joint repeat), including HTTP design and applicable interface checks. Accept an equivalent fix and do not add another permutation of a resolved case.
- Do not review the whole proposal again.
