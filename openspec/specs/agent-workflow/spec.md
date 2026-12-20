# agent-workflow Specification

## Purpose
Defines how an agent finishes work in this repository: it refactors the code it touches instead of listing suggestions, reports the result rather than the review history, packs a finished change into one commit on request, keeps the user able to see and stop what it runs, and keeps lasting rules where every agent and person can read them.

## Requirements

### Requirement: The agent refactors touched code within the change

The agent SHALL prefer deletion and reuse, and make the local changes needed for the requested behavior and applicable rules. It SHALL extract an abstraction only when existing callers become simpler. Unrelated repairs stay outside the change. Wider refactoring requires the user's agreement on scope and cost. The summary MUST NOT defer necessary local cleanup as suggestions.

#### Scenario: Duplicated code in a touched function
- **WHEN** a nearby helper already implements the same rule for the same inputs
- **THEN** the agent uses it in the change without leaving that cleanup for later

#### Scenario: A rework beyond the change
- **WHEN** a broader redesign would also change unrelated callers
- **THEN** the agent leaves it out and describes its cost for the user to decide

### Requirement: The user summary describes the result, not the review
After a review hook blocked the turn and the agent fixed or rejected the findings, the summary the user reads SHALL describe the final state of the result: what was done, which decisions were made, which checks passed, what remains and the next step. The summary MUST NOT retell review rounds, resolved findings or fixes. After full implementation review, state acceptance and report any outstanding advice or decisions. After a quick check blocks a finished change, the agent's next reply SHALL be such a summary. After a quick check blocks a plan, the agent SHALL revise the plan and show it again. After a full review blocks the turn, whether a reviewer found problems or a check before the reviewers failed, the agent's next reply SHALL be one short line about its fixes that names every rejected finding with the reason, because the repeat review reads that reply; the summary comes once the full review accepts the result.

#### Scenario: The diff check blocks a turn
- **WHEN** the diff check blocks the turn because a test is missing, and the agent adds the test and finishes the turn again
- **THEN** the agent's reply is a summary of the finished work for the user and does not mention the diff check or its finding

#### Scenario: A quick check blocks a plan
- **WHEN** the necessity check blocks a plan the agent submits through ExitPlanMode
- **THEN** the block text asks the agent to revise the plan and show it again, not to write a summary of a result

#### Scenario: The full implementation review blocks a turn
- **WHEN** the full implementation review blocks the turn with two findings, and the agent fixes one and rejects the other
- **THEN** the agent's reply is one short line that names the fix and the rejected finding with its reason

#### Scenario: A linter fails before the full review
- **WHEN** the backend linter fails before the full implementation review starts its reviewers, and the agent fixes the lint error
- **THEN** the agent's reply is one short line about the fix

### Requirement: The pack command archives and commits a finished change
A pack request in any language authorizes sync and one commit without further confirmation. Before writing, the agent SHALL verify that every task is checked, all declared prerequisites are archived and the normalized archive destination is free. If a check fails, the agent SHALL name unchecked tasks or other obstacles and leave the working tree and history unchanged.

Once these checks pass, the agent SHALL sync the delta specs into the main specs, archive the change and commit the implementation, main specs and archive together using the repository’s commit format. The agent MUST NOT include edits it did not make within the user’s requests or push the commit.

In a linked worktree, the agent SHALL also merge the pack commit into the local `develop` branch. The request SHALL count as consent to that merge. The agent SHALL resolve conflicts itself and rerun the tests of the packages they touched. It SHALL ask the user only about a critical conflict that the code and specs do not settle, or when another agent's uncommitted changes block the merge, and SHALL abort the merge before asking.

#### Scenario: Pack a finished change
- **WHEN** all tasks are checked, all prerequisites are archived, the archive destination is free and the user writes "pack"
- **THEN** the main specs contain the change's requirements, the change sits in the archive, and one new commit holds the code, the specs and the archive, with nothing pushed

