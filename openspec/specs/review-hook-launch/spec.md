# review-hook-launch Specification

## Purpose

Runs Databasus automatic and manual review gates natively through the OpenCode `databasus.review-gate` server plugin so turns and manual reviews stay reliable, capped at 350,000 context tokens, strictly read-only, and loud on failure.

## Requirements

### Requirement: The review plugin runs pinned repository tools via mise
Every internal check that invokes `python3` (`scripts/test_plan.py`) or `openspec` (`status`, `validate --strict`) SHALL run through `mise` (located on `PATH` or `~/.local/bin/mise`) with `MISE_EXEC_AUTO_INSTALL=false`. Missing `mise` or missing pinned tools MUST fail the check instead of falling back to system binaries or auto-installing.

#### Scenario: OpenCode started outside a login shell
- **WHEN** OpenCode starts outside a login shell without `mise` activated and a turn finishes
- **THEN** the plugin locates `mise` and runs the pinned Python and OpenSpec versions without auto-installing

#### Scenario: A pinned version or mise is missing
- **WHEN** `mise` or a pinned tool version is unavailable
- **THEN** no installation starts, no unpinned fallback runs, the review is not accepted, and the error points to `mise run doctor`

### Requirement: Automatic review uses OpenCode idle hooks and synthetic continuation
The plugin SHALL intercept finished working turns via `ctx.session.hook("experimental.idle")`, defer while session-owned background work is running, and return blocking feedback via `ctx.session.synthetic()` without resetting the user prompt or Git snapshot. When a repeat limit stops review, the plugin SHALL relay the failure once via `ctx.session.synthetic()` without looping.

#### Scenario: Blocking feedback continues the same turn
- **WHEN** an automatic review gate blocks a turn and sends feedback via `ctx.session.synthetic()`
- **THEN** the agent continues the turn with the feedback while the original user request and Git snapshot remain intact

#### Scenario: Repeat limit reports remaining blockers without looping
- **WHEN** a review gate hits its stall or total repeat limit
- **THEN** the plugin relays the remaining blockers once and releases the session on the next idle

### Requirement: The plugin caps model context and injects communication rules
The plugin SHALL cap `limit.context` and `limit.input` at 350,000 tokens for every model via `ctx.model.transform` without enlarging smaller models. In fresh and compacted contexts, the plugin SHALL remind the agent to load `.agents/skills/humanizer/SKILL.md`.

#### Scenario: Context cap applies to large models only
- **WHEN** OpenCode exposes a model with a 1,000,000-token context window and another with a 128,000-token window
- **THEN** the plugin caps the large model at 350,000 tokens and leaves the 128,000-token model unchanged

#### Scenario: Session starts or compacts
- **WHEN** a session starts or its message history compacts
- **THEN** the plugin injects the reminder to load `.agents/skills/humanizer/SKILL.md` before other actions

### Requirement: mise run doctor verifies OpenCode, plugin readiness and the development environment
`mise run doctor` SHALL check `git`, `openspec`, `opencode`, `/api/info`, the diagnostic RPC (`POST /api/rpc/review-gate/doctor` without paid LLM calls), required MCP server connections (`chrome-devtools` and `host-browser`), and model availability, then always run `scripts/environment/development_environment_check.py`.

#### Scenario: Every check passes
- **WHEN** OpenCode, the plugin RPC, both MCP servers, models and all development environment prerequisites are healthy
- **THEN** `mise run doctor` prints both reports without making paid LLM calls and exits with code 0

#### Scenario: Plugin or tool problem alongside broken environment
- **WHEN** the plugin RPC or an MCP check fails and a development environment prerequisite is also missing
- **THEN** `mise run doctor` prints both reports in one run and exits with a non-zero code

### Requirement: Reviewer execution is strictly read-only and non-recursive
Reviews SHALL run in ephemeral child sessions using `.opencode/agents/reviewer.md`, which denies `*` by default and allows only `read`, `glob`, `grep`, `review_diff` and `submit_review`. Working agents SHALL be denied `submit_review` and `review_diff`, while `ctx.permission.hook("evaluate")` converts `ask` to `allow` for non-reviewer agents. `review_diff` SHALL validate revisions and paths to prevent Git flag injection.

#### Scenario: Reviewer finishes with valid structured submission
- **WHEN** the `reviewer` child session calls `submit_review` with a schema-valid payload
- **THEN** the plugin records the verdict and removes the temporary child session

#### Scenario: Reviewer omits submission or violates schema
- **WHEN** a `reviewer` child session ends without calling `submit_review` or submits invalid fields
- **THEN** the review is not accepted, the child session is removed, and the agent receives the error

#### Scenario: Reviewer times out or plugin restarts
- **WHEN** a `reviewer` child session exceeds its timeout or survives a server restart
- **THEN** the plugin interrupts and removes the child session without accepting the review

### Requirement: Review state is isolated by worktree and review profile
Request snapshots and per-request gate state SHALL be stored under `git rev-parse --git-path opencode-review` keyed by session ID. Quick and full review acceptance SHALL incorporate review profile identity (provider, model, effective variants, prompt and schema digests, and execution policy version), and `mise run review` SHALL share state with automatic review.

#### Scenario: Profile changes invalidate prior acceptance
- **WHEN** a review runs with a different model, variant or prompt/schema digest from the stored state
- **THEN** it reruns rather than reusing prior acceptance or restricting to previous findings

#### Scenario: Manual findings reach the next automatic review
- **WHEN** `mise run review` stores findings and the agent fixes them and finishes its turn with the same profile
- **THEN** automatic review repeats over those findings and subsequent edits

### Requirement: Review follows the complete active request
While a turn stays active in a session, automatic quick and full reviews except proposal clarity SHALL receive the current request's user messages in order with `HEAD` and `develop` revisions observed at each submission and at review. Synthetic review feedback MUST NOT become user instructions or reset the Git snapshot.

#### Scenario: Follow-up correction in the same turn
- **WHEN** the user sends a follow-up restriction during an active turn
- **THEN** reviewers see both user messages in order and apply later restrictions prospectively without losing the initial edit scope

### Requirement: Automatic reviewers see the discussion behind a decision

Only proposal requirements and proposal and implementation simplification SHALL receive the session transcript in automatic full reviews, including repeats. Include user and public assistant text in chronological order, including turns before compaction. Omit tools, reasoning, system and synthetic messages, and mask detected credentials. The transcript MUST NOT change the current request's edit boundary or be saved in review state.

#### Scenario: The user rejects a suggestion before compaction

- **WHEN** the assistant suggests a restart, the user declines, the session compacts and the user asks for a proposal
- **THEN** requirements and simplification can distinguish the suggestion from the decision and see the latest request
- **AND** quick and other technical reviewers receive the current request without earlier turns
- **AND** the clarity reviewer receives only its document assignment

#### Scenario: Part of the conversation is missing

- **WHEN** earlier messages cannot be retrieved or the review input budget cannot fit the transcript
- **THEN** mark the omission and keep recent messages in order
- **AND** never treat missing context as evidence either of agreement or of a violation
