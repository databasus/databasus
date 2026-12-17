# How AI review can help us write less code

We wanted a desktop app that starts its own database, finds free ports, survives an ordinary crash and can recover from broken PostgreSQL write-ahead logs (WAL). The draft grew to roughly 10,000 lines. Several attempts to simplify it left us asking the same question. Why was there still so much code to maintain?

We kept most of the original obligations. Shortening functions, moving helpers and dividing the work into smaller changes left the same modes, failure paths and test fixtures behind. Twenty changes of 500 lines each would still leave us maintaining 10,000 lines.

**The first question is what we can leave out of the entire solution.** Only then does the size of an individual change matter.

We discarded the original Desktop draft. This note explains why and records the decisions for future work. The [repository audit](testing.md) gives the measurements and their limits. [AGENTS.md](AGENTS.md) and the [testing guide](docs/testing.md) describe the workflow in force.

## How a small request turned into a large commitment

1. A plausible failure suggested a new guarantee. A retry became automatic recovery, which needed persistent state, cancellation, cleanup and another recovery path if cleanup failed.
2. We wrote the proposed mechanism into the spec. Reviewers then had good reason to insist on implementing and testing every step, even when the user had only asked for the final outcome.
3. Tests observed private calls and intermediate files. A simpler implementation could produce the same result and fail those tests. Keeping the old mechanism became the easiest way to pass.
4. Reviewers independently requested the same missing check. For example, several findings asked us to prove that a failed copy prevented WAL reset. One failure in the existing damaged-database journey could answer all of them.
5. We reported local improvements and successful checks without comparing the whole solution with its starting point. Passing review established compliance with the chosen scope. It told us little about whether that scope was worth its cost.

This pattern extended beyond Desktop. At `569b979c`, 33 of 40 sampled commits touching archived proposals exceeded 500 added or replaced code and test lines. Among the 39 with both kinds of additions, the median test-to-implementation ratio was 2.22:1. These figures tell us where to look. They cannot tell us which particular lines were unnecessary.

## Decide what the user actually needs

Start with the smallest observable result and the guarantees the user cares about. Check the existing product, manual workflow, dependencies and nearby operations before proposing new code. Try removing a step, mode, state or protocol before extracting an abstraction. Share a decision when that makes real callers simpler. Two similar lines alone rarely justify another interface.

For example, someone wants to retry a failed read. The screen already explains the failure and offers a working Retry button. Show them the action and stop. A queue, background worker and status API could each pass their own review while the whole series was unnecessary. If the user needs retries while away from the computer, the button leaves that requirement unmet. Explain the difference before cutting the automation.

For a rare failure, consider likely harm, whether retry is safe and what a permanent solution would cost. A clear error and a next step usually suffice for a harmless read failure. A duplicate restore, disclosure of a secret or destructive reset deserves protection even if unlikely. When the trade-off is uncertain, ask during planning. Say what the user would have to do manually, what could be lost and what would remain unverified. Keep an agreed guarantee until the user chooses otherwise.

## Where we drew the line in Desktop

| Problem | Decision and consequence |
|---|---|
| We designed for people preparing their own PostgreSQL installation and running the Desktop backend directly. | Electron owns the supported launch path. Use the existing UI and Go backend. Leave SQL, migrations and client checks in Go. The launch convention prevents accidental standalone startup and offers no protection against impersonation by the same local account. |
| Electron and Go duplicated checks and exchanged version reports. | Go checks clients once and reuses the results for health requests. A missing library can surface after PostgreSQL starts. A small control pipe carries readiness and safe errors. Closing it signals shutdown. |
| Restoring Databasus while the window stayed open required coordinating access across two listeners. | Finish an accepted restore on the next launch through the existing recovery journal. The user has to reopen the app once. |
| The launcher tried to understand arbitrary changes to its private server. | Supply fixed local settings. Drop configuration parsing, configuration snapshots, random `cluster_name` checks and extra identity records. Manual reconfiguration and cluster substitution are unsupported. |
| Crash handling tried to reconcile contradictory process records. | Reuse a verified survivor, start a stopped server or explain the conflict. Check the live process, executable, data directory and port. Change a busy database port only after confirming shutdown. Never stop an unknown process or risk a second writer. |
| First setup tried to resume many partial states. | Create the database and key only during authorized first setup. Preserve an interrupted profile and explain how to start fresh. This can cost the user a repeated setup. A missing key on reopen must never silently create a replacement. |
| Power loss can leave the internal database unable to start. | Keep ordinary PostgreSQL recovery first and automatic WAL reset for confirmed damage. Preserve a private copy and pending warning before reset. Keep the lock through reset, bound the wait and retry startup once. Read pending warnings directly instead of scanning archived copies. |