#### Scenario: Pack an unfinished change
- **WHEN** a change has two unchecked tasks and the user writes "pack"
- **THEN** the main specs, the change directory and the Git history stay as they were, and the agent names the two unchecked tasks

#### Scenario: Another agent's edit in the working tree
- **WHEN** the user requests packing, task, dependency and destination checks pass, and the working tree holds an unrelated edit
- **THEN** the commit leaves that edit out, and it stays uncommitted in the working tree

#### Scenario: Pack in a linked worktree
- **WHEN** all tasks are checked, all prerequisites are archived, the archive destination is free and the user writes "pack" in a linked worktree
- **THEN** the local `develop` branch contains the pack commit, with nothing pushed

#### Scenario: A merge conflict the code resolves
- **WHEN** merging the pack commit into `develop` conflicts and the code and the specs show the right result
- **THEN** the agent resolves the conflict without asking the user and reruns the tests of the packages the conflict touched

#### Scenario: A critical conflict with no clear answer
- **WHEN** merging the pack commit into `develop` hits a critical conflict that neither the code nor the specs settle
- **THEN** the agent aborts the merge, `develop` stays as it was, and the agent asks the user

### Requirement: Archive a numbered series

Agent-driven archive and pack SHALL check dependency order and refuse collisions before sync or any write. Strip the leading number only for declared series members at the destination. Preserve dates, ordinary names and each operation’s existing prerequisites and sync rules. Only pack authorizes a commit and applicable local merge.

#### Scenario: A prerequisite is still active
- **WHEN** a later member is ready but an earlier change it depends on remains active
- **THEN** archive and pack identify the prerequisite and leave both changes and the main specs untouched

#### Scenario: Stable archive name
- **WHEN** the user archives or packs 02-orders-api after its prerequisites are archived and the destination check passes
- **THEN** its dated archive ends in orders-api and active siblings keep their names

#### Scenario: Standalone archive
- **WHEN** the user requests archive alone and all archive checks pass
- **THEN** the normalized archive is created without a commit or merge

#### Scenario: Archive collision
- **WHEN** that day's destination already exists
- **THEN** the agent reports the collision and leaves the archive, active change, main specs and history untouched

### Requirement: The user sees and owns what the agent runs
The agent SHALL run tests, linters and builds as ordinary foreground commands, so the user sees which command runs and that the agent is working. When the agent starts the backend, the frontend or another long-lived process to check its work, it SHALL stop that process before it finishes the task. Long-lived processes the user wants running are started by the user.

#### Scenario: The agent runs package tests
- **WHEN** the agent runs the tests of a backend package
- **THEN** the command runs in the foreground of the agent's console, not as a background task

#### Scenario: The agent started the frontend dev server
- **WHEN** the agent started the frontend dev server to check a page
- **THEN** the dev server is no longer running when the agent hands the task over

### Requirement: Lasting rules live in the repository
The agent MUST NOT write rules, preferences or facts to its local memory outside the repository. A rule or preference that must outlive the session SHALL go, with the user's consent, into an `AGENTS.md` file or a repository skill, where every agent and person working in the repository reads it.

#### Scenario: The user states a lasting preference
- **WHEN** the user says that every future change should do something a certain way
- **THEN** the agent proposes the edit to `AGENTS.md` or a skill and writes nothing to its local memory

### Requirement: Every repository skill has one source file
Every skill of the repository, including the generated `openspec-*` skills, SHALL have one source file under `.agents/skills/`. Claude Code SHALL load it through `.claude/skills`, a symlink to that directory, and Codex SHALL load it from `.agents/skills/` itself, so both clients read the same file and no copy can drift from the source.

#### Scenario: The commit skill in Claude Code
- **WHEN** Claude Code lists the skills it can load in this repository
- **THEN** the list contains the Git commits skill, read from `.agents/skills/git-commits/SKILL.md`

