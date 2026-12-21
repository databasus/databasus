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

Remove the interrupted download's files before requesting another stream. Leaving a previous directory beside a fresh one still counts against the disk limit. A fresh automatic stream can select a different chain in the claimed source cluster. Appending to the previous extraction could include a stale incremental or WAL. Keep the five-attempt download limit, backoff, idle detection, cancellation and `410` handling. Preserve stream and command failures separately. When the extractor exits early, retain its disk diagnostic even if writing stdin also fails (`agent/container/dockerengine.go:247-302`). Ensure the previous writer has stopped before another attempt. Use the download context for extraction. Both preparation and extraction take an exclusive lock on the measured directory. Abort if an earlier extractor still holds the lock or cleanup fails. Classify local setup, cleanup and out-of-space errors as agent failures, applying the assigned budget message for disk exhaustion. Preserve redaction. Cancellation discards the container without reporting a bad backup.

The script from part 02 signals local staging or cleanup errors with exit code 75. Report those as retryable agent failures. A checksum mismatch remains a backup failure.

## Risks / Trade-offs

- Compression varies and the source can grow. The FULL ratio still approximates incremental expansion. Retain the reserve and enforcement in `agent/runner/diskwatch_linux.go:40-64`.
- Polling can miss short peaks. Compare disk usage and elapsed time once during implementation using the existing sampler. Keep regression checks for file lifetimes and completion under the assigned limit. Maintaining two agent implementations for a benchmark would add work without improving either check.
- A rejected or cancelled download may have written partial files. Use the existing attempt lifetime and volume removal. Never reuse that workspace across jobs.

## Migration Plan

Deploy the compatible server contract and regenerate the matching agent together. Existing agents keep their prior budgets until they update. Existing claims retain their limits. For rollback, return to the previous server and matching agent via the existing update path. No stored backup conversion or database rollback is required.
