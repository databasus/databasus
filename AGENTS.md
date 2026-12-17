# Databasus — Agent Rules and Guidelines

Apply these rules throughout the repository. Before editing, read each applicable module guide once. Its rules supplement this file.

- [Backend and verification agent](backend/AGENTS.md)
- [Frontend](frontend/AGENTS.md)
- [Website](website/AGENTS.md)
- [README translations](assets/readme/AGENTS.md)

See [architecture](docs/architecture.md) for boundaries, data and API contracts, the [glossary](docs/glossary.md) for terms and `openspec/specs` for product behavior. Follow the guides for [dependency upgrades](docs/how-to-upgrade-deps.md), [frontend design](docs/frontend-design.md) and [localization](docs/frontend-localization.md).

## Mandatory communication skill

Every agent, including each subagent, must read the entire [how-to-communicate skill](.agents/skills/humanizer/SKILL.md) before the first message or action in each context, including after compaction. Load it explicitly once per context regardless of automatic selection.

Apply embedded mode to all prose, including plans, reviews, commits and OpenSpec artifacts. Draft and audit privately. Preserve facts, limitations, technical meaning, required formats and exact identifiers. Reply in the user's language at the depth the question needs. Commit only English content except where [Language in code](#language-in-code) permits translations.

## Development environment

Work in an [Ubuntu VM](docs/how-to-setup-vm.md) or on a remote Ubuntu server. Run [pinned mise tasks](mise.toml) from any repository directory. Edit skills in `.agents/skills/`.

| Command | Purpose |
|---|---|
| `mise run run` | Start the local stack with fixtures and a seeded account |
| `mise run lint` | Lint the entire project without changing files |
| `mise run verify-deps` | Check known dependency pins, coordinated versions and local client hashes without changing the checkout |
| `mise run format` | Format the entire project |
| `mise run doctor` | Check the review client, hooks and machine prerequisites |
| `goose -dir backend/migrations create <name> sql` | Create a migration |
| `goose -dir backend/migrations up` (or `down`), from a shell with mise activated | Apply or roll back migrations on the dev database. goose reads `GOOSE_DRIVER` and `GOOSE_DBSTRING` from the environment. The server also applies migrations itself at startup |
| `mise run generate-api` | Regenerate the servers, the test clients and the frontend types from `backend/api/*.yaml` |

### Code search and navigation

Search text with `rg`. Use LSP for definitions, references, callers and diagnostics. Without an LSP tool, use the `gopls` CLI for Go and `pnpm --dir frontend typecheck` for TypeScript. Install frontend dependencies with `pnpm install` in `frontend/`. Check shell scripts with `shellcheck`.

### Running commands

Run tests, linters and builds as ordinary foreground commands, so the user sees which command runs and that the agent is working.

A backend, frontend or other long-lived process the agent started to check its work is stopped before the task ends. Long-lived processes the user wants running are started by the user.

### Several agents, one machine

Stay in the starting checkout. The main agent needs an explicit user request to create a worktree. A background agent may create one when needed or asked.