#### Scenario: The apply skill in Codex
- **WHEN** Codex lists the skills it can load in this repository
- **THEN** the list contains the OpenSpec apply skill, read from `.agents/skills/openspec-apply-change/SKILL.md`

### Requirement: The agent can see and drive the local app

The repository SHALL register two browser automation servers for Claude Code and Codex. With either, an agent opens pages and reads what the page shows, including a screenshot, the page structure, console messages and network requests. It also clicks, types and navigates. Both clients SHALL start each server from the repository configuration with the same command.

- `chrome-devtools` is the agent's own browser. It SHALL drive the Chromium build that Playwright installs inside the development machine for the Playwright version the frontend pins. When several builds are installed, it SHALL use the newest. When none is installed, the server SHALL not start and SHALL print the command that installs it. Each agent session SHALL get its own temporary browser profile, which is discarded when the session's browser closes, so that two sessions running at once do not block each other and no sign-in carries over between sessions.
- `host-browser` is the developer's own Chrome on the host. It SHALL attach to that browser through port 9222 forwarded from the host into the development machine. It SHALL start even while the port is unreachable and report the failed connection only when a tool is used.

The agent SHALL check its own work through `chrome-devtools`. It SHALL use `host-browser` only when the user asks for it.

The repository SHALL hold a skill that tells the agent how to check the app in the browser:

- When the backend and frontend ports already answer from a `mise run run` started in the agent's own worktree, the agent uses that app.
- When they answer from another worktree, the agent leaves that app running, does not run the browser check, and tells the user the check was skipped because the running app serves another worktree's code.
- When only one of the two ports answers, the agent does not start `mise run run` and does not run the browser check. It tells the user which port is held and that the check was skipped.
- When neither port answers, the agent starts `mise run run` without its interactive window and stops it before it finishes the task, leaving neither port held.
- When the agent's own browser is not installed, the agent installs it with the commands of the VM setup guide. When that needs an administrator password, it skips the browser check and tells the user.
- The agent signs in with the seeded dev account.
- When the app of the agent's own worktree lacks the dev account or a seeded database, the agent reruns the seed command against it instead of creating the items by hand.

A browser check SHALL add to the tests a task names and SHALL NOT replace them.

#### Scenario: Agent checks a page with no app running

- **WHEN** an agent needs to see a page and nothing answers on the backend and frontend ports
- **THEN** the agent starts `mise run run` without its interactive window, signs in as the dev account, opens the page and reads what it shows
- **AND** no process of that run remains when the agent hands the task over

#### Scenario: The developer's app runs in the same worktree

- **WHEN** an agent needs to see a page and the running app was started in the agent's own worktree
- **THEN** the agent uses that app and leaves it running when it hands the task over

#### Scenario: The running app belongs to another worktree

- **WHEN** an agent needs to see a page and the running app was started in another worktree
- **THEN** the agent does not stop that app and does not open the page
- **AND** the agent tells the user that the browser check was skipped because the app serves another worktree's code

#### Scenario: Only one port answers

- **WHEN** an agent needs to see a page, the frontend port answers and the backend port does not
- **THEN** the agent does not start `mise run run` and does not open the page
- **AND** the agent tells the user that the frontend port is held and the browser check was skipped

#### Scenario: A seeded database is missing

- **WHEN** an agent uses the app of its own worktree and the WAL-streaming database is missing from it
- **THEN** the agent reruns the seed command, and the database appears with backups switched on

#### Scenario: Two agents use the browser at once

- **WHEN** two agent sessions open the browser at the same time
- **THEN** both browsers start, each with its own empty profile

#### Scenario: Codex opens a page

- **WHEN** Codex is started in the repository
- **THEN** it lists the same browser servers Claude Code uses, each started by the same command

#### Scenario: Agent checks its own work

