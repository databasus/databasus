# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Measurement and review | suite review-hooks | Commits can disappear or unrelated edits count |
| Glossary and workflow guidance | Planning rehearsal | A split can hide dependencies or lose evidence |

Combine 250 committed replacements with 250 staged, unstaged and untracked additions across comments, translations, fixtures, prose, schema configuration and a handwritten manifest. Delete 2,000 lines. Exclude backend/api/openapi.yaml, mise lock sidecars, generated output, OpenSpec artifacts, specs, lockfiles and unrelated edits. Report binaries separately. Both reviews must count a 501-line move as zero before and after staging without changing the index.

Grow a 290-line bug fix across requests. Check 300 and 301 in the automatic retry flow. Both reviews must reject unjustified 350, accept justified 500 and reject 501 with the same rationale. Remove the last uncommitted line and rationale. Both must report 500 and ask for simplification and remeasurement before justification.

Reject mixed evidence of 490 owned and 20 unrelated lines in one file. With the 20 in the base, reproduce 490 after commit in both reviews, including manual review in a fresh checkout.

Use one shared hook journey for the limits, moves and exclusions. Check fresh clones, mixed ownership and the extra combinations of file types and rationales once in disposable repositories. Check the glossary and planning instructions against these cases.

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

## Planning rehearsal

Checked the generated proposal and apply instructions alongside the initial scope check in AGENTS.md.

- Show Retry and stop if manual retry suffices. For case F, replace the fixture in the plan with the restored-row assertion. Revisit the remaining 392 lines. If reuse brings the total to 300, omit the rationale. If 392 remain, explain which distinct check a further cut would lose.
- Keep the 15-line restore fix with its regression check and plan the independent 20-line scheduling fix separately.
- For a 350-line restore change, justify the coupled API and client contracts when the client needs the new response to display a required warning. Keep the end-to-end check with both so no intermediate release can silently lose the warning.
- For 501 necessary test lines, verify restore correctness in 01 (250 lines, no prerequisites) and permission refusal in 02 (251 lines, requires 01 for setup). Both build with their declared dependencies. Keep both checks.
- For the same declared 501-line refactor, proceed with verified prior chat approval and split without it. Neither review infers approval.
