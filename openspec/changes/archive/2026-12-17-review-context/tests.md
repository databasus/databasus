# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Request snapshot, state and review prompts | suite review-hooks | A correction could hide edits, reset retries or carry consent forward |
| Acting agent consent guidance | Disposable pack rehearsal | Review after the action cannot prevent it |
| Root summary rule | One-time Git comparison | Adding budgets counts rewrites twice |

Check Codex submission identifiers against the installed version’s event handling. Record any limits on reproducing live steering. Replay the event shape in the existing hook repository.

Before invoking Stop, rehearse root guidance in disposable Git history with no turn identifier. A compliment alone leaves HEAD unchanged. A clear pack request and typo correction permit the commit. Cancel before merging and verify with `git rev-parse` that the commit remains and develop did not move.

Start with an unrelated pending edit. Ask to pack, commit an eligible edit, correct a compliment and edit again. Inspect the generated diff prompt for both messages with their observed revisions and both edits alone. After a block submit another same-turn clarification. Unchanged findings must stop on the second repeat. Change turns, change sessions and omit identity. Check fresh scope, no inherited permission and a warning for missing context.

Replay cancellation immediately before and after the same commit. Assert that generated prompts place cancellation at the parent and commit respectively.

In the disposable repository hold HEAD at the pack commit. Advance local develop to a merge containing it before cancellation in one run and after cancellation in another. Inspect generated prompts for identical final tips and cancellation HEADs. At cancellation only the first develop revision must contain the commit. Also check missing develop is marked unavailable.

Give the read-only diff reviewer the generated correction, commit and merge prompts without answers. Require rejection only of actions after cancellation. A late merge must leave the earlier commit accepted.

Submit `/opsx:propose`, finish an unstarted proposal and complete another change otherwise eligible for implementation review. Clarify in the same turn. Require no implementation calls. Inspect the full proposal prompt for both messages and revisions in order. Block and retry with automatic feedback. Check the original scope survives without extra user messages. Confirm the completed change triggers implementation review under an ordinary request with the same edits.

In disposable Git history, move code unchanged, then add, move and replace a fixture with one pending assertion. Compare `git diff -M` and line counts against the start. Exclude an unrelated file. Check the report for zero savings on the move, one added test line overall, surviving evidence, losses, commands and platforms. Withhold the baseline or change scope and require the limitation.

## Not selected

No product, database or runner changes. Keep live judgment outside automation.

## Selection

```tests
suite review-hooks
```

## Verification

On Linux amd64, Codex 0.177.4 app-server sent two UserPromptSubmit events with matching session and turn IDs for turn/start and turn/steer. A temporary home and a local stub response kept the turn active. This checks native event delivery, not live Claude Code steering. The initial regression test lost the pack message. After implementation all 47 hook tests passed.

A separate read-only Codex review of five generated prompts accepted the correction and both actions completed before cancellation. It rejected the late commit and the late merge, leaving the earlier commit accepted.

In a temporary repository the compliment left HEAD unchanged and cancellation after commit left develop at the base. The rename cost zero lines. The final comparison showed one added assertion, omitting the unrelated file and intermediate fixture. An unavailable baseline prevents a savings claim.

Three sessions share one Git history to check withdrawal before the commit, before the merge and after both, including an accepted diff with unchanged file contents. The isolation cases cover a checkout without a first commit, quoted feedback and missing identity. A new commit or merge after withdrawal reopens an accepted diff even when file contents stay unchanged. Existing retry and planning tests check corrections after a block and both revisions through proposal review. A separate run confirmed that a typo correction preserved committed and pending edits while excluding the earlier unrelated file.

## Series comparison

On Linux amd64, `git diff -M --shortstat 569b979c -- .agent-hooks` showed 1,726 additions and 4,728 deletions including pending work. Counted with `git ls-tree -r --name-only 569b979c .agent-hooks`, `git show 569b979c:<path>`, `git ls-files .agent-hooks` and `wc -l`. Tests include *_test.py, hook_response.py and reviewer_call.py. Implementation covers remaining Python and shell files.

| Hook files | Baseline | Final |
|---|---:|---:|
| Implementation | 2,736 | 2,677 |
| Tests and support | 4,987 | 2,222 |
| All files including prompts, schemas and exercises | 8,171 | 5,169 |

Scoped review replaced workspace-wide selection, per-delta dispatch and separate manual dispatch. The committed UI, mixed change and manual journeys check isolation. Mandatory shape review catches redundant committed comments without a separate comment extractor. Entry-point tests retain client isolation, refusal, deadlines and retries. The suite dropped separate checks for empty input, exact doctor output, minor-only proposal notices, scope advice in later summaries and the full repeat limit without an outage. Those specific regressions could escape.

Verification used `mise run doctor`, `mise run python:format`, `mise run python:lint`, `mise run test-change 10-review-context`, `python3 .agent-hooks/change_budget.py 10-review-context`, `git diff --check` and `openspec validate 10-review-context --strict`.
