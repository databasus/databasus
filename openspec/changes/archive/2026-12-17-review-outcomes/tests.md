# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Planning requirements | Delta comparison | Removing fixed totals could lose a decision |
| Implementation, interface and timeout requirements | Scenario comparison and strict validation | Consolidation could silently weaken refusal or verification |

Compare both deltas with the main requirements by observable consequence, including examples merged into a common rule. Run openspec validate 05-review-outcomes --strict.

- An existing operation covering the entire request makes a redundant series removable.
- Check a second delta contradicting the proposal, then opposite retry rules found only in two deltas. Require `mismatch` identifying both conflicting requirements in the latter case.
- In one file, distinguish an unrelated old layout defect (advisory `baseline`) from a newly forbidden import (blocking `architecture`). Check that worsening a violation also blocks and explicit local repair rules apply in formerly exempt directories.
- Judge a redundant restore fixture separately from a missing access assertion. Credit existing reproductions. One-time evidence can cover a low-impact retry case but cannot replace required bug reproduction. Size alone cannot justify deleting tests.
- A paraphrasing comment triggers code shape. Earlier comments retain at least advisory coverage. Review screens and dictionaries, skipping frontend tests alone. Missing reviewers and exhausted deadlines block acceptance. Preserve category effects, selectors, retry limits, concurrency and client isolation.

Search affected requirements for fixed reviewer totals. Map retained outcomes to launcher roles. Preview the merged specs in a temporary copy and check that references still resolve. This checks the contract only.

## Not selected

Only OpenSpec artifacts change. The existing dispatcher and tests stay untouched. There is no product or runner change.

## Selection

```tests
none
```
