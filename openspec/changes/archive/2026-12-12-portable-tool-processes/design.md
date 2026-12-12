# Design

## Context

See [the proposal](proposal.md) for scope. Paths below are relative to the repository root. `backend/AGENTS.md:25-39,93-99` and `docs/architecture.md:285-290` put local tool execution in `backend/internal/lib/process`. Keep OS details in that package, use the caller's context and keep errors in `errors.go`. The detached verification agent daemon remains separate.

Within that package, `process.go:49-89` binds a command to its context and installs Linux attributes unconditionally. At `process.go:95-127` a non-cancelled return skips group cleanup. The tests themselves kill stray workers at `process_test.go:464-477`. The reader at `output_drain.go:31-55,88-98` uses an anonymous pipe and discards the result of setting a deadline.

The prototype assigned a running process to a job after launch (`049a0ca4:backend/internal/lib/process/process.go:77-95`). The late assignment fix in `b52eec2a` distinguishes exited tools but cannot catch children already started outside the job. The Linux startup failure fixed in `049a0ca4` occurred in that port. The current branch already reads the PID from the started command (`process.go:186-198`).

## Goals / Non-Goals

**Goals**

Keep `Spec`, `Start`, `Running.Wait`, `Run` and `CombinedOutput` stable. Establish ownership before a tool can run, keep it through output delivery and release it exactly once.

**Non-Goals**

No general OS abstraction, process-name scans, shell wrapper, change to engine choices or new public setting. The supported tools run ordinary workers that inherit the group or job. Deliberately detached services have a different lifecycle.

## Decisions

### Share command setup and result handling

Keep `exec.CommandContext`, separate arguments, working directory, stdin, environment overrides and removals. Match environment names according to the host, including Windows case folding. Preserve direct file streams, shared output order, cancellation via `errors.Is` and exit status via `errors.As`. On an uncancelled run prefer the tool failure to a drain error. Preserve the writer's error on a successful exit. A separate Windows command runner would duplicate these rules.

Prepare OS resources before start. Coordinate the cancellation callback, successful startup, escalation timer and final cleanup per invocation. Cancellation before creation starts no work. During startup it either stops the created process or reaches the established group. Never hold a lock across a wait that needs the cancellation callback. Stop and join any active escalation callback before releasing ownership. On partial failure close both ends of unused pipes, terminate any started process and wait exactly once. Gate any blocking stdin copy until launch succeeds so a failed assignment cannot hang cleanup.

### Protect Linux group identity

Keep `Setpgid` in the Unix path and `Pdeathsig: SIGKILL` in Linux code. Use only a positive PID from the started command. Go installs it before launching the cancellation watcher (Go 1.27.4, `src/os/exec/exec.go:744,794`). A second PID field filled after start recreates the zero-ID race. Signal the group immediately for logical cancellation. Preserve interrupt then forced termination after the configured grace period for physical work (`backend/internal/engines/postgresql/physical/base_backup.go:116`, `wal_receiver.go:174-175`). Treat an absent group as already stopped.

A slow output destination can postpone cleanup long after the leader exits. Avoid signalling a recycled number. On Linux observe leader exit without reaping it (`waitid` with `WEXITED | WNOWAIT`, retry interrupted waits). Keep the leader's identity reserved while handling output, stopping leftover workers and disarming callbacks. Then reap through `cmd.Wait` for the actual status. Handle observation errors by shutting down the owned group and reaping, never signalling after release. Linux-specific waiting stays separate from Unix group signalling. A bare unconditional kill after `cmd.Wait` would leave a PID reuse window.

Send `SIGKILL` to the owned group before reaping the leader. Surface signalling failures other than an already absent group. Wait only for the leader. Linux delivers the signal asynchronously, so a worker can still be exiting when `Wait` returns. This avoids scanning every process on the host. Tests track the specific workers they create and wait for their exit independently of the launcher.

Drain managed output concurrently from launch. Where the final reap is deferred, observe both stdout and separate captured stderr independently of `cmd.Wait`. Start their post-exit limits together so one held stream cannot consume a second budget. Keep direct files direct. An expired idle read stops remaining workers and unblocks other readers. Cancellation must still reach a descendant when the leader exited, including with a zero read limit. Do not return while a writer is using the caller's buffer.

### Keep WAL receivers from overlapping

The WAL supervisor can restart immediately after `ReceiveWal` returns (`backend/internal/modules/backups/internal/physical/walstreaming/receivewal_process.go:40-57`, `streamer.go:361-384`). Preserve the stronger ordering in `physical-backups/client-processes` at the single wait in `backend/internal/engines/postgresql/physical/wal_receiver.go:189`. Use a separate `Running.WaitForGroup` there instead of `Wait`. It runs the same cleanup and reap once, preserves the result, then waits for group disappearance before returning on any exit path, including an internal restart. Windows already waits for the job to empty.

On Linux probe only the saved positive group ID with `kill(-pgid, 0)` after reaping the leader. This is an existence check. Never send a terminating signal after reaping. Only `ESRCH` lets `WaitForGroup` return the original command result. Retry interruptions. While the group exists or the probe fails for any other reason, keep probing with capped backoff even if the receiver context is cancelled. Report the first unexpected error through a per-call callback to the receiver logger and rate-limit further reports. Keep waiting through persistent errors with no timeout or early error return. An inconclusive probe can therefore delay restart and shutdown indefinitely.