- **WHEN** an agent checks a page it changed and the user has not asked for their browser
- **THEN** the agent opens the page in the Chromium that Playwright installed in the development machine
- **AND** no tab opens in the developer's Chrome

#### Scenario: The user asks the agent to use their browser

- **WHEN** remote debugging is on in the developer's Chrome, port 9222 is forwarded into the development machine, and the user asks the agent to use their browser
- **THEN** the agent opens its page in a new tab of the developer's Chrome through `host-browser`

#### Scenario: The developer's browser is not reachable

- **WHEN** port 9222 is not forwarded and the agent uses `host-browser`
- **THEN** the agent client still lists `host-browser`, and its tool reports that it cannot connect to Chrome

#### Scenario: The agent's browser is not installed

- **WHEN** no Playwright Chromium is installed in the development machine and the agent client starts `chrome-devtools`
- **THEN** the server does not start, and its error names the command that installs the browser

### Requirement: The developer chooses a visible or headless browser

The agent's own browser SHALL run headless unless the developer asks otherwise. The `BROWSER_HEADLESS` setting in the developer's `.env` file SHALL choose headless when `true` and a visible window when `false`. A value set in the environment the agent client starts from SHALL take precedence over the file. When neither sets it, the browser SHALL run headless. Any value other than `true` or `false` SHALL keep the browser server from starting, with an error that names `BROWSER_HEADLESS`. The example environment file SHALL contain the setting with its default value. The choice SHALL take effect the next time the agent client starts the browser server.

#### Scenario: Default setting

- **WHEN** neither the developer's `.env` file nor the environment sets `BROWSER_HEADLESS` and an agent opens a page
- **THEN** no browser window appears on the developer's screen

#### Scenario: Developer wants to watch

- **WHEN** the developer sets `BROWSER_HEADLESS=false` in `.env` and the agent client restarts the browser server
- **THEN** the agent's browser opens as a visible window

#### Scenario: Environment overrides the file

- **WHEN** `.env` sets `BROWSER_HEADLESS=true` and the agent client is started with `BROWSER_HEADLESS=false` in its environment
- **THEN** the browser opens as a visible window

#### Scenario: Invalid value

- **WHEN** `.env` sets `BROWSER_HEADLESS=maybe` and the agent client starts the browser server
- **THEN** the server does not start
- **AND** the error the client reports names `BROWSER_HEADLESS`

### Requirement: The quick architecture check covers the HTTP contract
Architecture review SHALL apply the API design skill alongside the architecture rules to plans adding or changing HTTP operations and to eligible HTTP contract edits. The full architecture reviewer owns this decision for each completed proposal or implementation under review. The quick architecture check owns it for unfinished or unrelated work in the request. Each violation SHALL block once and name the broken rule. Generated files and the user API contract remain excluded from reviewer input.

#### Scenario: A contract edit that breaks an API rule
- **WHEN** an unfinished change adds an agent API operation with the wrong error format
- **THEN** the quick architecture check rejects the edit and names the API design rule

#### Scenario: A plan with a new operation
- **WHEN** a plan omits required pagination for a collection
- **THEN** quick architecture rejects an unfinished plan or full architecture reports a `mismatch` on a completed proposal, naming the pagination rule

#### Scenario: A turn without contract edits
- **WHEN** the request changes only Go code outside the contracts, proposes no HTTP operation and triggers no full review
- **THEN** quick architecture checks only the architecture and module rules

#### Scenario: The completed change includes an earlier contract edit
- **WHEN** a completed change includes a committed agent API operation with the wrong error format
- **THEN** full architecture reports an `architecture` finding naming the rule, and no quick check repeats that decision

### Requirement: The quick code-shape check reviews how new code is split
The separate `code-shape` check SHALL block completion for violations of the rules on logical units, blank lines, names or comments in changed source, scripts and tests. It covers Go, TypeScript, TSX, CJS and MJS files in the backend, verification agent, Desktop, frontend and website. It SHALL identify the location, rule and correction. It SHALL respect prescribed file contents and ignore personal preferences and unrelated existing code.

