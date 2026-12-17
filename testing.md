# Smaller changes and focused reviews

This is the working audit for the review series. It records the baseline at `569b979c` and the proposed decisions. Follow [the project rules](AGENTS.md) and [the testing guide](docs/testing.md) for the workflow in force. This file is outside OpenSpec and counts toward the size of this request.

## What grew

Of the last 100 non-merge commits at that revision, 40 touched an archived proposal. Their median was 1,558.5 added or replaced code and test lines. One added at most 100 lines, two added 101–300, four added 301–500 and 33 exceeded 500. Of the 39 with both implementation and test additions, 33 added more test lines. The median of their individual test-to-implementation ratios was 2.22 to 1.

To reproduce the estimate, take `git rev-list --no-merges -100 569b979c` before filtering. Keep each commit whose changes touch `openspec/changes/archive/*/proposal.md`. Use `git diff-tree -r -M --numstat -z --no-commit-id <commit>^ <commit>` and the destination path for renames. This includes `ef2f3f25` and `db5ff81b`, where Git abbreviates the archive path in ordinary text output.

Sum numeric additions for Go, Python, JS, TS, TSX, MJS, CJS, MTS, shell (`.sh`), SQL, CSS, JSON, YAML and TOML. Skip OpenSpec, assets, vendor directories, `*.gen.*` and dependency locks. Count test files (`*_test.go`, `*_test.py`, `test_*.py`, `*.test.ts[x]` and `*.spec.ts[x]`) and files in directories named `browser` or `e2e`, starting with `test` or ending in `test` or `tests`, as tests. Count the rest as implementation. Paths approximate purpose. The proposed budget below counts more, and line counts alone say nothing about the value of a test.

| Example | Implementation | Tests |
|---|---:|---:|
| MySQL and MariaDB restore safety, `96eb8684` | 5 | 253 |
| Restore disk allocation, `ba8a3d19` | 64 | 662 |
| Installation type display, `c93164a7` | 384 | 1,244 |
| Desktop backend profile, `8e99da92` | 768 | 3,084 |
| Test design and simplification reviews, `48d93773` | 20 | 283 |

## Define one outcome before estimating size

Start with one coherent result that can be verified on its own. Keep the implementation and the evidence it needs together. A 15-line restore fix is complete once it works and its regression is covered. An unrelated 20-line scheduling fix belongs in a separate change.

Apply the budget to each result. Prefer **up to 100 added or changed lines**. Smaller is welcome. Up to 300 is acceptable. From 301 through 500, explain what would break or become harder to verify if split. Above 500, find smaller independently verifiable steps and estimate each again. Never split at an arbitrary line count. Only a behavior-preserving refactor with explicit advance user approval may exceed 500. Approval for a feature does not cover an oversized refactor.

Count Git additions from the start of this change through its final state, including intermediate commits, staged and unstaged work and new files. A replaced line counts once. Deletions are unlimited and give no credit. Rewriting 450 lines and deleting 2,000 costs 450. Keep blank lines and readable names.

Count tests, helpers, fixtures, comments, translations, documentation, prompts, scripts, migrations, configuration and handwritten API contracts. Exclude only OpenSpec change artifacts and main specs, generated output and dependency lockfiles. OpenSpec configuration and schema templates still count. Report binary changes separately. Record the starting revision and owned paths in the change. Submit only a comparison that isolates those edits. The agent checks explicit prior refactor consent in conversation. No separate local record is required.

Prefer one capability and a few distinct observable outcomes. A second delta needs a reason the contracts must change together. Use no delta for a test-only cleanup with unchanged behavior. Avoid creating a requirement per input, internal method or reviewer process.

Use the fewest words that explain the change clearly and preserve its requirements and verification. Stop there. Never pad a short document. Beyond the figures below, look for repetition. Keep necessary detail without counting words, seeking approval or justifying the word count. Existing schema limits still apply.

| Artifact | Check for repetition above (words) | Keep here |
|---|---:|---|
| proposal.md | 150 | Problem, scope, estimate and prerequisites |
| design.md | 300 | Decisions, alternatives and consequences |
| tasks.md | 150 | Ordered work and how to verify it |
| tests.md | 250 | Risks, observable evidence, exclusions and selection |
| All delta specs together | 500 | New or rewritten requirements and scenarios |

Ignore template text, commands, screen sketches and unchanged portions of existing requirements. Use judgment across languages. Cut repetition before shortening a decision or deleting a safeguard. If a change needs five distinct access checks, keep all five. If every document retells the same design, keep the explanation in design.md and refer to it elsewhere.

For a series, use active names such as `01-orders-refactor`, `02-orders-api` and `03-orders-screen`. Each part must build, preserve a usable state and verify its own behavior. Give prerequisites and estimates up front. Keep a small complete change together. Archive in order, preserving the date and dropping only the leading sequence, for example `YYYY-MM-DD-orders-api`. Never overwrite another archive. Use stable suffixes in cross-references.

## Choose the smallest implementation

Start by identifying the step, state or protocol that could disappear. Check existing operations and dependencies before adding a type or helper. Extract a shared decision when callers enforce the same rule and the abstraction removes complexity. Two similar lines rarely justify a new interface. Avoid speculative extensibility.

