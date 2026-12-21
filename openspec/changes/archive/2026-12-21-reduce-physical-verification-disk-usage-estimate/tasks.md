# Tasks

## 1. Admit work using the agent's restore strategy

- [x] 1.1 Set `HasIncrementals` from the selected chain in the restore set estimate. Extend `TestGetPhysicalRestoreSetEstimates` for FULL and incremental selections. Add the optional agent capability to `backend/api/agent.yaml`, run `mise run generate-api`, propagate it through claim handling and run `mise run backend:lint`.
- [x] 1.2 Use `HasIncrementals` to include assembly in the staged maximum after checking for unknown inputs. Preserve the previous calculation for older agents and the shared reservation rules. Update `docs/glossary.md`. Check arithmetic and rounding in `TestPlanPhysicalRestore`. Cover omitted, false, true and unsupported claims, exact fit, one MiB short, reservation release and attempt counts in `TestVerificationClaimBudgetOfPhysicalBackups` and `TestVerificationClaimBudget`.
