# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Website installation skill and `llms.txt` | Website build and byte comparison in task 1.1 | Check that the installation link matches the exported `/SKILL.MD`, the file reaches that URL unchanged and the running instance link matches the server route. |
| First server startup | Walkthrough in tasks 1.1 and 2.1 | Follow each guide independently. Start Compose once, create the first account as soon as the server is ready and immediately issue its token. |
| Instance skill, embedded document and fixed route | `TestRouter` | Exercise both modes, anonymous access, exact body and media type, cookie behavior and rejection of conflicting credentials alongside the other public docs. |
| Development proxy | Frontend lint, build and the proxy match check in task 2.3 | A mistaken prefix can return the application page or forward unrelated routes. |
| Guide examples, architecture and `api-design` rule | Walkthrough in tasks 1.1 and 2.1 | Compare commands and examples with the CLI and contract. Check one Compose start and token issuance for new and existing accounts. Select physical backups only on Server and by request. Export and privately deliver the key only to root admin. A workspace owner without that role gets no key even if the agent holds a root admin token. |
| Account setup and return visit | Same walkthrough for both guides in tasks 1.1 and 2.1 | Give the user their sign-in URL, email and generated password. Check that the agent saves the token in the user's credential manager and reports its location. Reuse the user's saved token for the same account and instance. Replace a lost token for their signed-in account with the token command alone. Suggest revocation only when the token is no longer needed. |
| Follow-up questions in the instance guide | Same one-time walkthrough in task 2.1 | Trace missed runs from `getBackupConfig` schedules to `listLogicalBackups` or `listPhysicalBackups`. Check recovery points against available backups and, for WAL, `getWalStreamStatistics`. Find the last successful recorded database restore via `listRestores` across logical backups. Neither a completed backup nor a successful check in `listVerifications` counts as an actual restore. |

## Not selected

- Website and proxy publication checks run in the tasks because the selector grammar has no website build or development proxy suite. No existing screens, translated pages or browser scenarios change.
- No engine versions, backup workers, key export, storage, Desktop packages or Docker image definitions change. The guides use existing operations. A real external AI client trial is separate from checking the published instructions.
- Console behavior and review hooks are unchanged. Check the prose against its sources without automated wording tests.

## Selection

```tests
backend ./internal/app -run ^TestRouter$
```
