# Design

## Context

See `proposal.md` for the motivation. The review hooks live in `.agent-hooks/review_gate.py`:

- Quick gates are listed in `GATES` (`.agent-hooks/review_gate.py:186`). They run on `Stop` through `gate_stop` (`.agent-hooks/review_gate.py:772`) and use `QUICK_REVIEWER` (`.agent-hooks/review_gate.py:221`).
- `code-shape` and `documentation` start only when the request itself changed a matching file. `get_stop_subject` (`.agent-hooks/review_gate.py:753`) and `is_gate_content_changed_since_request` (`.agent-hooks/review_gate.py:937`) decide that, and the predicate is picked by gate name.
- Full reviews are the `FullReview` records `IMPLEMENTATION_REVIEW` and `PROPOSAL_REVIEW` (`.agent-hooks/review_gate.py:1418`, `.agent-hooks/review_gate.py:1457`). `build_review_jobs` (`.agent-hooks/review_gate.py:1119`) starts one job per delta spec and per entry of `first_roles`. The comments reviewer is the only conditional role: it joins when `list_added_comments` finds a comment.
- The roles are sections of `.agent-hooks/proposal-prompt.md` and `.agent-hooks/implementation-prompt.md`. Every reviewer receives the whole prompt file, and the `Role:` line tells it which section is its own.
- `run_full_review` first calls `check_test_plan`, which runs `scripts/test_plan.py check` on the change. `scripts/test_plan.py list` validates the same plan and also prints one selector per line with tab-separated fields, such as `frontend\tsrc/pages/auth\t` and `suite\tbrowser-ui`.
- `MAX_PARALLEL_REVIEWERS` is 6 (`.agent-hooks/review_gate.py:173`). It limits the full review pool and the shared pool of `mise run review`. The budget comment above `FULL_REVIEW_BUDGET_SECONDS` assumes at most two waves of reviewers.
- `MANUAL_REVIEW_QUICK_GATES` (`.agent-hooks/review_gate.py:1499`) lists the quick gates of `mise run review`, and `run_manual_quick_gate` skips a gate whose files did not change.
- `.claude/settings.json` and `.codex/hooks.json` list one `Stop` hook per gate. `review_gate_test.py` fails when their gates or timeouts differ.
- The frontend interface dictionaries are `frontend/src/shared/i18n/locales/<locale>.ts`. Components are `.tsx` files under `frontend/src/`, tests are `*.test.tsx`, and style sheets are `.css` files under `frontend/src/`. Committed browser references are PNG files under `frontend/browser/references/`.

The change answers to the root `AGENTS.md`, in particular "Documentation consistency" and "Review hooks", and to `frontend/AGENTS.md` for the skill links. No architecture rule of `docs/architecture.md` applies: the hooks are tooling outside the application modules.

## Goals / Non-Goals

**Goals:**

- One set of interface rules, the `product-design` skill, read by the implementing agent and by every interface reviewer.
- The interface is judged at three moments: the proposal's sketches, each finished frontend turn, and the finished change.
- Most changes keep a single wave of full reviewers after the new role is added.

**Non-Goals:**

- Rendering screens for a reviewer. Reviewers stay read-only and do not start the app or a browser.
- A new review profile. The full roles use the full profile and the quick gate uses the quick profile.

## Decisions

### The rules live in one skill, and prompts point to it

`.agents/skills/product-design/SKILL.md` holds the checklist. The proposal role, the implementation role and the quick gate each say what to read and how to report, and send the reviewer to the skill for the rules. The skill links to `docs/frontend-design.md` for disclosure, density and feedback conventions instead of restating them, and to the localization skill for copy mechanics.

The skill's sections:

- **Remove first.** For every button, field, hint, badge and mode, ask what breaks without it. One action has one entry point. A secondary action moves into the dialog of the primary one or behind a disclosure.
- **Hierarchy.** One primary action per screen or dialog. Other actions are visually quieter.
- **Copy.** Labels use the words of the user's task, not of the mechanism. A junior developer or a non-technical user understands them. A label fits in the longest interface language without wrapping in a header. Technical terms that cannot be avoided get a short explanation or a link to the website.
- **States and messages.** One state has one message. A case where the user did nothing wrong is a quiet hint, not an error. Static hints are not repeated. Red and yellow appear only where the user must act.
- **Asking.** A creation form asks only for what is required. Defaults cover the common case, and nothing is asked that can be derived.
- **Risky actions.** Confirmation matches the risk, names the object and uses a verb with the object on the button.
- **Errors and empty states.** An error says what happened and what to do next. An empty screen says what to do first and offers the action.
- **Consistency.** The same thing has the same name and the same interaction on every screen. A change reuses the pattern of a similar existing screen before inventing one.
- **Never hide what the user needs.** Status, irreversible consequences and the facts needed to decide stay visible. Removing them is not simplification.
- **Check in the browser.** Before finishing, the implementing agent looks at the changed screen in the longest interface language and at a narrow width.

Rejected: the checklist in each prompt. Three copies would drift, and the implementing agent would not see them, so it would keep producing the problems the reviewers report. Rejected: a new section of `docs/frontend-design.md`. That document holds code conventions and their code owners. The checklist is a way of judging a screen, which the root `AGENTS.md` places in agent instructions. Rejected: extending the `frontend-design` skill. It is loaded for any styling or control change, and its subject is the shared theme and controls. A separate skill can be loaded by the reviewers alone without the Mantine and theme rules.

### The proposal role starts from the test plan

The full reviews read the plan through `scripts/test_plan.py list` instead of `check`. Both validate the same plan, so `check_test_plan` becomes `get_checked_test_plan_selectors`: it keeps the error handling and also returns the selectors as tuples of fields. The single line `none`, which `list` prints for an empty selection, means no selectors. The interface role joins when a selector's first field is `frontend` or the selector is `suite browser-ui`.

