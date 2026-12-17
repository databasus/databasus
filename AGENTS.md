# Databasus agent rules

Every agent and subagent must explicitly read the entire [communication skill](.agents/skills/humanizer/SKILL.md) once before the first message or action in each context, including after compaction. Apply embedded mode to all prose. Draft and audit privately, preserve technical meaning, limitations, formats and identifiers, and reply in the user's language at the depth needed.

Before editing, read each applicable guide once. [Backend and verification agent](backend/AGENTS.md), [frontend](frontend/AGENTS.md), [website](website/AGENTS.md) and [README translations](assets/readme/AGENTS.md) supplement these rules. Follow the [dependency](docs/how-to-upgrade-deps.md), [design](docs/frontend-design.md) and [localization](docs/frontend-localization.md) guides.

## Development environment

Work in an [Ubuntu VM](docs/how-to-setup-vm.md) or remote Ubuntu server. Run [pinned mise tasks](mise.toml) from any repository directory. Edit skills in `.agents/skills/`.

- Search with `rg`. Use LSP for navigation and diagnostics, falling back to `gopls` and `pnpm --dir frontend typecheck`. Install with `pnpm install` in `frontend/`. Check shell scripts with `shellcheck`.
- Run tests, lint and builds in the foreground. Stop long-lived checks you start before finishing. Users start services they want left running.
- Load [run-app](.agents/skills/run-app/SKILL.md) before starting or viewing the app. Check your work with `chrome-devtools`. Use `host-browser` only on request.
- Never prune Docker. Stop shared test PostgreSQL only for [crash recovery](docs/testing.md#isolation) with no active run.

## Working together

Before each action requiring consent, check the current conversation, including corrections and withdrawals. If permission is unclear, pause and ask before acting. A later cancellation stops remaining steps and does not authorize undoing completed work.

Stay in the starting checkout. Only an explicit user request lets the main agent create a worktree. Background agents may create one when needed or asked.

Treat edits outside your current request as others' work. Never delete, revert, format, stage or commit them. Ask before stashing them for a commit. Follow [Git commits](.agents/skills/git-commits/SKILL.md) for branch names and messages.

Never write local agent memory outside the repository, even on request. With user consent, record only lasting, undocumented rules in tracked agent instructions.

## Tests

Load [testing](.agents/skills/testing/SKILL.md) before writing, changing, running or reviewing tests. Follow [Checking work](docs/testing.md#checking-work). Align `tests.md` with the OpenSpec diff and run `mise run test-change <change>`. Otherwise run affected tests directly. Documentation alone needs no tests. Only a person may start `mise run test`.

Fix causes of defects introduced by the change or preventing agreed behavior without asking. Update change artifacts too. Never weaken assertions, bypass checks or hide failures with retries. Increase timeouts only when operations need longer. Report repairs and verification separately from unrelated defects.

## Language in code

Commit English only, including code, comments, identifiers, logs, API strings, test assertions and commit messages. No other language anywhere in `backend/`. Uncommitted working notes outside code may use the user's language.

Only translated user content in these locations and the quoted example pairs in the communication skill are exempt. Keep keys, identifiers and filenames English except locale codes.

- [Website page copies and listed shared maps](website/AGENTS.md#language-exception)
- [README translations](assets/readme/AGENTS.md#language) and the six language-switcher labels in root `README.md`
- [Frontend dictionaries](docs/frontend-localization.md#dictionaries) in `frontend/src/shared/i18n/locales/<locale>.ts`. Look up keys in components. Keep everything else in English, including inline fallbacks, errors and `index.html`.

## Review hooks

Before finishing, run the formatter and linter for each affected directory and the relevant [tests](#tests). End the turn to trigger [automatic review](.agent-hooks/review_gate.py). Run `mise run review [<change>]` in the background only for missed hooks or a needed repeat. Apply the same rules to manual review.

- A blocker must identify a requirement or rule, a scenario and a consequence attributable to the change. Fix verified blockers without asking. Correct the delta spec when the implementation is right. Explain each rejection.
- **The `code-shape` check blocks completion** when changed code violates the rules for logical units, blank lines, naming or comments. The `minor` and `comment` categories in full review are optional.
- **A `baseline` finding** is a pre-existing issue outside the change's impact. Report it separately.
- **A `scope` finding** proposes changing the agreed scope. Report the trade-off in the summary and leave the decision to the user.
- After a full review blocks, including a failed preliminary check, finish again with one short line naming fixes and each rejection with its reason. Wait for acceptance before summarizing.
- After a quick check blocks, revise and show the plan again or give the summary for a finished change.

Summarize the result, decisions, checks, remaining work and next step. Skip the review history. Follow `openspec/config.yaml` for OpenSpec review reporting.

At the end of a numbered series and before claiming savings, compare the combined result with the original revision for the same scope. Show before and after line counts for implementation and test support separately. Include moves and pending work, exclude unrelated edits and keep individual budgets separate. Name removed mechanisms, surviving checks, deliberate losses, commands run and platforms verified. Explain comparison limits and omit unsupported savings.

## The best code is unwritten

Start with the outcome and guarantees the user needs. Verify external facts against reliable online sources. Before proposing or splitting work, check existing features, tests, manual workflows and external services. If they meet every guarantee, show how and stop. If a smaller scope would suffice, explain the savings and what the user would lose before implementing. Only the user can cut scope.

## Refactoring within a feature

Simplify within the agreed scope without asking. First remove unnecessary steps or state. Reuse nearby code that implements the same rule for the same inputs. Check the standard library and existing dependencies before adding code. Follow established project and industry practices where they fit. Extract an abstraction only when it simplifies existing callers.

Make the local changes needed for the requested behavior and applicable rules, including module and architecture rules. Finish that cleanup in the change without leaving suggestions for later. Leave unrelated defects alone even in the same file. Describe the scope and cost of a wider redesign and get the user's agreement before starting it.

## Naming

Before proposing names or writing code, read [code-shape](.agents/skills/code-shape/SKILL.md#naming) through the applicable sections. Name the domain and intent. Use `Get` for getters, questions for predicates and `is/can/has/should` for booleans. Load [api-design](.agents/skills/api-design/SKILL.md) before designing or changing HTTP operations.

## Code is split into logical units

Keep one concept per [file and function](.agents/skills/code-shape/SKILL.md#code-is-split-into-logical-units). Respect prescribed module groupings.

## Blank lines separate logical steps

Use [one blank line between steps](.agents/skills/code-shape/SKILL.md#blank-lines-separate-logical-steps), including in tests. [Comment](.agents/skills/code-shape/SKILL.md#comments-are-a-last-resort) only to explain reasons code cannot express. Never describe previous behavior. Only a test pinning an issue may cite its number.

State breaks to callers, schemas, configs or APIs in the plan. On approval delete the old code. No compatibility shims, aliases or fallbacks unless requested.

## Security

- Don't disable or weaken security checks to make a build pass. For genuine false positives, suppress explicitly with a documented reason (e.g. `.trivyignore`) and explain why in the PR.
- Pin every new GitHub Action to a full commit SHA with a `# vX.Y.Z` tag comment. No floating tags like `@v4` or `@main`.
- Workflows default to top-level `permissions: contents: read`. Elevate per-job only when justified.
- Keep Dockerfiles free of secrets, floating base-image tags and unjustified root. If root-at-start is required (PUID/PGID remap, volume chown, initdb), drop privileges with `gosu` before `exec`-ing the app.
- Never log secrets, tokens or credentials. Redact at the logger layer, not at call sites.

Keep the README security section consistent. Apply substantive README edits in English and all six translations.

## Documentation consistency

Keep agent instructions, `docs/`, READMEs and code comments consistent with the code and each other. Search for every affected reference and update it in the same task. Report unrelated contradictions separately. OpenSpec manages its own consistency.

State rules once and link elsewhere. Reserve tracked `AGENTS.md` files and repository-owned skills for lasting agent behavior. Keep inventories, internals and usage in source, comments, API contracts or program READMEs. Dependency selections belong in manifests, locks and bundle records.

Shared guides in `docs/` explain procedures, [terms](docs/glossary.md), [boundaries, invariants and reasons](docs/architecture.md). Preserve actionable commands, access rules, security exceptions, recovery limits and bounds of support and verification.

OpenSpec specs own product behavior and acceptance criteria. Change artifacts hold individual decisions and verification. Review behavior belongs in the [hook docstring](.agent-hooks/review_gate.py), hook prompts and proposal-review and implementation-review specs.

## OpenSpec

Use `openspec-propose` to write specs or change artifacts and `openspec-update-change` to edit finished changes. After regenerating skills, recover customizations from the last committed versions. Restore Humanizer and Environment preflights, [explore discussion guidance](.agents/skills/openspec-explore/SKILL.md#discussing-a-task-in-explore) in place of automatic proposals, and archive prerequisite and destination checks before sync with the move to the checked path in step 5.

A pack request in any language authorizes these steps without further confirmation.

1. If any task in `tasks.md` is unchecked, name the unchecked tasks and change nothing.
2. Follow [archive](.agents/skills/openspec-archive-change/SKILL.md), checking prerequisites and destination before sync or any write. Choose "Sync now" if main specs need deltas, otherwise "Archive now".
3. Commit the implementation, main specs and archived change together, excluding others' work. Never push on pack.
4. In a linked worktree also merge into local `develop` in its checkout. Resolve conflicts and retest affected packages. Only ask about critical conflicts that code and specs cannot settle or others' uncommitted changes blocking the merge. Abort any active merge before asking.

### Environment check before a change

Run `mise run doctor` once before any other workflow step for each request to write or edit change artifacts or apply a change. Omit `--client` to check your own client. In Codex request execution outside the sandbox so the check can read hook state.

If it cannot run or exits nonzero, stop without making changes. Show the output and wait until it passes or the user says to proceed. Never switch clients or bypass the failure.

### Decisions during apply

Investigate and decide routine questions within scope, including [repairs](#tests). Check the conversation and repository before asking. Ask only when progress requires information, authorization or a decision only the user can supply.

When a decision is both difficult and consequential, the agent seeks advice through a separate read-only instance of its active review client. That instance uses the client's review profile for full reviews and the [native invocation and child restrictions](.agent-hooks/review_gate.py) documented with the review hooks. The agent considers the advice and makes the decision. If consultation fails, it decides from available evidence, reports that no advice was received and never switches clients.
