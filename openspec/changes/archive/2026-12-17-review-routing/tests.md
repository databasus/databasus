# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Scoped patch definition, change selection, quick gates, manual review and profile state | suite review-hooks | Unrelated files can reopen a change or an earlier commit can disappear |
| Full role assignment, result checks, prompts, manual guidance and retries | suite review-hooks and reviewer exercises | Duplicate or invalid findings can expand scope or hide an unresolved defect |

Use two changes in the existing temporary repository. Block the first, edit only the second and confirm no full call for the first. Repair the first and require its repeat to retain the original blocker. After acceptance edit only the second again. Check no new call or lost acceptance for the first. With both changes completed and accepted, start a request with a clean tree, edit and commit only a file owned by the first change and finish clean. Require full review of the first alone, including earlier edits, and preserve the second’s acceptance. Also change just an owned artifact and require reevaluation even though the counted size stays fixed. Preserve client and profile isolation.

Reopen a task in the first change and commit a component and browser reference. Edit a second component while work remains unfinished. Confirm quick UI review sees only the second edit. On completion edit that component again alongside an unrelated UI file. Require one interface decision for both owned components and a separate automatic quick check for the unrelated edit. Finish the second change and commit the remaining edits.

With a clean tree, named manual review of the first must see the committed UI and reference, with no review of the second. Leave an unrelated UI edit pending outside both changes. Named manual review of the backend-only second change must skip UI and explain why. Unnamed review must dispatch both, each with its own complete patch and UI decision. Neither receives the unrelated path. Keep manual exit semantics.

Finish a proposal with two related deltas alongside an unfinished proposal and an unrelated guide edit. Require full ownership of the completed proposal, quick necessity for the unfinished one and quick checks for the guide. Include an HTTP operation missing required pagination. Check that only quick architecture owns the API decision before completion and only full architecture owns it on completion. Also exercise a test-only proposal.

In the same repository, edit the agent API error format and add a feature inventory to AGENTS.md during unfinished work. Inspect assignments for the applicable rules and paths. Require quick architecture and diff to block the respective violations. Commit both edits and finish the change. Require only full architecture and documentation to receive those decisions, with blocking `architecture` and `docs` results. Check that the generated files and user API contract stay excluded. In one repair request, correct the API response and replace the inventory with a lasting rule about agent behavior. Verify both edits reach only their respective full owners on repeat, with no overlapping quick assignments. Require acceptance. In the reviewer exercise, give the documentation reviewer both versions and verify it rejects the inventory but permits the new rule under the instruction-content criterion.

In a separate implementation turn, check only the final task after committing an unreviewed redundant comment. Inspect the diff supplied to the shape reviewer or reconstruct it from the supplied revisions and paths. Check the added lines include the committed comment before requiring rejection. Remove the comment and verify the repeat’s evidence shows the removal or the repaired patch without that addition before accepting. Check architecture and documentation across requests and include a no-edit summary. Assert coverage without fixed reviewer counts.

In an existing full review with no documentation edits, confirm the documentation assignment includes task verification. Return a `docs` finding for a checked task missing its promised verification. Require a blocker and a valid review verdict.

Return a test-design category from planning architecture and a missing-test category from implementation simplification alongside a genuine blocker. Require an unavailable verdict without an unrelated repair request. At both stages use the existing result fixture to return one blocker twice plus a distinct consequence on the same path. Require each distinct blocker once in the report, unresolved set and repeat request. A tests reviewer reporting a leaked process as `bug` must block as a defect on initial and joint repeat review. Recover the unavailable role and confirm the independent blocker survives until resolved. Keep advisory findings nonblocking. Run the existing test-review exercises with the new owners on both stages and compare against the answer key.

Compare the acceptance request after a repair with first acceptance. Both should request the same final summary without a list of fixes. Check the apply guidance against that request.

## Not selected

No client configuration, application code, database or runner changes. Automated calls use the existing stubs. The separate exercise checks reviewer judgment.

## Selection

```tests
suite review-hooks
```