Rejected: searching `proposal.md` and `design.md` for words like "screen" or "dialog". Words in prose both miss interface changes and match backend changes that mention them. The test plan is already required to select every frontend test file the tasks change, and the task reviewer checks that. Rejected: a new subcommand in `scripts/test_plan.py`. `list` already prints the fields the hook needs.

A frontend change that adds no screen, such as an API client fix, also selects frontend tests and so gets the role. The reviewer then returns an empty list. One extra reviewer is cheaper than a missed screen.

### The implementation role and the quick gate share one path predicate

A new `is_interface_path` matches:

- a `.tsx` file under `frontend/src/` that is neither a `*.test.tsx` test nor a `*.fixture.tsx` test fixture;
- a `.css` file under `frontend/src/`;
- a file under `frontend/src/shared/i18n/locales/`.

The implementation role joins when the change's files contain such a path. The quick gate starts when the request changed such a path, through the same mechanism as `code-shape` and `documentation`. The gate-to-predicate choice in `is_gate_content_changed_since_request` and the content-gate tuple in `gate_stop` gain `interface`.

Rejected: every file under `frontend/src/`. Plain `.ts` files hold API clients, hooks and models. They render nothing, and the quick gate would then run on most frontend turns for no result. Rejected: matching component names. The predicate would depend on naming that no rule enforces.

The quick gate receives, like `documentation`, only the matching paths changed since the request started. A pre-existing edit does not start it.

### Conditional roles become a property of each full review

`FullReview` gains `should_review_interface`, a callable that decides, per target, whether the interface role joins: by the test plan for the proposal review, and by `is_interface_path` over the target's files for the implementation review. `build_review_jobs` appends the role after `first_roles`. The comments role keeps its own branch, because its prompt details differ: it receives the comments instead of the file list.

Rejected: putting `interface` into `first_roles` for every change and letting the reviewer return nothing. A backend change would pay a medium-effort reviewer, and the pool would reach a second wave sooner.

### The implementation review gets a blocking `interface` category

The category takes the name of the role and the gate, as `architecture` does, so one concept has one word.

`implementation-result.schema.json` and `IMPLEMENTATION_REVIEW.categories` gain `interface`, which blocks. The block text tells the agent to simplify the interface and to update the delta spec and the screen sketch that describe the old interface. A preference that no rule of the skill backs is `minor`. A cut of something the specs require is also `minor`, because cutting a feature is decided at the proposal stage, where `scope` exists.

The proposal review keeps its categories. `simplify`, `scope` and `gap` already express what the interface role finds, and the schema stays as it is.

Rejected: reusing `spec_mismatch` or `minor` for interface findings. `spec_mismatch` means the code differs from the spec, which an over-complicated but specified screen does not. Making every interface finding `minor` repeats the current situation, where nothing stops the complexity before the user sees it.

### Changed browser references reach the reviewer as paths

The implementation role's prompt asks the reviewer to open every changed image under `frontend/browser/references/` from the file list. The Claude reviewer's `Read` tool shows images. The file list already includes them, so no new input is needed.

Rejected: screenshots taken by the hook or by the reviewer. The reviewer is read-only and runs without the app. Starting the app or the browser suite inside the review would add minutes and a dependency on Docker to every frontend review.

### The parallel limit becomes ten

`MAX_PARALLEL_REVIEWERS` becomes 10. With the interface role, a proposal has six fixed roles plus one per delta spec, and an implementation has up to five fixed roles plus one per delta spec. Of the 221 archived changes, 192 have at most four delta specs. With ten, almost all of them run in one wave. Each reviewer process takes a few hundred megabytes, so ten add a few gigabytes next to a test run, which needs about 32 GB of the 40 GiB the VM guide recommends. The same total number of tokens is spent sooner, which raises the peak request rate.

Rejected: no limit. A change with twelve delta specs would start eighteen processes at once. Rejected: keeping six. The new role would push more changes into a second wave and toward the budget.

### Proposals with an interface change sketch their screens

A screen sketch is a plain ASCII drawing of one screen or dialog in the `## Screens` section of a change's `design.md`. `docs/glossary.md` defines the term, and the skill, the config rule, the prompts and the block text all use it. `openspec/config.yaml` gains a `design` rule: a change that adds or changes a screen, a dialog or visible copy writes `design.md` with a screen sketch of each new or changed screen and dialog, with its elements in order, the primary action and the visible English texts. The rule also says to write `design.md` for this reason alone.

Rejected: changing the `databasus` schema's design instruction. The schema is a fork of the upstream spec-driven schema that differs in two documented places only, and the project rules in `openspec/config.yaml` are where repository conventions for artifacts go.

## Risks / Trade-offs

- [The interface reviewer and the agent argue over taste until the repeat limit] → Only a broken rule of the skill blocks; a preference is `minor`. The shared prompt already forbids blocking on preferences.
- [The quick gate adds time to every frontend turn] → It runs only when the request changed a screen, a style sheet or a dictionary, on the low-effort quick profile.
- [Ten reviewers hit the API's rate limit, and a reviewer fails] → A reviewer that could not run blocks with its reason, as today. Lowering the constant again is a one-line change.
- [A reviewer cannot see wrapping or layout on screens without a reference image] → The skill requires the implementing agent to check the screen in the browser, and the browser UI suite keeps checking geometry at 320 px.
- [The Codex reviewer cannot show images] → The role says to open the image when the client can show it. Otherwise it judges the code and the dictionaries as for any other screen.
- [Review state is invalidated once] → Prompt and schema digests take part in the profile identity, so accepted reviews repeat once after the change lands.
