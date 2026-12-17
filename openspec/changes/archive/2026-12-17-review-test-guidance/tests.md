# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Testing skill and “Which tests to keep” in docs/testing.md | Planning examples | Blanket rules can force duplicate tests or drop a real safeguard |

Read the proposed guidance against cases A, F and G in .agent-hooks/test-review-cases.md. Reuse A’s existing row check unchanged, extend F’s restore with the missing record assertion and ask about G’s costly wake-specific fixture. Contrast the foreign-cluster example E, where a success check cannot establish safe refusal. Verify that the task and test instructions in openspec/config.yaml still point to “Which tests to keep” in docs/testing.md.

Check that a single Go case can stand alone and two short setups can stay inline when a helper would obscure the inputs. A change to an async hook’s error message should only require checking the affected message. If the change also affects which response wins, require evidence that a stale response cannot overwrite a newer one. These are one-time checks of written rules.

## Not selected

No executable, prompt, selector grammar or application behavior changes. No engine or automated test needs to run.

## Selection

```tests
none
```