#### Scenario: Manual review finds a code-shape violation
- **WHEN** the full implementation review accepts a change but `code-shape` rejects it
- **THEN** `mise run review` reports the violation and exits with code 1

#### Scenario: A build script runs two steps together
- **WHEN** a new Desktop build script places staging immediately after archive verification without a blank line
- **THEN** the check blocks the turn and identifies where to separate the two steps
- **AND** after the agent fixes the spacing the check reviews the correction

#### Scenario: A new file holds two concepts
- **WHEN** a turn adds a source file that holds a token store and an unrelated mail template renderer
- **THEN** the quick code-shape check blocks the turn, names the file and the rule, and suggests a file for each concept

#### Scenario: A new function does two things
- **WHEN** a turn adds a function that validates a request and also sends the notification mail
- **THEN** the quick code-shape check blocks the turn, names the function and the rule, and suggests a function for each concept

#### Scenario: An event added to the public contract of a module
- **WHEN** a turn adds an event to the file that holds a module's whole public contract, as the architecture document requires
- **THEN** the quick code-shape check returns no finding for that file

#### Scenario: A new concept appended to an existing file
- **WHEN** a turn adds a rate limiter to an existing file that holds only a request ID middleware
- **THEN** the quick code-shape check blocks the turn and suggests moving the rate limiter into a file of its own

#### Scenario: An edit inside a file that was already mixed
- **WHEN** a turn changes one function in a file that already held two concepts before the turn, and adds no new concept to it
- **THEN** the quick code-shape check returns no finding for the mixed file

#### Scenario: A unit in the wrong layer
- **WHEN** a turn adds a well-split file with a clear name to a package of a layer that must not hold it
- **THEN** the quick code-shape check does not report the placement, and the quick architecture check judges it

#### Scenario: A comment that restates the code
- **WHEN** a turn adds a comment above a function that only says what the function does
- **THEN** the quick code-shape check blocks the turn and suggests a name for the function that makes the comment redundant

### Requirement: Every agent reads the module rules of the code it changes
Before the agent changes a file under a folder that holds its own `AGENTS.md`, it SHALL read that `AGENTS.md`, unless the file is already in its context. A folder whose rules extend another module's rules SHALL name that module's `AGENTS.md`, and the agent SHALL read both. The rule SHALL hold for every client, including one that loads only the `AGENTS.md` files on the path from the repository root to the directory it was started in.

#### Scenario: Codex changes backend code
- **WHEN** Codex, started at the repository root, is about to change a file under `backend/`
- **THEN** it reads `backend/AGENTS.md` first

#### Scenario: Codex changes the verification agent
- **WHEN** Codex, started at the repository root, is about to change a file under `backend/internal/agent/` or `backend/cmd/verification-agent/`, the agent's end-to-end scenarios included
- **THEN** it reads `backend/AGENTS.md` first, and no other module doc

### Requirement: Go commands of a Codex session see the test build tag
A `go` command that the agent runs in a Codex session SHALL see the test helpers build tag without passing it, the same way it does in a Claude Code session, so a package whose cross-package test helpers sit behind that tag builds and its tests run.

#### Scenario: Codex runs a package's tests directly
- **WHEN** in a Codex session the agent runs `go test` on a backend package whose helpers sit behind the test helpers build tag, without passing the tag
- **THEN** the package builds with its helpers and its tests run

### Requirement: Apply consultations stay within the active client

During apply the agent SHALL resolve routine questions itself. When a decision is both difficult and consequential, it SHALL seek a separate consultation directly through a read-only instance of its active client, consider the advice and make the decision. A Codex session SHALL consult Codex using its review profile for full reviews; a Claude Code session SHALL consult Claude Code using its review profile for full reviews. The consultation MUST NOT require the other client, edit files, start recursive review or replace the main agent's decision-making responsibility. The consultation SHALL use the read-only access and recursion restrictions of the review-hook-launch capability; it returns advisory text rather than a review verdict. A failed consultation SHALL be reported and MUST NOT silently switch clients or be presented as advice that was received. The agent SHALL then make the decision from available evidence, asking the user only when information, a decision or authorization only the user can supply is necessary.