Never prune Docker. Stop the shared test PostgreSQL server only for [crash recovery](docs/testing.md#isolation) with no active run.

## Tests

Load the [testing skill](.agents/skills/testing/SKILL.md) before writing, changing, running or reviewing tests. Follow [Checking work](docs/testing.md#checking-work) for selection and verification.

- Keep `tests.md` aligned with the OpenSpec diff and run `mise run test-change <change>`.
- Outside OpenSpec, run affected tests directly. Documentation alone needs no test run.
- Only a person may start `mise run test`.

Fix defects caused by the change or preventing agreed behavior without asking. Update the implementation and change artifacts as needed. Fix the cause without weakening assertions, bypassing checks or hiding failures with retries. Increase timeouts only for operations that need longer. Report repairs and verification, and list unrelated defects separately.

When you design or change an HTTP operation, load the [api-design skill](.agents/skills/api-design/SKILL.md) first.

## Checking the app in a browser

When you start the app or look at its pages, load the [run-app skill](.agents/skills/run-app/SKILL.md) first. It says when to reuse, start and stop the app and how to sign in.

Check your own work through the `chrome-devtools` MCP server. Use `host-browser`, the user's own browser, only when the user asks.

## Language in code

**English only in code, comments, identifiers, log messages, API strings, test assertions and commit messages.** No other language inside `backend/` at all.

Translated end-user content is allowed in six places and nowhere else:

- the website page copies (`website/app/[lang]/*/content/<locale>.tsx`)
- the README translations (`assets/readme/README.<locale>.md`)
- the six language-switcher labels in the root `README.md`
- the frontend interface dictionaries (`frontend/src/shared/i18n/locales/<locale>.ts`)
- the shared website locale maps listed in [`website/AGENTS.md` - Language exception](website/AGENTS.md#language-exception)
- the quoted example pairs in the [how-to-communicate skill](.agents/skills/humanizer/SKILL.md), which model conversation output rather than documentation prose

Even there, file names (locale codes aside), identifiers, dictionary keys and commit messages stay English.

The dictionaries are the only target-language text anywhere under `frontend/`, `index.html` included. Every other file there stays English, fallback copy and error messages included. A component renders a translation by looking up a key, never by holding the translated string itself.

A temporary working document the agent writes for the user outside code, such as a plan, an analysis or draft notes, may be in the language the user speaks while it stays uncommitted. It is translated to English before it is committed.

## Review hooks

Before finishing, run the formatter and linter for each affected directory and the relevant [tests](#tests). End the turn to trigger [automatic review](.agent-hooks/review_gate.py). Run `mise run review [<change>]` in the background only for missed hooks or a needed repeat. Apply the same rules to manual review.

- A blocker must identify a requirement or rule, a scenario and a consequence attributable to the change. Fix verified blockers without asking. Correct the delta spec when the implementation is right. Explain each rejection.
- **The `code-shape` check blocks completion** when changed code violates the rules for logical units, blank lines, naming or comments. The `minor` and `comment` categories in full review are optional.
- **A `baseline` finding** is a pre-existing issue outside the change's impact. Report it separately.
- **A `scope` finding** proposes changing the agreed scope. Report the trade-off in the summary and leave the decision to the user.
- After a full review blocks, including a failed preliminary check, finish again with one short line naming fixes and each rejection with its reason. Wait for acceptance before summarizing.
- After a quick check blocks, revise and show the plan again or give the summary for a finished change.

Summarize the result, decisions, checks, remaining work and next step. Skip the review history. Follow `openspec/config.yaml` for OpenSpec review reporting.

## The best code is unwritten

Start with the outcome and guarantees the user needs. Verify external facts against reliable online sources. Before proposing or splitting work, check existing features, tests, manual workflows and external services. If they meet every guarantee, show how and stop. If a smaller scope would suffice, explain the savings and what the user would lose before implementing. Only the user can cut scope.

## Refactoring within a feature

Simplify within the agreed scope without asking. First remove unnecessary steps or state. Reuse nearby code that implements the same rule for the same inputs. Check the standard library and existing dependencies before adding code. Follow established project and industry practices where they fit. Extract an abstraction only when it simplifies existing callers.

Make the local changes needed for the requested behavior and applicable rules, including module and architecture rules. Finish that cleanup in the change without leaving suggestions for later. Leave unrelated defects alone even in the same file. Describe the scope and cost of a wider redesign and get the user's agreement before starting it.

## Other agents' changes in the working tree

Several agents sometimes work in one branch at once. A file or change the agent did not create within the current request belongs to someone else. Never delete, revert, format, stage or commit someone else's changes. If they must be moved aside with `git stash` before a commit, ask the user first.

## Agent memory

The agent writes nothing to its local memory outside the repository, such as `~/.claude/projects/*/memory` or Codex's `~/.codex/memories`: no rules, preferences, facts or notes, even when the harness or the user asks it to remember something. Other agents and people cannot read that memory, and it drifts from the repository rules.

A rule or preference that must outlive the session goes, with the user's consent, into an `AGENTS.md` file or a repository skill. Even that is rarely needed: most of what an agent wants to remember is already in the code, the docs or git history, or matters only to the current task. Before proposing such a record, check that it is a lasting rule that is not written down yet.

## Naming

Names state intent, not mechanism. The rules below go beyond Go and TypeScript idiom, so the reviewers hold code to them:

- Booleans take an `is`, `can`, `has` or `should` prefix: `isSidebarOpen`, not `sidebarOpen`.
- State that holds the entity currently being acted on names that entity: `selectedDatabaseId`, not `selectedId`.
- Test variables are named after the domain, never `got`, `want` or `expected`: `persistedAgent`, not `got`.
- A loop variable takes the domain word: `for _, storage := range listedStorages`, not `for _, s := range listed`. Single letters stay only inside trivial one-line lambdas.
- Client code keeps the domain words of the API: if the API says `agent`, the client does not call it `worker`.

Short names stay where the convention is well established: Go receivers (`s *NotifierService`), `ctx` and the JS/TS error catch `catch (e)`.

## Functions, methods and types

Python named functions and methods declare parameter and return types, including tests, fixtures and callbacks. Use concrete collection values and structured records. Validate external dynamic values before exposing their typed shape. Do not bypass checking with unrestricted dynamic annotations or blanket suppressions. A necessary suppression names a specific rule and explains the external limitation. [Python quality checks](docs/testing.md#python-quality-checks) describes verification.

- Getters take a `Get` prefix and name the entity, even though Go idiom omits it: `GetWorkspace`, not `Workspace`. Constructors stay `New...`, and a getter that returns a bool is a predicate.
- A predicate reads as a question: `IsAborted(id)`, not `AbortedContains(id)`.
- The name states everything the unit does, or the unit is split: `repairAndSaveConfigForBackupType`, not `saveConfigForBackupType` for a method that also repairs the row.
- Four or more parameters, or two adjacent parameters of one type, become a named struct: `SpawnSpec`, not `spawn(name, image string, ...)`.
- A type name is neither generic nor stuttering: not `Helper` or `Processor`, not `container.ContainerManager`. When the only honest name stutters, the variable carries the noun: `containerManager := container.NewManager(...)`.

## Code is split into logical units

Keep one concept per file, together with its private helpers. Split independently reusable, testable or changeable parts into their own files. Split a file or function whose accurate name needs "and", regardless of length.

Name files in domain terms, never `utils`, `helpers`, `common`, `types` or `misc`. Mirror the source file in its test. Follow [architecture](docs/architecture.md) for placement and respect prescribed groupings in architecture and module guides. These groupings take precedence. Keep the public contract in `module.go`, package errors in `errors.go`, enums beside their entities and each role in its role file.

## Blank lines separate logical steps

Use a single blank line to separate logically distinct steps in functions, top-level scripts and other code blocks. Typical steps include setup, validation, main work and return. Separate independent branches and guards from the surrounding steps. Keep statements that form one step together, including a call and its immediate error check. This applies to all code, including tests, where setup, execution and assertions form distinct steps.

Avoid blank lines after every statement, at body boundaries or within a statement. Never stack blank lines. Keep functions of five lines or fewer together. If spacing cannot clarify a body, extract a function instead of labeling steps with comments.

## Comments are a last resort

Prefer clear names and smaller functions. Comment only to explain a reason the code cannot express, such as a business rule, cross-system constraint, algorithm, optimization or relevant architecture or spec reference. Never narrate steps or restate names, including in tests.

## No issue numbers in production code

Keep issue numbers out of code, comments and errors. Only a test pinning a specific issue's behavior may cite it.

## No "how it was" comments, no unrequested backward compatibility

Don't write comments that explain previous behavior ("used to be X", "was renamed from Y", "kept for legacy callers"). Code shows the current state; history lives in git.

Don't preserve backward compatibility unless the user asks for it. No deprecation shims, no aliases, no fallbacks for the old shape.

When planning a change that would break existing callers, schemas, configs or APIs, call out the break explicitly in the plan. If the user approves it, delete the old code outright. Do not leave a transition layer behind.

## Security

- Don't disable or weaken security checks to make a build pass. For genuine false positives, suppress explicitly with a documented reason (e.g. `.trivyignore`) and explain why in the PR.
- Pin every new GitHub Action to a full commit SHA with a `# vX.Y.Z` tag comment. No floating tags like `@v4` or `@main`.
- Workflows default to top-level `permissions: contents: read`. Elevate per-job only when justified.
- Keep Dockerfiles free of secrets, floating base-image tags and unjustified root. If root-at-start is required (PUID/PGID remap, volume chown, initdb), drop privileges with `gosu` before `exec`-ing the app.
- Never log secrets, tokens or credentials. Redact at the logger layer, not at call sites.

The README's `🛡️ Security & reliability engineering` section is the public-facing version of these practices. Keep both consistent if substance changes. That section, like the rest of `README.md`, exists in 7 languages. A substantive edit lands in the English file and in all six `assets/readme/README.<locale>.md` copies.

## Documentation consistency

Keep agent instructions, `docs/`, READMEs and code comments consistent with the code and each other. Search for every affected reference and update it in the same task. Report unrelated contradictions separately. OpenSpec manages its own consistency.

State each rule once and link to it elsewhere. Keep lasting agent behavior in tracked `AGENTS.md` files and repository-owned skills. Ordinary features rarely change instructions. Generated `openspec-*` skills follow [OpenSpec](#openspec).

| Information | Owner |
|---|---|
| Inventories, internal structure, algorithms and usage | Source, generated API or local README |
| Boundaries, invariants and reasons | [Architecture](docs/architecture.md) |
| Terms and shared procedures | [Glossary](docs/glossary.md), relevant guide in `docs/` or program README |
| Dependency selections | Manifests, locks and bundle records |
| Product behavior and acceptance criteria | OpenSpec specs |
| Decisions and verification for one change | Change artifacts |
| Review hooks | [Review gate](.agent-hooks/review_gate.py), `.agent-hooks/*-prompt.md`, `openspec/specs/proposal-review` and `openspec/specs/implementation-review` |

Keep implementation details with their owner. Use concrete names or commands in shared guides when they clarify a boundary, identify a source or make a procedure actionable. Preserve reasons, security exceptions, access rules, recovery limits and the bounds of support and verification when shortening.

## OpenSpec

OpenSpec generates the `openspec-*` skills for all agents working in this repository. After regenerating the skills, restore the hand-written "Humanizer preflight" and "Environment preflight" sections. In `openspec-explore`, restore the reference to [Discussing a task in explore](#discussing-a-task-in-explore) in place of the instruction to always create a proposal.

In `openspec-archive-change`, also restore the prerequisite and destination checks before sync and the move to the checked path in step 5. Recover these edits from the last committed skill before regeneration.

A request to write a spec, write up a change or write its artifacts goes through the `openspec-propose` skill. An edit to a finished change goes through `openspec-update-change`. This way the change gets every artifact in OpenSpec format at once.

When the user asks to pack a change, in any language, the agent works in this order:

1. It checks that every task in the change's `tasks.md` is checked. If one is not, it changes nothing and names the unchecked tasks.
2. It follows the [archive skill](.agents/skills/openspec-archive-change/SKILL.md), including its prerequisite and destination checks before sync or any write. The pack request answers the sync prompt with "Sync now" when the main specs need the delta specs and "Archive now" when they are already synced.
3. It commits the implementation, the main specs and the archived change in one commit per the [Git commits skill](.agents/skills/git-commits/SKILL.md). The commit leaves out changes the agent did not make, per [Other agents' changes in the working tree](#other-agents-changes-in-the-working-tree). The agent does not push.

The request is the user's consent to the sync and to that commit, so the agent asks about neither again.

In a linked worktree, the pack also merges the commit into the local `develop` branch, and the request is consent to that too:

- Run the merge in the checkout that holds `develop`. Git cannot move a branch checked out elsewhere.
- Resolve conflicts by your own judgment, then rerun the tests of the packages they touched.
- Ask the user only about a critical conflict that the code and specs do not settle, or when another agent's uncommitted changes block the merge. Abort the merge before asking.

### Environment check before a change

Run `mise run doctor` once before any other workflow step for each request to write or edit change artifacts or apply a change. Omit `--client` to check your own client. In Codex request execution outside the sandbox so the check can read hook state.

If it cannot run or exits nonzero, stop without making changes. Show the output and wait until it passes or the user says to proceed. Never switch clients or bypass the failure.

### Decisions during apply

Investigate and decide routine questions within scope, including [repairs](#tests). Check the conversation and repository before asking. Ask only when progress requires information, authorization or a decision only the user can supply.

When a decision is both difficult and consequential, the agent seeks advice through a separate read-only instance of its active review client. That instance uses the client's review profile for full reviews and the [native invocation and child restrictions](.agent-hooks/review_gate.py) documented with the review hooks. The agent considers the advice and makes the decision. If consultation fails, it decides from available evidence, reports that no advice was received and never switches clients.

### Discussing a task in explore

If the task needs no OpenSpec change, explain why as soon as that becomes clear. Recommend direct implementation after leaving explore and let the user decide.

1. Explain the problem, who benefits and the scope in plain language.
2. Describe current behavior. Introduce terms before using them and explain any quoted code.
3. Show the proposed behavior with an ASCII diagram and a short walkthrough.
4. Settle technical choices with a clear best answer. Explain each decision and what the alternative would break.
5. Give observable acceptance criteria and tests.
6. Name the documents that will change.

End with one question at a time about user decisions such as product rules or [scope](#the-best-code-is-unwritten).

## Committing

Follow the [Git commits skill](.agents/skills/git-commits/SKILL.md) for commit messages and branch names.
