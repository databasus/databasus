# Design

## Context

See proposal.md for the motivation and agreed reduction in scope. The server and console entry points retain lifecycle-lock handles (`backend/cmd/databasus/main.go:102`, `backend/cmd/databasus/main.go:171`). Live publication converts shared access to exclusive and back (`backend/internal/modules/instancebackups/internal/recovery/in_process_publication.go:29`). The journal separately calls `syscall.Flock` (`backend/internal/modules/instancebackups/internal/recovery/journal_store.go:36`). Startup constructs its own journal store (`backend/internal/modules/instancebackups/internal/recovery/startup.go:62`). Module construction creates another (`backend/internal/modules/instancebackups/module.go:199`).

The single-server topology is specified by `single-instance-runtime`. The recovery boundaries and persistent state ownership are described in `docs/architecture.md`, Recovery. Wiring stays in `internal/app`, and recovery behavior stays behind the instancebackups module contract, as `backend/AGENTS.md` requires.

## Goals / Non-Goals

Remove both recovery file locks and keep coordination within the one server process. Preserve the journal's current encoding, durable replacement, publication state machine, published-key verification and error behavior. Do not repair or extend switch recovery, failure cleanup or Apply replay as part of this refactor.

## Decisions

### One journal store per installation

Create the store once in `app.NewEnvironment` alongside the rebuild request (`backend/internal/app/environment.go:163`). Pass it through the existing startup dependencies (`backend/internal/app/lifecycle.go:69`, `backend/internal/app/app.go:112`) in place of a separate journal path. The instancebackups module exposes the constructor and owns the recovery directory and journal format. Reuse this store on each pass through the server loop (`backend/cmd/databasus/main.go:133`). No registry or new parameter on the server loop is needed.

One operator can cancel while the background job is preparing the archive (`backend/internal/modules/instancebackups/internal/recovery/upload_service.go:177`, `upload_service.go:300`). Keep the existing cancellation signal and wait for preparation to stop before releasing its files. Use the store's mutex around the full read, validation and write sequence of each update. Acquire it once at the outer operation, including the drain failure path. The publisher can write several times during one operation and must never acquire it recursively. Keep upload transfer and background import outside the mutex and recheck the operation before recording their results. Status reads take a snapshot of the atomically replaced file. Keep private directory setup independent of file locking.

The existing one-pending-import check is enough. There is no queue, retry loop or promised ordering for simultaneous submissions. Separate mutexes for the same path could lose background updates. A package-global mutex would couple independent installations. Retaining the journal file lock would preserve an OS dependency without a supported second writer.

### Remove lifecycle exclusion and retain admission checks

Delete the lifecycle lock type, aliases, path helpers, handles, acquisition and release logic, mode transitions and lock-contention-only branches. Simplify the module and application entry points to return errors rather than lock handles. Keep startup recovery before application initialization, the existing final eligibility recheck for mounted imports, the application drain before live publication, and application rebuild after successful publication.

### Check console startup using only the journal and key path

The console currently reads the migration bundle and prepares recovery dependencies (`backend/internal/app/lifecycle.go:52–79`). It parses the internal database connection and builds the server's target inspector, preparer and publisher (`backend/internal/modules/instancebackups/module.go:98–127`, `backend/internal/modules/instancebackups/internal/recovery/startup.go:61–94`). The console uses none of them to decide whether it can open the database.

Replace this path with a check exposed by instancebackups that takes the environment's journal store and live key path. Keep directory setup and error handling. Read one snapshot. Refuse an unreadable journal or an unfinished publication before checking the key. During publication the recorded digest can still identify the old key. Reuse the server's published-key check without constructing a server startup object. A missing journal allows ordinary first initialization. A read or decoding error stops the command before initialization. Commands leave the journal and staged inputs intact on both success and refusal. Healthchecks and storage probes bypass this check.

Keep configuration and argument validation in place. Only after the check succeeds does `runConsoleCommand` call `app.New` for normal database opening, migrations and module initialization (`backend/cmd/databasus/main.go:171–185`, `backend/internal/app/app.go:65–119`). Keeping the full server setup in the check would duplicate work and make a journal refusal depend on unrelated database parsing. Moving the check into the initialized application would let migrations run before refusal.

Operators control when they run console commands. An advisory lock or process check would reintroduce coordination solely for unsupported overlap. Ordinary commands beside a running server remain supported outside recovery.

### Keep the current recovery protocol

Keep the journal file, its durable write sequence and current restart decisions. Preserve existing authentication and publication checks without adding verifiers. Leave PostgreSQL switch errors and repeated Apply responses as they work today. Reject rewriting the protocol here because those changes are independent of removing locks and would expand implementation and verification substantially.

### Document operator sequencing

Update the Recovery section of `docs/architecture.md` to describe the mutex, durable journal and unsupported command overlap. State the timing restriction in the README, website password guide and home-page FAQ in all seven languages. The FAQ lists the commands directly in its visible answer and JSON-LD (`website/app/(en)/page.tsx:1724`, `website/app/(en)/page.tsx:270`). Put the warning before the commands in both copies. Beside account provisioning, require mounted-file recovery to finish before creating accounts. Retaining a claim that overlapping commands only fail safely would contradict the removed protection.

## Risks / Trade-offs

- A command that overlaps recovery can commit to the old database and lose its change, or open the recovered database with the previous key. The operator must prevent overlap. The journal check cannot close the race after admission.
- Separate journal stores for the same installation would defeat the mutex. Exercise the same installation through upload, cancellation, publication, rebuild and restart.
- Removing lock setup can accidentally remove directory creation or privacy enforcement. Retain both and verify a fresh data directory.
- Existing limitations around ambiguous COMMIT outcomes and switch failures remain. This change claims no repair or broader crash-recovery coverage.

## Migration Plan

Stop the old server before starting the new binary on the same volume. Run no database-opening console command during recovery. No journal migration or lock-file cleanup is needed. A later Windows port handles filesystem replacement and permissions without reintroducing recovery locks.
