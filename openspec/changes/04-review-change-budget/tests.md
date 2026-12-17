# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Measurement and review | suite review-hooks | Commits can disappear or unrelated edits count |
| Glossary and workflow guidance | Planning rehearsal | A split can hide dependencies or lose evidence |

Combine 250 committed replacements with 250 staged, unstaged and untracked additions across comments, translations, fixtures, prose, schema configuration and an API contract. Delete 2,000 lines. Exclude generated output, OpenSpec artifacts, specs, lockfiles and unrelated edits. Report binaries separately. Both reviews must count a 501-line move as zero before and after staging without changing the index.

Grow a 290-line bug fix across requests. Check 300 and 301 with and without rationale automatically. Both reviews must reject unjustified 350, accept justified 500 and reject 501 with the same rationale. Remove the last uncommitted line and rationale. Both must report 500 and block until justification returns.

Reject mixed evidence of 490 owned and 20 unrelated lines in one file. With the 20 in the base, reproduce 490 after commit in both reviews, including manual review in a fresh checkout.

Check the glossary and planning instructions against these cases.

- Show an existing retry button that satisfies the request. Stop without proposals.
- Replace case F’s 110-line fixture in .agent-hooks/test-review-cases.md with one restored-row assertion. Reassess 392 of 501 lines. Moving the fixture elsewhere fails.
- Separate a 15-line restore fix including regression coverage from an unrelated 20-line scheduling fix.
- Justify 350 lines and explain why two linked contracts cannot ship separately.
- Split 501 necessary test lines by outcome. Each numbered part needs an estimate and must build and verify with only its declared prerequisites. Preserve every distinct check regardless of volume.
- Use the same declared 501-line behavior-preserving refactor with and without prior consent. Both reviews report 501 without blocking on size, including manual review in a fresh checkout. Only the agent checks chat and splits the unapproved case.

## Not selected

No product or runner changes.

## Selection

```tests
suite review-hooks
```