#### Scenario: Codex needs a consequential consultation

- **WHEN** Codex encounters a difficult and consequential decision within an agreed apply scope
- **THEN** it seeks advice directly through a separate read-only Codex instance on `gpt-6.3-astra` with `medium` reasoning effort, considers the advice and makes the decision without requiring Claude Code

#### Scenario: Claude Code needs a consequential consultation

- **WHEN** Claude Code encounters a difficult and consequential decision within an agreed apply scope
- **THEN** it seeks advice directly through a separate read-only Claude Code instance on Opus with `medium` effort, considers the advice and makes the decision without requiring Codex

#### Scenario: The consultation cannot run

- **WHEN** the selected consultation instance fails or times out
- **THEN** the agent makes the decision from available evidence, reports that it received no consultation and does not switch clients
- **AND** it asks the user only if the decision needs information, a decision or authorization that only the user can supply

### Requirement: The quick interface check reviews frontend edits
Reviewers SHALL apply the product design skill to UI files, frontend styles and interface dictionaries. Automatic quick checks cover only current-request edits outside full review, including unfinished work. Full review covers each completed change’s scoped patch once. Both SHALL block violations fixable within agreed behavior, name the affected screen or text and rule, and suggest a fix. Changes to agreed behavior or approved design remain advice for the user.

#### Scenario: A turn adds a second button for one action
- **WHEN** a turn adds a header button that opens a second way to add a member next to the existing one, and the agreed behavior does not require both
- **THEN** the interface reviewer rejects the turn, names the screen and the rule, and suggests one entry point

#### Scenario: An approved design requires two entry points for one action
- **WHEN** the approved design requires opening the member invitation action from both the header and the empty state, and the turn implements that design
- **THEN** the interface reviewer reports any proposal to remove an entry point as advice and does not reject the turn on that basis

#### Scenario: A turn changes only copy
- **WHEN** a turn changes only an interface dictionary and the new label names the mechanism instead of the user's task
- **THEN** the interface reviewer rejects the turn and suggests a label in the words of the task

#### Scenario: A turn without interface files
- **WHEN** a turn changes only backend code, frontend test files or documentation
- **THEN** the quick interface check does not start

#### Scenario: An interface file changed before the request
- **WHEN** the only changed interface file in the working tree was changed before the request, and the turn leaves it alone
- **THEN** the quick interface check does not start

#### Scenario: A turn next to an earlier interface edit
- **WHEN** an unfinished change edits one component before the request and another during it
- **THEN** the quick interface check starts and reviews only the file the turn changed

#### Scenario: A preference without a rule
- **WHEN** the only remark about a turn is a wording preference that no rule of the skill backs
- **THEN** the interface reviewer accepts the turn

#### Scenario: Code shape stays with its own check
- **WHEN** a turn adds a component file that holds two unrelated components whose screens follow every rule of the product design skill
- **THEN** the interface reviewer does not report the split, and the quick code-shape check judges it

#### Scenario: A completed change spans requests
- **WHEN** a change commits one component in an earlier request and edits a second on completion
- **THEN** a single interface assessment covers both components, with no duplicate quick check
- **AND** an unrelated component edited in the same request receives only its own automatic quick check

### Requirement: A proposal that changes the interface sketches its screens
When an OpenSpec change adds or changes a screen, a dialog or visible copy, its design document SHALL hold a screen sketch of every new or changed screen and dialog: a plain ASCII drawing showing its elements in order, the primary action and the visible English texts. The change SHALL write the design document for this reason alone, even when nothing else calls for one.

