# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Landing pages `app/(en)/page.tsx`, `mysql-backup`, `mongodb-backup`, `sqlite-backup` and their `content/<locale>.tsx` copies | none | The website has no test runner. `pnpm build`, `pnpm lint` and the checks of tasks 1.1 to 1.4 cover them |
| New `website/scripts/publish-markdown-versions.mts`, run as `postbuild` | none | The script checks its own output on every build (design decision 5); tasks 2.2 to 2.4 verify it |
| `website/package.json` and `website/pnpm-lock.yaml` gain two development dependencies | `suite scripts` | `scripts/dependency_verification_test.py` copies the real website manifest and lock into its fixture and runs dependency verification on them, so a new pin it rejects fails there; `mise run verify-deps` in task 2.1 checks the same rules directly |
| `app/robots.ts` replaced by `public/robots.txt`; `public/llms.txt` links | none | Static files checked by tasks 3.1 and 3.2 |
| `website/AGENTS.md` | none | Documentation |

## Not selected

- `frontend src/shared/i18n`: `websitePages.test.ts` reads `TRANSLATED_PATHS` from `website/app/i18n.ts`, which this change does not touch.
- `suite review-hooks`: no hook or reviewer prompt changes.
- Backend, frontend application code and every end-to-end suite: nothing outside `website/` changes.

## Selection

```tests
suite scripts
```
