# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Application path, private profiles, platform skips and scheduled test | Both direct Desktop commands and then `suite desktop` | A wrong path can start a stale runtime. Inherited Windows permissions can prevent the source cluster from starting. A name filter can miss the restore. |
| Linux PostgreSQL executable lookup | General cluster ownership and conflicting installation checks, plus both packaged Linux layouts | An x64-only path can overlook an arm64 server or fail to copy its executable. |
| Platform rules and generated testing table | Backend platform selection, table generation and native selection checks | Local and CI selection could diverge, miss a platform or change existing backend exclusions. |
| Plan grammar and report names | Parser and runner tests in `suite scripts`, `suite review-hooks` | Plans and review gates share the parser. A result label must not become a second selector. |
| Candidate preparation and shared frontend installation | Desktop runner and full schedule fixtures, frontend tooling selection and browser UI | A duplicate install or incorrect dependency could block another suite or start unrelated checks. |
| Process ownership, reports, lock and cleanup | Native runner, process, lock and failure checks in `suite scripts` and live interruption below | A lost exit status, orphaned service or late cleanup can leave a passing report or damage a neighbor. |
| Test and VM guides | Group replay, table check and setup commands below | An omitted host prerequisite or an incorrect candidate path makes local replay fail. |

### Native scenarios

For supplied-build checks on both hosts, use an isolated copy of the same revision and local edits without the default installation under `temp/desktop`. Build the matching target from the current revision and edits using the part 01 command. Copy the application including its record outside the test checkout to a path containing spaces. Set `DATABASUS_DESKTOP_APP` to this absolute path. Require both commands to pass after the fixes without creating a default installation or modifying the supplied build. A fallback to a stale checkout build must be impossible.

1. In an automated ordinary-user Windows x64 session with the checkout and application on NTFS, use the pinned native tools and locked frontend and Desktop dependencies from the Windows test guide. Reproduce the scheduled cluster access rejection after wiring the supplied path and before changing the profile root. Repeat after the fix. Run `pnpm --dir desktop test` and `pnpm --dir desktop test:offline`. Verify unsafe profiles remain rejected. Use the same session for group replay.
2. On Ubuntu x64 with Xvfb, xauth and the documented sandbox profile, run `mise run test-group desktop` with the supplied application and no preinstalled Desktop dependencies in the isolated checkout. Use the final `mise run test-change 02-run-desktop-tests` without a supplied application to verify one fresh private Linux build. Check the absence of Docker, server image and shared database setup in the Desktop-only run.
3. On both hosts verify general profile, service, relaunch, hidden startup and workspace checks. Confirm a separate scheduled run uses the bundled PostgreSQL 17, observes encryption while hidden, reopens the existing window, restores into another database and compares rows. Inspect the log for both outcomes, durations, platform exclusion reasons and absence of credentials.
4. Interrupt a foreground group when the window and both services are observable. Confirm the run fails, its processes and listeners disappear, and its temporary profiles and private build are gone before the next waiting run proceeds. Preserve a separate live process and profile, the supplied build and any shared database. Check normal and failing exits for the same cleanup. Record native hosts, revisions and outcomes during apply.

### Linux package paths

For each unpacked Linux build from part 01, run the scenario's executable lookup once with that target architecture. Verify the executable under `assets/tools/x64` for Linux x64 and `assets/tools/arm` for Linux arm64. Both paths end in `postgresql/postgresql-17/lib/postgresql/17/bin/postgres`. Check the same relative path under the conflicting root. Leave the copy, process ownership, refusal, data recovery and shutdown assertions in the existing native test on both architectures. Run that test on x64 here. Checking the arm64 path gives no native execution result.

### Automated runner checks

Use the existing isolated checkout and command recorder with the repository inventory. Clear the parent application's path in `runner_project.py` because each fixture has a separate Git revision. Run the existing full-run fixture with `DATABASUS_DESKTOP_APP` set in the parent and confirm the nested run builds privately. Set a fixture-local path explicitly for supplied builds. Verify both steps run without a Desktop install for supplied Linux builds, while fresh builds and Windows retain the locked install. Compare a Desktop-only plan, the local group and replay of `--prepare-job desktop` through the saved CI selection for the same host and supplied build. Require the same two package commands, filters, application path and execution counts. Check all three platforms in the platform rules. The isolated full run must execute both steps once, share frontend installation and preserve independent work on failure. A frontend-only or backend-only plan must avoid Desktop preparation. Reject unknown selectors and an excluded mandatory CI group.

Extend the existing interruption case in `runner_linux_test.py` to wait for the general Desktop step, interrupt it and check that its private directory disappears and scheduled recovery never starts. Existing process and lock tests cover isolated ownership and cleanup ordering. The live checks above cover the actual services on both hosts.

Use a table of invalid inputs covering an absent required directory, invalid build identity, wrong target, wrong revision and a missing launch file. Require a preparation diagnostic, nonzero exit, both steps unstarted and no rebuild. With only valid launch files and identity in the fixture, let the first command report a client startup failure. Require an execution failure and a separate recovery result. The backend's existing `TestCheckClientTools` covers missing client detection. Verify that a Desktop cleanup error reaches the common log and fails the run.

In the isolated runner use the real pinned Node and the managed reporter with a window test file containing only a case outside the `^offline` filter. No Electron launch is needed. Confirm Node exits successfully with a file-level pass, yet the runner exits nonzero and names `desktop-offline` as empty. Also cover a skipped matching case and a passing matching case. A synthetic empty report cannot reproduce Node's file-level success.

## Not selected

- The parser cannot accept `suite desktop` until task 2.1. Add that exact line to the selection below in that task and retain it for the final run. The two direct commands cover the earlier work.
- Reuse the checks in `native_runner_selection_test.py` for wrong CI job, platform and revision, suite substitution and preservation of simultaneous test and cleanup errors. Only the application identity checks are specific to Desktop. No additional live window runs are needed for selector parity.
- The frontend tooling file exercises the selected frontend path alongside Desktop. Other screen files use the same setup. No screen behavior changes.
- Browser end-to-end, lifecycle, server upgrade and database version suites use separate execution paths. The change leaves their schedulers, image settings and process primitives intact. The Desktop scenario uses only its bundled PostgreSQL 17.
- Linux arm64 selection and packaging are checked separately. Native runtime evidence requires an arm64 host. Record it if available and leave the full hosted matrix to stage 17. Emulation and cross-builds cannot establish a native pass.
- Installed packages, OS integration and release gates are outside this group.

## Selection

```tests
backend ./internal/lib/testplatform
frontend tooling/runChild.test.ts
suite browser-ui
suite scripts
suite review-hooks
```
