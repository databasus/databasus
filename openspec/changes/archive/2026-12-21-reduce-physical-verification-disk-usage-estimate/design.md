# Design

## Context

See [motivation](proposal.md#why) and the [disk and integrity contract](specs/physical-backup-verification/spec.md). Paths below are relative to `backend/internal/`.

- `modules/verification/internal/verifications/physical_restore_plan.go:9-38` adds all copies. `claim_service.go:52-100` subtracts running reservations from configured capacity before assigning the larger of the estimate and the job's share, capped by the remainder.

## Goals / Non-Goals

One claim must cover the selected restore strategy through recovery. Keep the boundaries in [backend rules](../../../backend/AGENTS.md#verification-agent) and [architecture](../../../docs/architecture.md#verification-agent). The agent uses the container API, shared libraries, engine code and generated agent client. Storage access and decryption stay on the server. Keep one recovery implementation, the current transfer format and the isolated, unprivileged container. Scheduling uses configured capacity. The agent reports no live measurement of free space on the host.

## Decisions

### Select the estimate at claim

Add optional boolean `canUseStagedPhysicalRestore` to `backend/api/agent.yaml:215-228` and regenerate. Part 03 advertises it alongside physical support in `agent/api/api.go:178`. Forward the flag through the claim batch. Keep physical eligibility independent. Default absent or false to the current calculation. Agents update independently, so changing the estimate for all callers could underfund running installations. No endpoint, assignment field, token or version check changes.

Set `RestoreSetEstimate.HasIncrementals` from `len(set.Incrementals) > 0` when the catalog summarizes the selected set (`modules/backups/internal/physical/chains/restore_set_estimate_service.go:114-139`). After the unknown-input guard, the staged planner includes assembly only when this flag is true. Inferring chain composition from embedded WAL counts would couple assembly to how the catalog counts overlapping segments. The flag needs no extra query, stored column or wire field. At recovery the script follows the downloaded chain, which can differ from the estimate at claim.

Keep estimation in verification, using the spec's maximum of four stages and one final rounding. Extraction conservatively allows every archive alongside all unpacked inputs. Retain the compressed WAL during assembly and allow overlap with its plain copy during preparation. Replay needs space for plain WAL and database growth. A flat multiplier misses WAL-heavy restores. No storage reads, persisted changes or new size probes are needed at claim.

Keep the existing unknown-input rule, transfer size, reservation release, logical planning and runtime watcher. A job that fit at claim can outgrow its limit before download or during replay. Preserve the stream-time target and retryable disk failure instead of silently switching recovery points or enlarging reservations.

## Risks / Trade-offs

- Compression varies and the source can grow. The FULL ratio still approximates incremental expansion. Retain the reserve and enforcement in `agent/runner/diskwatch_linux.go:40-64`.

## Migration Plan

Deploy the compatible server contract and regenerate the matching agent together. Existing agents keep their prior budgets until they update. Existing claims retain their limits. For rollback, return to the previous server and matching agent via the existing update path. No stored backup conversion or database rollback is required.
