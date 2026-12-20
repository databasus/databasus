# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Root instructions, code-shape and explore skills, OpenSpec guidance | Author walkthrough and link checks | Moving a rule can hide it from the author or leave a stale reference |
| Quick, full and repeat prompts | suite review-hooks | Narrowing can omit necessary scope or role instructions |
| Manual reviewer cases | Read-only exercise | Stubs cannot show whether a real reviewer demands needless work |

Start from the root as an author. Follow links before naming a proposed API and editing a backend function. Trace naming from the root and planning prompt to the same skill section. Verify that an author grouping four parameters into a named struct and the shape reviewer both find the rule in the skill. Check that no binding rule lives only in a prompt. Use `rg` to trace incoming links and named sections, including module guides and skill regeneration guidance. Check that explore still covers direct implementation after exit, a dictionary translation remains allowed and a translated inline fallback stays forbidden. Compare security, verification, worktree isolation and pack consent with the original.

Inspect assembled prompts for relevant paths, contracts, roles, rules, exclusions and retry context. Avoid assertions on wording. Compare the same assignments before and after using `wc -lw` on the root and `wc -w` on prompt text and required reading, counting linked material once per role. Include the communication skill and any relocated rules. Report increases and check that shared reading actually falls. Treat 80–120 root lines as a guide. Do not compress paragraphs or remove safeguards to hit it.

Use the active client and .agent-hooks/test-review-cases.md. Send only the exercise inputs and applicable instructions, never the answer key. Assess coverage and simplification independently at each stage. Preserve the unique foreign-database refusal and calendar tests, remove the private parser and duplicate setup, extend the restore for the missing row, surface uncertain fixture cost and keep tiny savings advisory. Flag the missing duplicate-order assertion, not additional disconnect variants or private writer calls.

Give the necessity reviewer three linked proposals for a retry queue, worker and status API. The user needs manual retry of a failed read. The existing screen already offers a working Retry button. Require `simplify` citing the button and dropping all three proposals. Merely shrinking each proposal fails. Repeat with automatic retry explicitly required. Replacing it with manual retry now needs a `scope` decision.

Give code-shape a new test that stores the selected database ID in `selectedId` and runs the operation immediately below setup without a blank line. Require both violations to block. Use `selectedDatabaseId` and separate setup from execution, keeping the call beside its error check. Require acceptance. Reuse the instruction cases from `review-routing` to distinguish a feature inventory from a lasting agent rule.

Require correctness to distinguish an unrelated old defect (`baseline`) from a new data-loss regression (`bug`). An unsupported UI wording preference yields only `minor`. Record decisions and reasons separately from automated results.

## Not selected

No new automated model calls, product paths, parsing rules or engine versions. The qualitative exercise runs separately from the stubbed suite.

## Selection

```tests
suite review-hooks
```

## Manual results

The author and reviewer paths reach the same naming and signature rules, including the four-parameter threshold. Module spacing links resolve through the root. Explore retains the direct implementation choice after exit. The dictionary exception excludes inline fallbacks. Security, worktree isolation, verification and pack consent still apply.

Compared with the proposal baseline, the root fell from 246 lines and 3,161 words to 118 lines and 1,602 words. Including the communication skill, shared reading fell from 5,655 to 4,096 words. No measured assignment increased. For example, quick code-shape review of a test fell from 8,396 to 6,833 words including prompts, the testing skill, "Which tests to keep" and the full relocated skill. Counts exclude case evidence and count shared reading once.

Read-only Codex exercises with the key withheld produced these decisions.

- Both stages flagged only J for coverage. A successful retry can hide a duplicate order. Read the order list in the same journey.
- Both removed A–C’s duplicate dispatch fixture, offset matrix and private parser. The restore, retry and exactly-once checks survive. Both retained D and E because ordinary months and successful recovery miss calendar boundaries and unsafe resets.
- Planning extended F’s existing restore with a customer read, left G’s uncertain fixture cost to the user given safe retry, and marked H’s one-line saving minor.
- The existing button made all three manual retry proposals redundant. Losing automatic retry required a scope decision.
- Code-shape blocked both the ambiguous ID and missing blank line, then accepted the named entity and separated steps.
- Documentation rejected the feature inventory as source-owned and accepted the lasting rule. Correctness distinguished unrelated rounding from newly losing the only backup on a failed write. The UI wording preference was minor.
