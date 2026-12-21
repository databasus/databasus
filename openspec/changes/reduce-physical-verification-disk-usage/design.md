# Design

## Context

See [motivation](proposal.md#why) and the [disk and integrity contract](specs/physical-backup-verification/spec.md). Paths below are relative to `backend/internal/`.

- `modules/backups/internal/physical/restorestream/writer.go:37-123` streams decrypted, still compressed backups with their manifests, WAL, history and timeline, then writes the transfer checksum list. `modules/verification/internal/verifications/physical_method.go:249-274` records the recovery target at stream open.
- `agent/runner/job_execution_linux.go:103-153` starts disk monitoring before downloading either kind of backup. `agent/runner/runner_linux.go:186-252` retries the download. `agent/restore/restorer.go:18-41` copies the stream into a file inside the container.
- `engines/postgresql/physical/recoveryscript/recovery_script.sh:405-528,566-577,885-938` extracts and verifies the bundle, builds a cluster even for one FULL and prepares a plain WAL archive. The user and the agent share this script.
- `modules/verification/internal/verifications/physical_restore_plan.go:9-38` adds all copies. `claim_service.go:52-100` subtracts running reservations from configured capacity before assigning the larger of the estimate and the job's share, capped by the remainder.

## Goals / Non-Goals

One claim must cover the selected restore strategy through recovery. Keep the boundaries in [backend rules](../../../backend/AGENTS.md#verification-agent) and [architecture](../../../docs/architecture.md#verification-agent). The agent uses the container API, shared libraries, engine code and generated agent client. Storage access and decryption stay on the server. Keep one recovery implementation, the current transfer format and the isolated, unprivileged container. Scheduling uses configured capacity. The agent reports no live measurement of free space on the host.

## Decisions

### Complete the download before starting recovery

```text
server TAR --> container extraction --> transfer verification
                                      |
                                      v
              unpack one --> check manifest --> release archive --> repeat
                                      |
                 +--------------------+--------------------+
                 v                                         v
         verified FULL only                      FULL and incrementals
         validate and rename                     combine, release inputs
                 +--------------------+--------------------+
                                      v
                         prepare WAL --> recover --> check
```

Replace the physical download destination with a fresh, fixed staging directory below the measured restore root. Feed the HTTP body to the container's TAR extractor over stdin. Keep logical downloads on the existing file path. Reuse the download loop and separate container executions for extraction and recovery. This stops the 60-second idle reader when transfer ends, before long local verification begins. Writing the outer TAR first costs another copy. Decompressing nested archives on arrival would consume them before their trailing checksums are available.

Keep TAR parsing in the container extractor. Confine writes to the fresh staging directory and reject unsafe paths and links during extraction. The server already names the entries and numbers incrementals (`modules/backups/internal/physical/restorestream/writer.go:51-119`). Reuse the script's numbered walk and required archive and manifest checks. The server assigns consecutive numbers, so the agent needs no separate numbering check.

The server lists every artifact in bytewise path order (`modules/backups/internal/physical/restorestream/checksum.go:42-56`). Before unpacking backups, use `sha256sum` on the extracted regular files in that order, excluding only the root `MANIFEST.sha256`. Compare the result directly with that file. This single comparison checks contents and coverage without parsing paths from the manifest or hashing twice. Require successful extraction and checksum generation. Retry incomplete transfers, including a truncated TAR or missing final list. Reject a completed transfer with a mismatched list.

Remove the interrupted download's files before requesting another stream. Leaving a previous directory beside a fresh one still counts against the disk limit. A fresh automatic stream can select a different chain in the claimed source cluster. Appending to the previous extraction could include a stale incremental or WAL. Keep the five-attempt download limit, backoff, idle detection, cancellation and `410` handling. Preserve stream and command failures separately. When the extractor exits early, retain its disk diagnostic even if writing stdin also fails (`agent/container/dockerengine.go:247-302`). Ensure the previous writer has stopped before another attempt. Abort on failed cleanup. Classify local setup, cleanup and out-of-space errors as agent failures, applying the assigned budget message for disk exhaustion. Preserve redaction. Cancellation discards the container without reporting a bad backup.

### Confine destructive operations to agent-owned inputs

Give the shared recovery script a distinct agent entry for an already extracted bundle, with mandatory verification and fixed working paths. Keep the ordinary path and URL entry points, including manual `--verify-backups`, free of this cleanup. Never infer ownership from a filename or from verification being enabled. Keep the destination guards and the major-specific layout in `recovery_script.sh:136-174,532-566`.

Process FULL then each incremental in numeric order. Fail on decompressor or extractor error, including a failed producer with successful downstream TAR. Require the companion manifest, run the current PostgreSQL manifest check and release only that archive on success. Keep all verified directories until native assembly succeeds. Removing input directories earlier would lose blocks required by later incrementals. Remove the reconstruction tree before preparing archived WAL. Keep plain recovery files, history and the chosen timeline through replay. Drop their temporary sources only after successful preparation. Keep the existing startup, recovery position, connectivity, shutdown and page checks.

### Avoid a second FULL without losing native validation

Branch on the actual presence of incrementals. With any incremental use the existing version-matched `pg_combinebackup` command unchanged. For a lone FULL, including a FULL with later WAL, run its [native dry run](https://www.postgresql.org/docs/17/app-pgcombinebackup.html) after manifest verification to retain the [label, control file and system identifier checks](https://github.com/postgres/postgres/blob/REL_17_STABLE/src/bin/pg_combinebackup/pg_combinebackup.c#L255-L286). Require a valid FULL and promote its directory by same-filesystem rename to the empty PGDATA destination. Keep permissions, configuration sanitization and WAL preparation common. Do not silently copy across mounts under the lower budget.

[PostgreSQL supports recovery from a FULL](https://www.postgresql.org/docs/19/continuous-archiving.html). Prove equivalent recovery and rejection against the existing copy path before advertising this capability. A system identifier mismatch already fails [manifest verification](https://www.postgresql.org/docs/17/app-pgverifybackup.html). To exercise the [backup label check](https://github.com/postgres/postgres/blob/REL_17_STABLE/src/bin/pg_combinebackup/pg_combinebackup.c#L515-L520), also supply a valid incremental and its own manifest as the sole FULL. Both paths must reject it before startup. A second full copy would defeat this reduction. Hard links cannot bound reconstruction space for modified files.

### Select the estimate at claim

Add optional boolean `canUseStagedPhysicalRestore` to `backend/api/agent.yaml:215-228` and regenerate. Advertise it alongside physical support in `agent/api/api.go:178`. Forward the flag through the claim batch. Keep physical eligibility independent. Default absent or false to the current calculation. Agents update independently, so changing the estimate for all callers could underfund running installations. No endpoint, assignment field, token or version check changes.

Set `RestoreSetEstimate.HasIncrementals` from `len(set.Incrementals) > 0` when the catalog summarizes the selected set (`modules/backups/internal/physical/chains/restore_set_estimate_service.go:114-139`). After the unknown-input guard, the staged planner includes assembly only when this flag is true. Inferring chain composition from embedded WAL counts would couple assembly to how the catalog counts overlapping segments. The flag needs no extra query, stored column or wire field. At recovery the script follows the downloaded chain, which can differ from the estimate at claim.

Keep estimation in verification, using the spec's maximum of four stages and one final rounding. Extraction conservatively allows every archive alongside all unpacked inputs. Retain the compressed WAL during assembly and allow overlap with its plain copy during preparation. Replay needs space for plain WAL and database growth. A flat multiplier misses WAL-heavy restores. No storage reads, persisted changes or new size probes are needed at claim.

Keep the existing unknown-input rule, transfer size, reservation release, logical planning and runtime watcher. A job that fit at claim can outgrow its limit before download or during replay. Preserve the stream-time target and retryable disk failure instead of silently switching recovery points or enlarging reservations.

## Risks / Trade-offs

- Compression varies and the source can grow. The FULL ratio still approximates incremental expansion. Retain the reserve and enforcement in `agent/runner/diskwatch_linux.go:40-64`.
- Polling can miss short peaks. Compare disk usage and elapsed time once during implementation using the existing sampler. Keep regression checks for file lifetimes and completion under the assigned limit. Maintaining two agent implementations for a benchmark would add work without improving either check.
- A rejected or cancelled download may have written partial files. Use the existing attempt lifetime and volume removal. Never reuse that workspace across jobs.

## Migration Plan

Deploy the compatible server contract and regenerate the matching agent together. Existing agents keep their prior budgets until they update. Existing claims retain their limits. For rollback, return to the previous server and matching agent via the existing update path. No stored backup conversion or database rollback is required.