**The WAL decision has a real cost.** Reset can lose recent changes. We explicitly dropped comparison with a separately saved PostgreSQL system identifier. Process ownership checks cannot tell us that someone replaced a stopped cluster at the same path. Automatic recovery could therefore reset that substituted cluster. The copy and warning remain essential.

## Keep tests that can change a decision

Plan integration and end-to-end journeys while writing the requirements. For each proposed test, ask which observable regression would escape without it and whether a different correct implementation would pass. Reuse existing evidence first. Add one assertion to the nearest journey when it misses an outcome. Build a new fixture only for a remaining distinct risk.

| What made tests expensive or brittle | What earns its place |
|---|---|
| A restore test checks a private method call or merely sees a successful response. | Read a known row back from the target. Use different source records when selecting the wrong backup could otherwise pass. |
| A crash test intercepts `renameSync` or waits for `readFileSync` on a PID file. | Prepare an interrupted profile on disk or hold the real process at its boundary. Launch the application and check data, diagnostics and the process that remains. An asynchronous implementation should pass too. |
| A test requires a particular temporary file, partial password, SQL query or browser error sequence. | Check original bytes and permissions, secret cleanup, ownership and absence of forbidden traffic. Keep exact counts or ordering only when the guarantee depends on them, such as a single destructive reset. |
| A new fixture repeats a full recovery to check file access, or a matrix drops the same response at many offsets. | Check access during the existing recovery and exercise representative failures. Keep separate cases when authorization, data integrity or retry effects differ. |
| A small async message edit brings every lifecycle case, or two setups force a shared helper. | Exercise the affected outcome. Check stale responses when ordering changes. Let one Go case stand alone and keep setup inline when clearer. |
| Every Desktop journey repeats the engine compatibility matrix. | Let engine suites own compatibility. In the packaged app, hide the window before enabling the schedule, then reopen and verify the restored data. |

A focused unit test still makes sense for a pure boundary that a real journey cannot exercise reasonably, such as leap-year retention. Reuse a test that already fails before a bug fix and passes afterward. A one-time experiment can replace expensive permanent coverage for a low-impact risk if we record how to repeat it and what remains unchecked. It cannot replace required regression evidence.

Count drivers, setup and test scripts when comparing tests with implementation. Roughly 1:1 is a prompt to investigate expensive support code. A five-line security fix can justify a much longer regression test. Never delete the only evidence for a distinct risk just to improve the ratio.

## Make reviewers responsible for fewer decisions

At the audit baseline the shared root instructions and communication skill contained about 7,900 words. The specific assignment to simplify tests had 168. Separate agents had isolated conversations, yet broad reading lists still buried the decision each one had to make. One edit could also trigger overlapping quick and full reviews, or reopen an unrelated accepted change.

- **During planning**, compare the whole proposed solution with the original request. Check related requirements against each other. Challenge unneeded features and test cost independently of missing evidence. A reviewer should be able to recommend dropping an entire series.
- **After implementation**, check what actually changed, including earlier commits. Require a concrete simpler equivalent and name the behavior and regression evidence it preserves. A request for another test must identify a regression that passes existing checks and the smallest assertion that would catch it.
- **Give each decision one owner.** Keep coverage independent of simplification in both phases. Combine related responsibilities where useful. Give each role the relevant patch, rules and context. Follow dependencies when needed. Avoid a new agent for every requirement or spec file.
- **Respect the scope of each request.** A request to pull from develop or commit only the hooks gives no reason to rewrite an unfinished Desktop feature. Quick checks cover unfinished and unrelated edits made in the request. Manual review follows the selected change. Recheck unresolved findings and subsequent edits. Combine duplicate requests while keeping distinct consequences on the same path. Retry a failed reviewer without treating its error as a defect.
- **Block only for a verified obligation.** Name the rule, scenario, consequence and smallest correction. Fix violations introduced or worsened by the edit and required local repairs. Report unrelated old defects separately. Leave preferences and marginal savings advisory. The user decides changes to guarantees and larger redesigns.

