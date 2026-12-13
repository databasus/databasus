# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Full proposal review and testing guidance | Proposal gate, validation and interface cases in the review hook suite | Inspect the actual role request through the test client. Check that a success-only restore plan calls for a blocking test design finding and an observable data check. Verify the independent task review, both client profiles and concurrent startup of all eligible reviewers with and without interface review. |
| Implementation tests and simplification prompts | Implementation gate, interface and reviewer profile cases | Check the instructions sent to each role for contract evidence, blocking unsupported internal mocks, justified external failures and materially simpler alternatives. Include production and test code. Prompt edits also affect stored acceptance. |
| Result schemas, blocking instructions and review jobs | Schema, client launch, budget, repeat and manual review cases | Return controlled findings through the reviewer boundary. Check concurrent startup of quick and full reviewers in manual review, the verdict, actionable feedback, exit status, recovery from missing reviewers, repeat scope and acceptance summary. |
| Hook test fixtures | Review hook suite | Shared client substitutes and reviewer count assumptions can affect unrelated hook cases. |

## Not selected

- No changes to the selector parser, repository scripts or their launch commands. The review hooks have their own suite.
- No application, screen, database engine, browser workflow or deployment changes. Examples about SQL, S3 and UI behavior are review criteria.
- Live model calls would make the suite depend on credentials and variable model output. Use the existing reviewer substitutes to verify the hook contract. Avoid snapshots of complete prompts, exact prose or internal scheduling order.

## Selection

```tests
suite review-hooks
```
