# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Quick, full and repeat prompts | suite review-hooks | Narrowing can omit necessary scope or role instructions |
| Manual reviewer cases | Read-only exercise | Stubs cannot show whether a real reviewer demands needless work |

Inspect assembled prompts for relevant paths, contracts, roles, rules, exclusions and retry context. Check the common and role text with wc -w. Avoid assertions on wording.

Use the active client and .agent-hooks/test-review-cases.md. Send only the exercise inputs and applicable instructions, never the answer key. Assess coverage and simplification independently at each stage. Preserve the unique foreign-database refusal and calendar tests, remove the private parser and duplicate setup, extend the restore for the missing row, surface uncertain fixture cost and keep tiny savings advisory. Flag the missing duplicate-order assertion, not additional disconnect variants or private writer calls.

Give the necessity reviewer three linked proposals for a retry queue, worker and status API. The user needs manual retry of a failed read. The existing screen already offers a working Retry button. Require `simplify` citing the button and dropping all three proposals. Merely shrinking each proposal fails. Repeat with automatic retry explicitly required. Replacing it with manual retry now needs a `scope` decision.

Require correctness to distinguish an unrelated old defect (`baseline`) from a new data-loss regression (`bug`). An unsupported UI wording preference yields only `minor`. Record decisions and reasons separately from automated results.

## Not selected

No new automated model calls, product paths, parsing rules or engine versions. The qualitative exercise runs separately from the stubbed suite.

## Selection

```tests
suite review-hooks
```
