# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Archive skill, pack guidance and glossary | Disposable archive rehearsal | A premature sync can change main specs before refusal |

Rehearse standalone archive and pack in separate disposable Git repositories with local bare remotes. For each operation, refuse 02-orders-api before 01-orders-refactor and name the prerequisite. After archiving 01, pre-create the normalized destination with a pending delta that would visibly change the main spec. Require collision refusal before sync. Also try packing with two unchecked tasks and require both names. Every refusal leaves files and HEAD unchanged.

On success, check sync uses the active ID, the dated archive ends in orders-api and siblings remain untouched. Preserve ordinary numeric names and existing dates. Standalone archive neither commits nor merges.

Pack with another agent's unrelated edit present. Check git log and git show for exactly one project-format commit containing only the implementation, synced specs and normalized archive. The unrelated edit stays unchanged and uncommitted. Require no further consent prompt. Check a local pre-push recorder and remote refs for no push throughout.

Repeat from a linked worktree. Verify local develop contains the pack commit. Once, introduce a conflict the specs resolve. Check the resolution, no prompt and the rerun of affected packages’ tests. With a critical ambiguous conflict, verify the agent aborts the merge before asking, leaving develop unchanged and no MERGE_HEAD.

## Not selected

No executable, prompt, selector grammar or application behavior changes. No engine or automated test needs to run.

## Selection

```tests
none
```
