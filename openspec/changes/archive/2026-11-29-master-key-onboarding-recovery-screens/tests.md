# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Contract: new onboarding-step operation and problem code, `pendingOnboardingSteps` in the backup status, deleted acknowledgment operation and flag | `backend ./internal/modules/instancebackups/...` | Every test of the module that reads the backup status goes through the regenerated client, which checks responses against the contract. The master-key tests used the deleted operation |
| New problem code `onboarding_step_out_of_order` in `lib/apierror` | `backend ./internal/lib/apierror` | Its code test lists every code with its status and title |
| `instancebackups/internal/onboarding`: order, completions, out-of-order refusal, key-step state | `backend ./internal/modules/instancebackups/...` | The new `TestCompleteOnboardingStep` covers the spec scenarios, and the status service now asks the onboarding service for the pending list |
| Recovery carrying the completions | `backend ./internal/modules/instancebackups/...` (its `e2e` package) | The recovery-cycle test completes a step on the lost installation and checks the recovered one |
| Migration creating `instancebackups_onboarding_steps` | `backend ./migrations`, `suite upgrade` | The migration tests apply every migration, and the upgrade test runs the new migration on data of the previous release |
| Master-key onboarding page: pending steps, per-step wait, scenes and their clock | `frontend src/pages/master-key-onboarding` | The page's screen tests cover the steps, the wait, the key step and the completions; the recovery step's screen tests cover the scenes, and the clock has a unit test |
| Language step: `LANGUAGE` first in the step order and the contract enum, the tile screen and its copy | `backend ./internal/modules/instancebackups/...`, `frontend src/pages/master-key-onboarding`, `frontend src/shared/i18n/dictionaries.test.ts`, `suite browser-ui`, `suite e2e-browser` | Every walk of the onboarding now starts with the language step, and the step counts change |
| Shared theme roles `database-backup` and `databasus-backup`, the same in both themes | `frontend src/shared/theme`, `frontend src/pages/master-key-onboarding` | `ThemeCssVariables.test.tsx` checks how theme roles reach the document on a theme change, and the recovery step's theme test checks that the backup colors stay the same after a switch to the dark theme |
| `BrandNavbar` option `shouldHideControlsOnMobile`, turned on only by the onboarding | `frontend src/shared/ui/BrandNavbar.test.tsx`, `frontend src/pages/auth`, `suite browser-ui` | The sign-in page renders the same header without the option, and the browser UI onboarding walk checks the hidden and visible controls at both widths |
| Onboarding as the application sees it | `frontend src/app/ui/WorkspaceNavigation.test.tsx` | Its onboarding test expects the application after the key step, which now happens only once no step is pending |
| Floating notice selector and status fixtures | `frontend src/widgets/instance-backup-status`, `frontend src/pages/instance-settings/ui/instance-backups` | The selector reads the pending list instead of the deleted flag, and both test sets build statuses with it |
| `usePrefersReducedMotion` moved to `shared/hooks` | `frontend src/pages/databases/wal-monitoring` | WAL monitoring switches to the shared import and uses the hook to turn off chart transitions |
| `onboarding_step_out_of_order` mapped to its text in `translateApiError.ts` | `frontend src/shared/i18n/translateApiError.test.ts` | It checks how contract codes are translated |
| New keys and the new problem code in the seven interface dictionaries | `frontend src/shared/i18n/dictionaries.test.ts` | It checks that every dictionary has the same keys and safe interpolation |
| Browser UI onboarding scenario and its status fixture | `suite browser-ui` | The scenario in `frontend/browser/scenarios/instanceBackups.spec.ts` walks the onboarding in the production build, at 1280 and 320 pixels, in both themes, and every browser scenario uses the shared status fixture |
| Root-admin sign-up helper and clock in `e2e/browser/scenarios/application_screens.py` | `suite e2e-browser` | Every scenario that signs up or signs in root admin passes through `complete_onboarding`, the clock installed in `open_application` affects every scenario's page, and the recovery scenario meets the onboarding after a recovery |

## Not selected

- Other backend modules: none of them reads the backup status or the master-key acknowledgment, and `users` only answers the existing root-admin check.
- `suite e2e-unit`, `suite lifecycle` and `suite lifecycle-interruption-checks`: the change touches only a browser end-to-end scenario helper, not the suite's runner, start or cleanup.
- The website and `assets/how-cloud-independence-works.html`: they are not changed, and no test reads them.
- `suite review-hooks` and `suite scripts`: no hook or repository script changes. The `api-design` skill edit is documentation.

## Selection

```tests
backend ./internal/modules/instancebackups/...
backend ./internal/lib/apierror
backend ./migrations
frontend src/pages/master-key-onboarding
frontend src/app/ui/WorkspaceNavigation.test.tsx
frontend src/shared/ui/BrandNavbar.test.tsx
frontend src/pages/auth
frontend src/widgets/instance-backup-status
frontend src/pages/instance-settings/ui/instance-backups
frontend src/pages/databases/wal-monitoring
frontend src/shared/i18n/dictionaries.test.ts
frontend src/shared/theme
frontend src/shared/i18n/translateApiError.test.ts
suite browser-ui
suite upgrade
suite e2e-browser
```