#### Scenario: A proposal with a new dialog
- **WHEN** the agent writes a change that adds a dialog
- **THEN** its design document holds a screen sketch of the dialog with its fields, its primary action and its texts

#### Scenario: A small interface change without other design decisions
- **WHEN** the agent writes a change that only renames a button and adds a hint, and nothing else calls for a design document
- **THEN** the change still holds a design document with a screen sketch

#### Scenario: A backend-only proposal
- **WHEN** the agent writes a change that touches no screen, dialog or visible copy
- **THEN** the design document is not required for a screen sketch

### Requirement: Tests earn their maintenance cost

The agent SHALL select cases by affected behavior and structure tests for ease of maintenance. Reuse existing evidence first. Extend the nearest integration or end-to-end scenario only for an uncovered outcome. Justify a new fixture or unit test by the remaining risk. Preserve required access, integrity, duplicate-effect, cleanup and regression checks. If costly recovery or testing has uncertain value, the agent SHALL ask the user during planning.

#### Scenario: Extra structure obscures a simple test
- **WHEN** a single Go case needs no grouping or two short setups are clearer inline
- **THEN** the agent may omit the subtest or shared setup helper

#### Scenario: Only the error message changes
- **WHEN** an async hook changes only the message shown on failure
- **THEN** the agent checks that message without adding unrelated lifecycle cases

#### Scenario: One assertion is sufficient
- **WHEN** the existing restore journey can read back a known record but checks only completion
- **THEN** the agent adds the record assertion there and omits the duplicate fixture

#### Scenario: A rare failure is safe to retry
- **WHEN** a speculative read failure already has an actionable error and safe retry, and a costly simulation has uncertain value
- **THEN** the plan explains the cost, likely harm and missing evidence for the user to decide before building it

### Requirement: Small independently verifiable changes

Before proposing or splitting work, the agent SHALL simplify the whole solution and stop if existing behavior suffices. Preserve agreed guarantees. Plan and estimate one independently verifiable outcome per change. Prefer one capability and up to 100 lines with no minimum. Justify coupled deltas. Split remaining work above 500 unless the user preapproved a behavior-preserving refactor. Number parts 01-, 02- and so on in dependency order with prerequisites.

#### Scenario: A plan or implementation exceeds 300 lines
- **WHEN** the estimate or measured patch exceeds 300 lines, even with an earlier rationale
- **THEN** the agent SHALL try to remove unnecessary work and measure again, preserving agreed outcomes and distinct regression checks
- **AND** only if 301–500 lines remain, explain what reduction was tried and which guarantee or check further cuts would lose

#### Scenario: An existing operation meets the request
- **WHEN** an existing action already delivers the requested outcome with all agreed guarantees
- **THEN** the agent shows how to use it and proposes no changes

#### Scenario: Two small unrelated fixes
- **WHEN** a restore fix and a scheduling fix together need fewer than 100 lines
- **THEN** the agent plans each separately with its own verification

#### Scenario: An oversized feature
- **WHEN** a feature still needs 501 lines including translations after removing unnecessary work
- **THEN** each numbered part builds and verifies its own outcome in dependency order, separating refactoring, backend and frontend when useful

#### Scenario: A coupled change
- **WHEN** two linked contracts need 350 lines and splitting would leave an unusable intermediate state
- **THEN** the plan explains both the size and the need for both deltas

### Requirement: Measure the entire change

The agent SHALL isolate the patch. Both reviews SHALL count and report final additions on owned paths since the baseline, staged or not. Count replacements once. Give no deletion credit. Exclude only main specs, change artifacts, generated output, dependency locks and the user API contract. Report binaries separately. Block 301–500 without rationale and over 500 unless declared a behavior-preserving refactor. The agent SHALL verify prior chat consent or split oversized refactors.

#### Scenario: The user API contract
- **WHEN** a change edits the user API contract alongside a handwritten dependency manifest
- **THEN** both reviews count only the manifest additions

