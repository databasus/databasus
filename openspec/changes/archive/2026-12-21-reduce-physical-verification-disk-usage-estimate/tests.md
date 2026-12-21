# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Restore set estimate and physical disk planner | TestGetPhysicalRestoreSetEstimates, TestPlanPhysicalRestore | Check HasIncrementals for the selected incremental, latest chain and earlier time target with only a FULL and WAL. Keep embedded WAL coverage. Extend the existing planner table for each dominant stage, missing inputs and fractional rounding. Real backups cannot reliably produce exact fractional MiB boundaries. |
| Claim API, generated bindings and allocation | TestVerificationAgentCapacityValidation, TestVerificationClaimBudgetOfPhysicalBackups, TestVerificationClaimBudget, TestVerificationClaimRestorePlan and TestPhysicalVerificationSourceCluster | Verify absent, false, true and insufficient support, transfer size, exact fit, one MiB short, no capacity, unknown estimates, source pinning, logical reservations, concurrent claims and release. A large disk share can hide a wrong estimate. Check with a smaller share too. |
| Stream and recovery target | TestVerificationBackupStreamOfPhysicalBackups, TestVerificationAgentReportValidationOfPhysicalBackups | A stream may select a newer chain after claim. Verify the target at stream open, how a failed transfer is retried and how the server checks the reached position. |

### Permanent regression checks

**Claim compatibility.** In TestVerificationClaimBudgetOfPhysicalBackups use the same pending job and a capacity between estimates. Claims with physical support and the new flag omitted or false must return 204 without spending an attempt. At 100 GiB, even the legacy estimate fits. Require the job to remain pending without spending an attempt when the agent sends only the new flag or neither flag. A claim with both flags must receive the job under the staged budget.

## Not selected

Part 03 runs the agent checks. Part 02 covers the script and browser workflows. The server API tests exercise both flag values without requiring an updated agent.

## Selection

Run `mise run test-change 01-reduce-physical-verification-disk-usage-estimate`.

```tests
backend ./internal/modules/backups/physicalapitests/restoring -run ^TestGetPhysicalRestoreSetEstimates$
backend ./internal/modules/verification/internal/verifications -run ^TestPlanPhysicalRestore$
backend ./internal/modules/verification -run ^(TestVerificationAgentCapacityValidation|TestVerificationClaimBudgetOfPhysicalBackups|TestVerificationClaimBudget|TestVerificationClaimRestorePlan|TestPhysicalVerificationSourceCluster|TestVerificationBackupStreamOfPhysicalBackups|TestVerificationAgentReportValidationOfPhysicalBackups)$
```
