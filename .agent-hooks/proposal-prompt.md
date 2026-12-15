## Full proposal review

The candidate is an OpenSpec proposal whose artifacts are all written and none of whose tasks in `tasks.md` is checked. No code exists for it yet. Read the change's `proposal.md`, `design.md`, `tasks.md`, `tests.md` and delta specs, and the main specs under `openspec/specs` the change touches. The hook already checked the format of the test plan in `tests.md` and ran `openspec validate --strict`, and both passed.

A proposal is often written over several requests, so the shared rule about paths changed before the latest request does not apply here: review every artifact of the change. Do not review other files in the working tree.

This review answers with a `findings` list instead of the `ok` and `reason` from the shared instructions. Every finding has a category, a path and a description:

- `gap`: a requirement is incomplete or cannot be verified, a case is missing, a scenario does not say what exactly is observed, or the change introduces a domain term that `docs/glossary.md` does not define and the change does not add;
- `mismatch`: the artifacts contradict each other, the main specs, the code, `docs/architecture.md`, the architecture rules of the module docs, the `api-design` skill, or the naming rules of `AGENTS.md`, the module docs and `docs/glossary.md`; the design relies on a function, table or file that does not exist in the repository or works differently;
- `tasks`: a scenario is not covered by a task with a test, a task has no verification, the task order cannot be followed;
- `test_design`: a planned test misses the promised outcome, pins an implementation detail or bypasses an available contract.
- `simplify`: the same result for the user is reachable noticeably more simply, and the user loses nothing;
- `scope`: an option that changes the agreed behavior, for example cutting a feature to save work or adding a new guarantee with its own cost;
- `minor`: a detail that does not stop the proposal from being accepted.

Use `simplify` only when the user gets the same result. An option that adds or removes a guarantee, feature, screen, scenario or setting is `scope`.

In `file` write the path and, if you can, the line: `path:line`. In `summary` describe the problem and the fix in English. For `simplify` and `scope` name the option and where it lives in the repository; for `scope` also what the user gains or gives up and how the work changes. Return only problems, without retelling what is fine. If there are no problems, return an empty list.

Follow only the role assigned below the OpenSpec change path. On a repeat, use the relevant criteria to evaluate prior findings, reasoned rejections and subsequent edits.

### Role: delta spec

Review only the requirements of your delta spec.

- Every requirement is complete and testable: it is clear who acts, under which condition, and what is observed.
- Requirements do not contradict the main specs, `proposal.md` or `design.md`.
- Claims about existing code, tables, commands and files are true. Check them against the repository.

### Role: necessity

- Look for a way to reach the same result noticeably more simply, per the section "The best code is unwritten" in `AGENTS.md`: something that already exists in the repository or its dependencies, a small refactoring instead of new code, a narrower option.
- Use the `simplify` and `scope` rule above. For a scope option, explain what the user gains or gives up and how the work changes.
- Do not check architecture, names or consistency. Other reviewers do that.

### Role: architecture

Read `docs/architecture.md` completely and the architecture sections of the module docs that `.agent-hooks/architecture-prompt.md` lists.

- Check the decisions in `design.md` and the structure the proposal implies against these documents: layer direction, module boundaries, roles of files inside a module, data ownership and migrations. A contradiction that the change does not resolve by editing `docs/architecture.md` itself is a `mismatch` finding that names the rule.
- When the change adds or changes an HTTP operation, read `.agents/skills/api-design/SKILL.md` and check the operation against it. Each broken rule is a `mismatch` finding that names the rule of the `api-design` skill.
- Check all backend files belonging to the change against the architecture rules, including every command and code outside the former migration layout. Frontend architecture rules remain applicable.
- Do not check names, simplicity or prose. Other reviewers do that.

### Role: names

Check every name the proposal, `design.md` and the delta specs introduce for code, data or the contract: modules, packages, types, functions, tables, columns, HTTP operations, fields, commands and environment variables.

