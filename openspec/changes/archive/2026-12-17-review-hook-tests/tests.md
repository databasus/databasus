# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Hook repository fixture and shared reviewer tests | suite review-hooks | Removing cases may hide lost blocking, routing or retries |
| Path, client, profile and launch checks | suite review-hooks | Consolidation may miss client-specific permissions or stale results |

Use the surviving entry-point journeys to demonstrate relevant and irrelevant edits, staged and pre-existing changes, generated exclusions, mandatory shape rejection and repair, advisory acceptance, invalid plan refusal before dispatch, and recovery after reviewer failure. Keep the starter and manual flows for each client, deadlines, nested-hook prevention and profile isolation.

In the existing manual failure journey keep both CLI stubs installed. Fail the selected client, require a failed review and verify zero calls to the other client. Keep the synchronization barrier in proposal, implementation and manual journeys. Derive participants from the independently expected assignments for that scenario, including applicable quick checks. Require every eligible reviewer to reach the barrier before any finishes so a worker cap or separate waves fail.

Keep client configuration parity, trust and private answer checks. Keep assertions that the assigned context and excluded paths reach the intended role. Drop exact prose and simulated claims of reviewer insight. Check that a deliberately wrong decision in a disposable copy fails a surviving flow, then remove the mutation. Compare wc -l across hook tests and private test helpers before and after and name each lost outcome, if any.

Confirm grammar coverage with `python3 -m unittest discover -s scripts -p 'test_plan_test.py'`. The parser is the authoritative owner for invalid selectors.

## Not selected

The parser and runner are unchanged. The focused parser command checks the surviving evidence. No other scripts, live reviewer judgment or database engine is affected.

## Selection

```tests
suite review-hooks
```