#### Scenario: A shared file
- **WHEN** another change adds 20 lines to a file where this change adds 490
- **THEN** the agent rejects the mixed comparison until the 20 lines are in the baseline or outside the submitted patch

#### Scenario: Several requests and commits
- **WHEN** 250 committed replacements and 250 additions including staged, unstaged and new files survive alongside 2,000 deletions and regenerated output
- **THEN** both entry points report 500 lines and request simplification and remeasurement before a size rationale

#### Scenario: A change exceeds its estimate
- **WHEN** a bug fix estimated at 290 lines reaches 350 without justification or grows to 501 despite a rationale
- **THEN** both reviews request simplification first. At 350, justify only what still exceeds 300 after remeasurement. At 501, split if still oversized.

#### Scenario: An oversized refactor
- **WHEN** a proposal declares a 501-line behavior-preserving refactor
- **THEN** automatic and manual review both report 501 without checking consent or blocking on size
- **AND** the agent proceeds only if it verifies explicit user approval before work began. Otherwise it splits the refactor.

### Requirement: Planning artifacts explain the decision

The proposal SHALL explain the problem and solution to a junior developer without project knowledge. Describe today's behavior, who is affected, the conditions, known causes and consequences. Explain how the approach addresses the need, why it fits and what material risks or limits remain. A reader MUST NOT need the conversation, code or other artifacts to understand the decision.

#### Scenario: Cleanup hides a failed deletion
- **WHEN** a storage test checks for leftover files only after its own cleanup
- **THEN** the proposal explains how cleanup can hide a deletion failure and why inspecting storage before cleanup detects it

#### Scenario: A short proposal already covers the decision
- **WHEN** a short proposal covers every required point
- **THEN** the agent leaves it short

### Requirement: Edit planning prose without changing meaning

The author SHALL check each artifact's explanation before editing the wording. Remove repetition and irrelevant detail without targeting word counts. Preserve conditions, uncertainty, limitations, safeguards, verification, required scenarios and exact identifiers. Schema limits still apply.

#### Scenario: An existing requirement spans many scenarios
- **WHEN** a delta must reproduce a long requirement to change one outcome
- **THEN** preserve all applicable scenarios and edit only the new prose

### Requirement: Check active consent before acting

The acting agent SHALL verify permission against the current conversation before each action that requires consent, even when review context is incomplete. Honor withdrawals immediately. If permission cannot be established, pause before the action and ask for clarification.

#### Scenario: Incomplete review context
- **WHEN** turn identity is missing and the conversation contains only a compliment with no pack request
- **THEN** the agent leaves the work uncommitted without waiting for review

#### Scenario: Cancellation between pack steps
- **WHEN** the user cancels after the commit and before the local merge
- **THEN** the agent leaves the commit intact and does not merge

### Requirement: Compare the complete series with its starting point

At completion of a numbered series and before claiming savings across it, the agent SHALL compare the combined result with the original baseline for the same scope. Report implementation and test support separately, including moved code. Identify removed mechanisms, surviving checks, intentional losses, commands run and platforms verified. Disclose limits and omit unsupported savings. Individual change budgets remain independent.

#### Scenario: The final member removes work from earlier members
- **WHEN** a series adds a fixture, moves it and replaces it with an assertion in an existing test
- **THEN** the final summary gives before and after line counts for the whole series, including pending work and excluding unrelated edits
- **AND** it names the surviving assertion and any risk that lost coverage

#### Scenario: Only the layout changes
- **WHEN** a series moves code without reducing it
- **THEN** the summary reports the reorganization and no reduction

#### Scenario: No reliable comparison
- **WHEN** the starting revision is unavailable, unrelated edits cannot be isolated or the agreed guarantees changed
- **THEN** the agent explains the limitation and reports only comparable results without claiming equivalent savings for the whole series