Keep common decisions in one place. Root instructions should point to the testing guide for selection, the testing skill for writing tests and the relevant module for local conventions. Avoid copying detailed procedures into every prompt.

**Keep the separate code-shape check mandatory.** We saw Go tests and packaging scripts with no visual separation between independent steps. Separate setup, execution and assertions. Keep a call beside its error check. Preserve readable names and coherent files. Use `mise run lint` and `mise run format` across the project. Formatters cannot decide where one logical step ends. Deleting whitespace to meet a budget makes review harder.

## Test the hooks without freezing their implementation

The audit counted 4,987 lines of hook tests and support code against 2,736 implementation lines. A stub that returns a canned finding proves the hook routes that verdict correctly. It says nothing about whether a reviewer would notice the problem.

Keep automated checks at real entry points for selection, isolation, trust, blocking, retries, deadlines, read-only execution and failure handling. Exercise shared decisions once and retain client-specific checks where behavior differs. Remove assertions about English sentences, exact reviewer counts and duplicate parser cases. Reuse the repository fixture instead of launching every reviewer again for each assertion.

Use [paired reviewer exercises](.agent-hooks/test-review-cases.md) with the answer key withheld to check judgment. Give the model both a redundant fixture and a unique safety check. Expect it to remove one and protect the other. Check for needless demands as well as missed defects. Keep live model calls outside the routine automated suite.

## Use size to catch growth, then look at what remains

- Aim for the smallest complete change, preferably within 100 added or replaced lines. There is no minimum. Explain 301–500. Above 500, look again for work to remove, then split what remains by independently useful outcomes. Only a behavior-preserving refactor with explicit advance consent may exceed 500.
- Keep a fix and its evidence together. Separate unrelated fixes even when both fit in 30 lines. Separate refactoring, backend and frontend when each step is usable and verifiable with its declared prerequisites. Number a series in dependency order and drop its sequence prefixes when archiving.
- Record the starting Git revision and relevant paths in the proposal. Count final additions across commits, staged, unstaged and new files, including tests, comments, translations, documentation and configuration. Isolate unrelated edits. Replacements count once. Deletions are unlimited and give no credit. Exclude OpenSpec change artifacts and main specs, generated output and dependency locks. Report binaries separately.
- Both review commands can measure the same patch in a fresh checkout. Only the agent can verify advance consent in conversation. Without it, split an oversized refactor. A separate local authorization database would add machinery and make reviews depend on one machine.
- Keep proposals and specs as short as clarity allows. Describe each guarantee once. Word counts only flag possible repetition. Never pad a short document or remove a safeguard to fit. Drafts may use the working language. Commit in English.

For example, a 501-line plan includes a 110-line fixture to prove a restored customer survives. The existing journey can read that customer with one extra assertion. The revised estimate is 392 lines. Reconsider the remaining design and explain the size if it holds. Moving the fixture to another change would save nothing.

## What we owe the user before claiming a reduction

Compare the combined diff with the same starting point and scope. Show implementation and test support separately, including code moved to other files. Name the mechanisms removed, the checks that still cover each risk and any deliberate loss. Report the commands and platforms actually verified. In the Desktop discussion, a Linux x64 run could establish Linux x64 behavior only. Building an ARM64 package or passing a previous version could not verify the revised application there.

We repeatedly discussed cutting the work in half without demonstrating a comparable before-and-after result. Estimates, smaller individual patches and successful reviews cannot support that claim. If all we did was reorganize the work, say so.
