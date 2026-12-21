# Design

## Context

The hidden task in `mise.toml:176-186` runs Go checks, tool preparation, locked installs, the UI build and packaging. Release CI calls it without arguments on Linux x64 (`.github/workflows/ci-release.yml:501-506`). Tool preparation iterates over tool directory names (`scripts/desktop_tools.py:16-19,89-102`), while packaging has a separate platform mapping (`desktop/build.js:10-14,32-46`). Selecting at only one point still does work for other targets.

Root `AGENTS.md` governs task and script changes. No module-specific editing rules apply. Keep the distribution boundary in `docs/architecture.md:31,332-338`. Builds compose the existing binaries and interface without touching a user profile.

## Goals / Non-Goals

Make target selection reusable by an isolated test run. Keep public build destinations and the existing all-target release check. Do not execute cross-built applications during assembly.

## Decisions

### Select once before any build work

Keep `desktop:build` hidden. Pass its optional positional argument to a Python build entry point that validates the entire request before the first subprocess. Move the mapping from `desktop/build.js:10-14` into the build code shared with tool preparation. Use the existing unpacked directory names as the public values. Map `linux-x64`, `linux-arm64` and `win32-x64` to `x64`, `arm` and `windows-x64` tool directories respectively. Pass only selected records to the packager. Independent filters in mise, Python and JavaScript would allow a runtime to be paired with the wrong clients.

Keep the existing locked setup and build order. Shared installation can fetch the Windows binding even on Linux (`desktop/pnpm-workspace.yaml:2-4`). Filter Electron runtime requests and target packaging independently of that install. Return the build steps from one function as argument lists so part 02 can supply an already installed frontend and run each remaining command under supervision. Let the caller provide a private output root internally for tools, UI output and the application. The public task keeps its checkout destinations. A separate scheduler would duplicate the test runner. A second public task or a flag to skip dependency checks would complicate replay and allow stale dependencies.

### Restrict publication as well as assembly

Pass the selected tool directories through staging, rollback and reporting as one set. Keep both reader builds outside the target loop. The SSH destination can use either architecture. Preserve the safety checks and reverse-order rollback in `scripts/desktop_tools.py:55-75`. Publishing all tools after preparing one would attempt to replace unrelated bundles. Building each target with an independent publication during a full build would lose rollback across targets.

### Check required programs before publication

Directory copies can succeed with programs missing (`scripts/desktop_tools.py:46-52`). Check the Windows clients against `scripts/desktop/clients.py:33-40` and the four PostgreSQL 17 server programs on every selected target against `assets/tools/README.md:53`. Use the platform directory and suffix. Report the target and missing file. Part 02 reuses the same file check for launch files.

Linux clients already copy individually from the inventory (`scripts/desktop/clients.py:43-52`). Checked Go builds create both readers in fresh staging before copying them (`scripts/desktop_tools.py:22-38,46-47,86-95`). Propagate these errors with target context before publication. A second traversal would repeat those checks. Leave binary execution and runtime dependency checks to the native application.

Keep the rollback boundary at tool publication. Delaying publication until all applications succeed would couple a complete tool bundle to a later runtime download or UI copy. A packaging failure leaves the newly published tools available.

### Mark only a complete application

Capture the full source commit with `git rev-parse HEAD` before building. Write a small `build.json` with `target` and `revision` at the unpacked application root after the final copy in `desktop/build.js:80`. Keep it outside the tool bundle. Remove the old record before clearing a real output directory. Recursive removal alone can delete application files first, leaving the old record if interrupted. Do not follow an output symlink to remove a record. Fail the build on a missing revision or a failed record write. A directory name can change in transit and cannot distinguish two commits. A shared record for all three targets would not travel with one copied application.

## Risks / Trade-offs

- A commit identifies the base revision. It cannot identify local edits. Local tests build fresh by default. Exact replay requires the same supplied application and test sources. The record detects accidental mismatches and makes no authenticity guarantee.
- Packaging can fail after replacing the selected application. A partial application lacks a valid record. Repeat the requested build after fixing the reported error. Existing tool publication safeguards remain in force.

## Migration Plan

Keep the release invocation unchanged. Rebuild older applications before using them with the managed runner in part 02. Direct package commands remain available. Reverting part 01 alone before part 02 restores the all-target command.