Returning a probe error would let the restart proceed. `runWalReceiver` gives cancellation precedence over the wait result (`wal_receiver.go:189-193`), and `spawnAndSupervise` honors a pending internal restart before handling most receiver dispositions (`receivewal_process.go:48-58`). Keep the decision inside the wait. Pass the probe as a function to the private wait loop so a test can force an OS error per invocation without changing global state.

The probe can conservatively delay restart until the host reaps orphaned zombies or a reused group ID disappears. It cannot stop a new owner of that number. Keep this cost local to WAL. Document the distinction between ordinary waits and receiver replacement in `docs/architecture.md`.

### Establish Windows ownership before execution

Use the existing `golang.org/x/sys/windows` dependency. Create a private, non-inheritable [Job Object](https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects) per invocation with kill on last close and no breakaway. Create the process [suspended](https://learn.microsoft.com/en-us/windows/win32/procthread/process-creation-flags), assign it to the job, publish ownership to cancellation and only then resume its primary thread. This removes the startup window for both a short command and a command that immediately spawns workers.

Go closes the primary thread handle (`src/syscall/exec_windows.go:446-450`). Locate the suspended thread by its owner PID using Tool Help, open it with the minimum query and resume rights, recheck ownership against the live process and close snapshot and thread handles. Fail closed on ambiguous identity. A custom process creation path with a job list would bypass the required command setup.

Before assignment, stop a cancelled suspended process directly. If assignment fails, use the process handle's signalled state to distinguish an exit from a live process. Preserve an exited command's real result, including cancellation if applicable. An exit code of 259 alone cannot establish liveness. On a live assignment or resume failure, terminate and reap without letting the tool run. After assignment, cancel the job immediately. Keep its handle through output processing. Before enumerating members, set the active process limit to zero while retaining kill on close. This prevents a worker from creating an untracked descendant between enumeration and termination. Open synchronization handles for the remaining processes and check membership against the private job to exclude recycled IDs. After successful termination, confirm the job has no active processes and close it. If termination fails, immediately close the sole job handle so kill on close stops the tree and releases inherited pipes. On either path wait for the captured process handles to signal before returning and preserve the termination error alongside any cancellation, exit or idle error. On Windows the active count can reach zero while a worker is still exiting. A non-inherited last handle also covers backend death after assignment. Windows physical work has no interrupt contract in this change.

### Limit idle reads while preserving slow writes

Keep anonymous pipes in `output_drain.go` on both systems. Only the intended tool receives its write handles. Close the backend's copies as soon as the tool has inherited them. Linux can use read deadlines. Check errors from setting or refreshing them. Go 1.27.4 passes a blocking handle to the Windows poller (`src/os/file_windows.go:274-281`, `src/internal/poll/fd_windows.go:457-460`). Because all remaining writers belong to one job, terminating it releases the pending read without a named pipe or a connection protocol.

On Windows manage captured stdout and stderr independently of the command's own stream copying. Observe exit while retaining the job. Under a lock, mark each read pending with a unique completion channel. At exit arm a timer for each already pending read with the same deadline. For subsequent reads arm it on entry. Invalidate the generation and disarm the timer as the read returns, before writing to storage. A stale callback cannot expire a later read. Zero disables the timer. A shared destination has one pipe and one reader.

The first callback that still owns a pending read records `exec.ErrWaitDelay` once under the lock, then terminates the job outside the lock. The readers can now reach EOF. Preserve buffered bytes and join writers and timer callbacks before releasing the job. Termination and cancellation share idempotent cleanup. If the context ended, report cancellation with any exit failure. Otherwise a nonzero exit takes precedence over the idle error. Two silent streams share one allowance. A timer around the whole copy would also charge time spent in storage.

### Test through real child processes

Run the test executable in explicit helper modes. Use readiness signals, distinct identities and a separate supervisor for startup cancellation. The current shell fixtures (`process_test.go:29-55,122-160,553-574`) cannot exercise Windows. Keep shared cases in ordinary test files and Linux and Windows kernel checks in `*_linux_test.go` and `*_windows_test.go`. Go selects them on the target host. Use an explicit build constraint for any shared Unix file. Do not skip the package on Windows.

## Risks / Trade-offs

- A parent death signal reaches the directly launched Linux tool only. Test that guarantee separately from whole-group cancellation. On Windows test job closure with live descendants.
- A cancellation stress loop can miss the critical window. Combine repeated launches with deterministic observations before resume and after child readiness. Never let the test runner share the group under test.
- Local verification covers native Linux x64 and Windows x64, plus cross-compilation and test selection for Linux arm64. The existing arm64 CI runners provide the native execution result for the published revision.

## Migration Plan

Update the external tool rule in `docs/architecture.md` alongside the launcher. The WAL receiver uses the stronger group wait. No persisted data changes are required. Reverting the implementation restores the Linux launcher and removes Windows support for this package.
