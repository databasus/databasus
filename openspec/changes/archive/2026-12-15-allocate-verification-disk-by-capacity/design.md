# Design

## Context

See [the incident](proposal.md#why). The log captured 6513015267 bytes when the agent cancelled the restore. The completed restore's peak is unknown. The reported ceiling, 6225395712 bytes, is exactly 5937 MiB.

Paths below are relative to `backend/internal/modules/verification/internal/verifications/` unless they start at the repository root.

- `restore_plan.go:36-56,68-89` chooses logical parallelism by estimated peak, or uses a one-job estimate when metadata is missing. `logical_method.go:117-129` forwards that estimate as the reservation and limit.
- `physical_restore_plan.go:17-37` estimates unpacked backups from the root FULL's compression ratio and uses the root data size for the reconstructed cluster. `physical_method.go:172-199` uses that estimate directly, with one job. This is a forecast. The query in `backend/internal/engines/postgresql/physical/source.go:64-73` sums non-template database sizes, while `backend/internal/agent/container/container.go:52-63` measures both the PostgreSQL directory and temporary files.
- `claim_service.go:45-100` sums reservations before locking pending candidates. `verification_repository.go:118-164` counts only running rows and saves the assigned reservation. `backend/internal/agent/runner/job_execution_linux.go:72-118` converts the assigned MB to bytes. The watcher cancels at or above the threshold (`backend/internal/agent/runner/diskwatch_linux.go:43-57`).

## Goals / Non-Goals

**Goals**

Keep the estimate available for admission, use one allocation rule for both methods and keep the committed reservation equal to the enforced limit.

**Non-Goals**

No additional reads from backup storage, negotiation with the running agent, new configuration, migration or changes to restore commands. The server knows the declared capacity, not the host's available filesystem blocks.

## Decisions

### 1. Apply the disk share after selecting a restore plan

Keep the existing method-specific estimates. Plan logical jobs against all remaining disk, including the eight-job cap, the TimescaleDB restriction and the distinction between absent and empty index lists. Keep the physical formula and the fallback to all positive remaining disk when inputs are unknown. Preserve the existing queue order and checks for missing restore sets and agent capabilities.

Compute capacity and share once per claim in the verification module. For each eligible candidate, apply the [shared disk rule](specs/backup-verification/spec.md) to the rounded estimate. Use integer MiB, floor the division and treat zero concurrency as one for the share. Keep the existing CPU fallback. A nonpositive remainder admits nothing. Never shrink an oversized estimate to fit. Apply the same rule to the logical fallback. A physical fallback already requests the entire remainder.

For example, with 36 GiB and one concurrent verification, two logical jobs need 36536 MiB and three need 37536 MiB. Choose two and allow 36864 MiB. With 24 GiB and two concurrent verifications, a 15000 MiB restore may use more than the 12288 MiB share. The next verification can receive at most 9576 MiB.

A fixed multiplier would still ignore available capacity. Giving every restore all remaining disk would serialize work. Using the share as a hard cap would also withhold large restores that fit and reduce logical parallelism. Dividing by the number of currently idle slots would make the share depend on timing and require another input.

### 2. Make one reservation for the selected verification

Keep the rule inside the verification module, following `docs/architecture.md:148-149,175-180` and `backend/AGENTS.md:24-30,45-67`. Let the planners own estimates and fit decisions. Derive the final budget in one place when the claim selects a candidate. Use that single integer for both `reserved_disk_mb` and the existing numeric `maxContainerDiskMb` response. Keep estimate and budget names distinct in the plans (`verification_method.go:65-82`). Never reserve for unselected candidates.

An agent-only increase would let a second claim reuse the extra space. Separate calculations in each method could diverge. Existing running rows already record their limits, so recomputing them after an upgrade or a capacity change would misrepresent what those agents enforce.

### 3. Serialize reservations per agent

Two overlapping claims can read the same sum and then lock different pending rows with `SKIP LOCKED`. Before reading the sum, lock the active agent row with `FOR NO KEY UPDATE` in the claim transaction through the existing agents service (`service.go:37-40`) and its repository (`backend/internal/modules/verification/internal/agents/agent_repository.go:23-30`). Hold the lock through assignment or rollback. Recheck that the agent is present, active and eligible after waiting. Keep capacity from the claim. Read the sum in a separate statement so it sees the preceding commit under PostgreSQL's [Read Committed isolation](https://www.postgresql.org/docs/19/transaction-iso.html#XACT-READ-COMMITTED). Keep the pending queue lock and selection order.

[Row locking](https://www.postgresql.org/docs/19/explicit-locking.html#LOCKING-ROWS) works even with no running verifications. Locking only running rows leaves that case unprotected. A global lock would block unrelated agents. Keep SQL inside repositories and pass the transaction through context as required by `backend/AGENTS.md:55-67`.

### 4. Keep the existing agent contract

Clarify the field descriptions in `backend/api/agent.yaml:285-296` and regenerate the bindings per `docs/architecture.md:248-251`. Keep both fields and units. Distinguish the estimate from the assigned budget in `docs/glossary.md:145-146` and update the comment in `backend/internal/agent/runner/job_execution_linux.go:72-76`. Add **Disk share** to the glossary. It is the agent's configured disk capacity divided by its maximum concurrent verifications, rounded down to whole MiB. A verification can receive more than its share when its estimate is larger, or less when earlier reservations leave less available and the estimate still fits. A separate estimate field would require more protocol surface without changing the agent's decision. Verify the existing watcher and failure paths unchanged.

## Risks / Trade-offs

- Larger reservations can delay a second large restore. The server still considers smaller pending work and releases a reservation when the run leaves running status.
- A restore can still exceed its share or exhaust the host disk. Enforce the assigned ceiling and retain the existing failure handling. The agent samples usage periodically, so a measurement can exceed the threshold.
- Claims briefly contend with updates to the same agent. Lock only that agent, keep the transaction local to assignment and never wait for the restore inside it.

## Migration Plan

Deploy the server with the updated planning rule. Already assigned verifications retain their recorded budgets. A rollback restores the old rule for new claims and continues to honor recorded reservations. No agent rollout or data rewrite is required.
