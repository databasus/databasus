# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Root guidance and pack references | Instruction and link inspection | Shortening can lose worktree, security or consent boundaries |

Compare root AGENTS.md with its previous revision using git diff and wc -l. Resolve incoming links and check the headings consumed by reviewers with rg. Preserve security, worktree isolation, module rules, mandatory code shape, verification, pack consent and merge requirements.

Apply the instructions to the two examples in the delta. Verify that the agent reuses a nearby helper for identical inputs and leaves the wider redesign out, explaining its cost to the user. Check that unrelated defects in the same file stay outside the repair.

## Not selected

No executable, prompt, selector grammar or application behavior changes. No engine or automated test needs to run.

## Selection

```tests
none
```