Keep necessary local cleanup in the change. Separate broader refactoring from feature work. A pre-existing issue next to the edit does not expand the task. Retain the mandatory structure, naming, blank-line and comment checks. Trim repeated guidance and leave procedures with their owners.

For an unlikely read failure with little harm and a safe retry, show a useful error. A permanent failure simulator or automatic repair needs a concrete reason. When value is uncertain, ask during planning and state the cost, likely harm, what can be retried and which evidence would be lost. Preserve protections against data loss, unauthorized access and duplicate effects.

## Decide which tests earn their cost

Start with the regression a caller could observe. Would removing the behavior fail the check? Would a different correct implementation pass? First find an existing assertion, then try adding one assertion to an integration or E2E scenario. Add a new journey only for a distinct uncovered risk. A focused unit test fits a pure decision that real scenarios cannot reasonably exercise, such as a calendar boundary.

Use roughly one test line per implementation line to locate expensive fixtures. Include drivers, shared setup and test scripts. Skip the ratio for test-only repairs. Never drop unique evidence to hit a ratio. A security fix of five lines can justify a much longer regression test.

| Candidate | Smaller sufficient evidence |
|---|---|
| A restore request succeeds and a fake records the call | Read a known restored row in the existing journey |
| A retry returns success twice | Read the final list and check that one order exists |
| A parser reads a private checkpoint file | Resume and compare the completed records |
| Twenty equivalent disconnect offsets | Exercise one representative failure and successful retry |
| A common access guard has many callers | Exercise the guard and each distinct authorization boundary, including missing protection on a route |
| A rare recoverable error needs a large fixture | Use the shared error journey or document a repeatable one-time check and its limits |

Require real bug reproduction where feasible. Reuse an existing failing test. Keep separate cases for different consequences. Review async behavior affected by the edit. Avoid a fixed lifecycle matrix for unrelated changes, a wrapper for a single scenario or a helper extracted solely because setup appeared twice.

## Where review adds work

At the baseline, a proposal with one delta and no interface starts eight reviewers. The eleven Desktop proposals imply 87 initial calls together. A completed implementation with one delta, UI, documentation and comments can start thirteen quick and full reviewers together. These are counts from the routing rules, not measured invocation logs.

Each child is isolated and receives its role section. Yet the common instructions direct every role to broad project material. The root rules and communication skill alone contain about 7,900 words. Full architecture review adds a 12,200-word document. The test simplification prompt has 168 words. Keep mandatory instructions and direct each role to the sections and files needed for its decision.

The implementation selector shares a workspace fingerprint and changed paths across completed changes. An unrelated edit can reopen an accepted review. Quick and full checks overlap on architecture, documentation and UI. Several roles can demand coverage. A reviewer can return categories outside its assignment. A single missing assertion can therefore generate several blockers.

Give each decision one owner. Planning covers scope and simplicity, requirements and task consistency, architecture, minimal tests, and UI when relevant. Implementation covers correctness, simplification including fixtures, test quality and coverage, architecture, mandatory code shape, relevant documentation and UI. Keep ordinary quick review outside full review. Preserve independent rejection of real defects, read-only execution, failure reporting and focused retries.

## Which hook tests to retain

The hook directory contains 2,736 implementation lines and 4,987 test and test-support lines. Of 216 test methods, 118 run again for a second client. The largest test file spans 3,596 lines. The suite checks routing with stubbed reviewers. A supplied finding proves how the hook handles that verdict, not whether a model would reach it.

Keep real entry-point checks for both clients, selection and exclusions, blocking versus advisory outcomes, mandatory code shape, repeat scope, failed reviewers, deadlines, isolated profile state, read-only execution and recursion prevention. Keep client-specific trust and configuration checks. Run shared decision cases once where client behavior is identical.

Remove assertions on English sentences, fixed reviewer totals and repeated permutations of identical decisions. Combine the documentation, interface and shape routing fixtures where they test shared behavior. Leave selector grammar to the parser suite and check acceptance and refusal at the hook boundary. Use [the reviewer exercises](.agent-hooks/test-review-cases.md) for judgment, including both missed regressions and needless demands.

Measure actual reductions after each step. The audit suggested exploring 200–250 root instruction lines and 1,500–2,000 lines each for hook implementation and tests. These are estimates, not quotas or promised savings. Report the surviving evidence and any deliberate loss.

## Delivery order

1. **review-archive** checks prerequisites and destinations before archiving numbered changes.
2. **review-guidelines** shortens root instructions and narrows incidental refactoring.
3. **review-test-guidance** ties test selection and structure to uncovered outcomes.
4. **review-change-budget** adds estimates, measurement and splitting to the workflow.
5. **review-outcomes** frees proposal and implementation contracts from fixed reviewer counts.
6. **review-hook-tests** removes duplicate fixtures and checks tied to implementation details.
7. **review-routing** isolates the change, assigns each decision once and enforces category boundaries.
8. **review-prompts** narrows reading instructions and checks reviewer judgment with realistic cases.
9. **review-artifacts** keeps planning documents concise without imposing word quotas.

Each step has its own proposal and budget. This audit grants no permission to implement, archive or merge the series.