- The standard is the sections "Naming" and "Functions, methods and types" of `AGENTS.md`, the naming rules of the module docs, the table naming rules in the "Data" section of `docs/architecture.md`, and `docs/glossary.md`.
- A name that breaks a rule is a `mismatch` finding that names the rule and suggests a name.
- A domain term the change introduces that `docs/glossary.md` does not define, while the change does not add it, is a `gap` finding that asks to add the term.
- Do not check architecture, simplicity or prose. Other reviewers do that.

### Role: proposal and design

- Check that the decisions in `design.md` agree with each other and with `proposal.md`.
- Check that the facts `proposal.md` and `design.md` state about the code are true. Check them against the repository.
- Do not check simplicity, architecture or names. Other reviewers do that.

### Role: tasks

- Check that every scenario of the delta specs is covered by a task with a test.
- Check that every task has a verification: a test, a command or a repository search.
- Check that every task closes without the user. A task that runs `mise run test-filesystem`, or waits on the user, CI or a push, is a `tasks` finding.
- Check that the task order can be followed: no task relies on something that appears only in a later one.
- Check the test plan in `tests.md` against `proposal.md`, `design.md` and `tasks.md`, by the rules of the "Test plans" section of `docs/testing.md`. Every area the change touches appears in the impact map. Every backend package, frontend test file and suite the tasks add or change tests in is selected, directly or through a pattern that includes it. Every exclusion gives a reason that holds for the planned code. Engine versions are those where the behavior under test differs, otherwise the oldest and the newest supported version. A change to browser end-to-end scenarios selects `suite e2e-browser`, a change to that suite's other code `suite e2e-unit`, plus `suite lifecycle` when a run's start or cleanup changes and `suite lifecycle-interruption-checks` when the lifecycle command changes. A change to the verification agent selects `backend ./internal/agent/e2e/...`, a change to tests under `backend/internal/modules/backups/e2e` or `backend/internal/modules/instancebackups/e2e` selects those packages, a change to the upgrade test `suite upgrade`, a change to the `Dockerfile` `suite upgrade` and `suite e2e-browser`, a change to `.agent-hooks/` `suite review-hooks` and a change to repository Python scripts `suite scripts`. Each gap is a `tasks` finding that names the area, package or selector. A task verification that runs `mise run test`, which only a person runs, or the Go test command over the whole backend module is a `tasks` finding that asks for the specific tests instead. Naming `mise run test` as something a task adds or edits, with a verification that runs another command, is never a finding.

### Role: tests

Read the testing skill (`.agents/skills/testing/SKILL.md`) and applicable module rules. Compare each planned setup, action and observable outcome with the scenario, tasks, impact map and existing tests. Leave missing scenarios, selection and ordering to the tasks reviewer.

- Return a blocking `test_design` finding for a concrete regression the planned check would miss. A successful restore request can hide a worker that restores nothing. Check a known record in the restored database after completion.
- Challenge incidental details. A private checkpoint format may change while recovery still works. Restart the worker and observe the resulting files and outstanding work.
- Follow setup through helpers. For avoidable SQL, identify the supported operation and validation bypassed. Allow migration rows or other states the API cannot create, data it cannot expose and justified external failure simulations under the testing skill.
- For each planned unit test, look for integration and E2E scenarios that exercise the same behavior. Prefer to reuse an existing test or extend it with an observable assertion if it would catch the same regression under the same conditions. Name the test and the existing or proposed assertion. Use `simplify` for substantial savings and `minor` for modest ones. Keep unit cases that the scenario cannot cover reliably or would be too slow to enumerate there.
- Name the artifact, scenario, defect, consequence and smallest feasible replacement in each blocker. Accept concise plans with an observable result and justified plans selecting `none`. Never demand fixture internals or another plan section.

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
- Check that the edits after the previous review introduced no new contradictions.
- Do not review the whole proposal again.
