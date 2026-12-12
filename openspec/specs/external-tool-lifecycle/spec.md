# external-tool-lifecycle Specification

## Purpose

Define which processes Databasus controls when it runs a local client tool on Linux or Windows and what the caller receives when the tool exits.

## Requirements

### Requirement: Completion follows the host's termination guarantees

On completion, cancellation or output timeout, Databasus SHALL wait for the main tool to exit. Before returning on Linux it SHALL send a forced stop to the invocation's process group if it still exists. Workers may finish exiting after return, except that a replacement WAL receiver SHALL wait for every previous receiver process to exit as required by `physical-backups/client-processes`. On Windows Databasus SHALL confirm no active processes remain before returning.

#### Scenario: Linux workers are still exiting

- **WHEN** a Linux logical dump tool exits with a worker still running
- **THEN** Databasus signals the entire group before returning the result
- **AND** the worker exits without further action from the caller

#### Scenario: A WAL receiver restarts after back pressure

- **WHEN** the queue drains while a worker of the previous Linux WAL receiver is still exiting
- **THEN** Databasus starts the replacement only after the previous receiver and all its workers have exited
- **AND** the source retains its replication slot

#### Scenario: A Windows worker outlives its tool

- **WHEN** a Windows tool exits while a worker is still running
- **THEN** Databasus stops the worker and confirms its exit before returning

### Requirement: Cancellation is isolated to one invocation

From the start of a local tool invocation on Linux or Windows, cancelling it SHALL stop the tool and its descendants, including those created during startup. The caller SHALL observe cancellation. Databasus SHALL remain available and leave unrelated processes and other invocations running.

#### Scenario: Cancellation reaches a starting tool

- **WHEN** a user cancels a logical backup as its tool starts
- **THEN** the backup ends as `CANCELED` and all processes of that invocation exit without further user action
- **AND** Databasus answers a subsequent request and can run another tool

#### Scenario: Concurrent invocations use the same executable

- **WHEN** two operations run the same tool and one is cancelled after its tool immediately started a child that started a grandchild
- **THEN** all processes of the cancelled invocation exit without further user action
- **AND** the other invocation can complete with its own output

#### Scenario: Cancellation arrives after the tool exits

- **WHEN** a tool exits and a descendant still holds its output open when the operation is cancelled
- **THEN** the descendant stops and the caller receives cancellation even if there is no output timeout

### Requirement: A failed launch leaves no uncontrolled work

If Databasus cannot establish control of a live tool before it begins work, Databasus SHALL prevent the tool from doing work, stop it and report a launch failure unless the operation was cancelled. If the tool has already exited, Databasus SHALL preserve its result.

#### Scenario: Windows refuses to place a tool under control

- **WHEN** Windows denies control of a live, suspended tool and the operation has not been cancelled
- **THEN** the tool never begins work, the caller receives a launch error and the process is gone
- **AND** a later invocation can start normally

#### Scenario: Windows reports a control failure after exit

- **WHEN** Windows refuses control because the process has already exited and the operation was not cancelled
- **THEN** the caller receives the original status and output, including when the exit code is 259
- **AND** a successful exit remains a success

### Requirement: Tool output stays private to its invocation

Databasus SHALL prevent unrelated processes from connecting to the output channel of a local tool to read or inject data. If Databasus cannot establish a private channel, it SHALL fail the launch before transferring data.

#### Scenario: Another invocation starts during a dump

- **WHEN** Databasus launches an unrelated tool while a dump is running
- **THEN** it receives no backup bytes and cannot supply bytes to the archive
- **AND** it cannot keep the dump's output open by inheriting a copy of the channel

### Requirement: A completed tool keeps its result

For an uncancelled invocation with working output destinations, Databasus SHALL preserve the tool's exit status and all its output, even for an immediate exit. It SHALL preserve the order of writes to a combined output destination. Databasus SHALL apply the host's termination guarantees to any remaining workers.

#### Scenario: A version check exits immediately

- **WHEN** a tool prints its version and immediately exits successfully
- **THEN** the caller receives success and the entire version string

#### Scenario: A failing command exits after writing diagnostics

- **WHEN** a command writes a sequence of messages alternately to standard output and standard error with a common destination and exits with a nonzero status
- **THEN** the caller receives the messages in order and the actual failure status

#### Scenario: A worker outlives a successful command

- **WHEN** a command exits successfully after delivering all its output and leaves a worker running with its output closed
- **THEN** the caller receives the command's successful result and the worker exits

### Requirement: Idle output has a single post-exit allowance

After a local tool exits, a configured idle limit SHALL apply concurrently to pending reads of captured standard output and standard error. Time spent delivering bytes to a destination SHALL NOT count against that stream's allowance. On expiry Databasus SHALL apply the host's termination guarantees and preserve any independent tool failure.

#### Scenario: A worker holds only standard error open

- **WHEN** a tool exits successfully and a worker holds captured standard error open without writing
- **THEN** after one idle allowance the caller can identify `exec.ErrWaitDelay` and the worker exits without further user action

#### Scenario: A worker holds both captured streams open

- **WHEN** a tool exits successfully and a worker keeps both output streams open and silent
- **THEN** the caller can identify `exec.ErrWaitDelay` after one idle allowance across both streams
- **AND** the worker exits under the host's termination guarantees

#### Scenario: A failing tool leaves output open

- **WHEN** a tool exits with a nonzero status and a worker holds captured output open past the idle limit
- **THEN** the caller receives the original exit error and status, and the worker exits

### Requirement: An abrupt backend exit stops local tools

If Databasus dies while a local tool is running, Linux SHALL stop the directly launched tool. Windows SHALL stop the running tool and all its descendants.

#### Scenario: The backend dies during a Linux backup

- **WHEN** the backend is killed while a local dump tool runs on Linux
- **THEN** the directly launched tool stops without waiting for the backend to restart

#### Scenario: The backend dies during a Windows restore

- **WHEN** the backend is killed while a Windows restore tool and its workers are running
- **THEN** the tool and its workers stop without waiting for the backend to restart
