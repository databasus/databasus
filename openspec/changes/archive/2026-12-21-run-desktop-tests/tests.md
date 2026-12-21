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
2. On Ubuntu x64 with Bubblewrap, Xvfb, xauth and the documented sandbox profile, run `mise run test-group desktop` with the supplied application and no preinstalled Desktop dependencies in the isolated checkout. Use the final `mise run test-change 02-run-desktop-tests` without a supplied application to verify one fresh private Linux build. Check the absence of Docker, server image and shared database setup in the Desktop-only run. Repeat with an unrelated process of the same UID whose working directory cannot be inspected and which catches SIGQUIT. Verify that the host ownership check rejects the ambiguity while both isolated steps pass.
3. On both hosts verify general profile, service, relaunch, hidden startup and workspace checks. Confirm a separate scheduled run uses the bundled PostgreSQL 17, observes encryption while hidden, reopens the existing window, restores into another database and compares rows. Inspect the log for both outcomes, durations, platform exclusion reasons and absence of credentials.
4. On Linux, supply an absolute link to an application under /tmp. Check the IPC namespace and /dev/shm mount of each live step. Neither should share the host resources or leave namespace members on exit.
5. Interrupt a foreground group when the window and both services are observable. Confirm the run fails, its processes and listeners disappear, and its temporary profiles and private build are gone before the next waiting run proceeds. Preserve a separate live process and profile, the supplied build and any shared database. Check normal and failing exits for the same cleanup. Record native hosts, revisions and outcomes during apply.

### Linux package paths

As a one-time check for each unpacked Linux build from part 01, run the scenario's executable lookup once with that target architecture. Verify the executable under `assets/tools/x64` for Linux x64 and `assets/tools/arm` for Linux arm64. Both paths end in `postgresql/postgresql-17/lib/postgresql/17/bin/postgres`. Check the same relative path under the conflicting root. Leave the copy, process ownership, refusal, data recovery and shutdown assertions in the existing native test on both architectures. Run that test on x64 here. Checking the arm64 path gives no native execution result.

### Automated runner checks

Use the existing isolated checkout and command recorder with the repository inventory. Clear the parent application's path in `runner_project.py` because each fixture has a separate Git revision. Run the existing full-run fixture with `DATABASUS_DESKTOP_APP` set in the parent and confirm the nested run builds privately. Pass an absolute symlink to the fixture application and check that both commands use its canonical path. Record tool preparation at the desktop_tools.py entry point so the real build command construction runs unchanged. Verify both steps run without a Desktop install for supplied Linux builds, while fresh builds and Windows retain the locked install. In one parameterized check compare a Desktop-only plan, the local group and replay of `--prepare-job desktop` through the saved CI selection for the same host and supplied build. Require the same two package commands, filters, application path and execution counts. Check all three platforms in the platform rules. The isolated full run must execute both steps once, share frontend installation and preserve independent work on failure. A frontend-only or backend-only plan must avoid Desktop preparation. Reject unknown selectors and an excluded mandatory CI group.

Extend the existing interruption case in `runner_linux_test.py` to wait for the general Desktop step, interrupt it and check that its private directory disappears and scheduled recovery never starts. In `native_runner_processes_test.py`, confirm that a worker survives the death of its owner but has exited when the tree closes. Existing lock tests cover cleanup ordering. The live checks above cover the actual services on both hosts.

Use a table of invalid inputs covering an absent required directory, invalid build identity, wrong target, wrong revision and a missing launch file. Require a preparation diagnostic, nonzero exit, both steps unstarted and no rebuild. Use the existing command failure fixture to fail the first step. Require an execution failure and a separate recovery result. The backend's existing `TestCheckClientTools` covers missing client detection, so do not simulate a missing client here. Verify that a Desktop cleanup error reaches the common log and fails the run both alone and alongside a general test failure.

In the isolated runner use the real pinned Node and the managed reporter with a window test file containing only a case outside the `^offline` filter. No Electron launch is needed. Confirm Node exits successfully with a file-level pass, yet the runner exits nonzero and names `desktop-offline` as empty. Also cover a skipped restore alongside another passing offline test, a completed restore alone and both cases together. Verify that an empty general step fails while recovery still succeeds. Count the markers emitted by the general and restore case bodies to verify each runs once under its own step. Run with ASCII output to catch reader failures on consoles without Unicode support. Check that pnpm never creates Desktop node_modules during Linux replay. A synthetic empty report cannot reproduce Node's file-level success.

### Execution evidence

On 2026-12-21 the native checks used revision `d6db2f18a47140dc0d67cc7359faf1f62ae6cfe4` with local edits. Part 01's build steps assembled the unpacked applications on Ubuntu. Each replay checkout lacked `temp/desktop`. Both direct package commands and `mise run test-group desktop` exercised the supplied applications. The two steps ran sequentially, including encrypted backup and row comparison after restore.

| Host | Supplied application outside the replay checkout | General | Scheduled restore |
|---|---|---|---|
| Ubuntu 24.04 x64, Bubblewrap and Xvfb with the AppArmor profile | `temp/desktop checks 02/desktop/linux-x64` in the build checkout | 12 passed, 2 Windows exclusions | 1 passed |
| Windows 11 Pro x64, interactive standard user on NTFS | `C:\check02d6\Desktop checks\win32-x64` | 8 passed, 6 Linux exclusions | 1 passed |

- Windows rejected the existing scheduled cluster root with inherited permissions. The protected child passed and the unsafe-root test still rejected excessive permissions. Redirected Windows output also exposed a Unicode encoding error. The group passed with redirected output after the console fix. The automated test reproduces this with ASCII output.
- Linux replay initially installed packaging tools implicitly. After disabling pnpm's dependency check for supplied Linux builds, replay left `desktop/node_modules` absent. The path check found PostgreSQL 17 under both `x64` and `arm` and resolved the corresponding conflicting paths. Only x64 ran natively.
- On Ubuntu, Ctrl+C during the window test returned 130. The waiting observer acquired the lock after removal of the private build and profiles. The recorded processes and both listeners were gone. A neighboring process and its profile survived.
- On Windows, Ctrl+C during the window test returned 130 with 21 application and database processes observed before interruption. The process test caught a worker still alive after job closure. Waiting for the recorded processes fixed that test. Electron's profile still produced WinError 32 until cleanup used the backend's bounded file-release wait. The final run removed the profile before unlock in 0.44 seconds. Both listeners and all owned processes were gone and the neighboring process and profile survived.
- SHA-256 checks matched all 273 Linux files and 1,129 Windows files after replay. Neither group created a default installation. The log checks found no exposed credentials.
- A concurrent TimescaleDB HA container ran PostgreSQL under the developer's UID and prevented inspection of its working directory. The Linux owner check rejected this ambiguity. A separate same-UID process with a protected working directory and SIGQUIT handler reproduced the rejection. Both steps passed in the PID namespace while the neighbor remained alive. The namespace also exposed a premature return after simulated PostgreSQL crashes. An assertion in the wait now requires the cluster to be unused and the crashed PID to have disappeared before reopening it.

- An absolute link outside /tmp resolved to a supplied Linux x64 application under /tmp. General checks completed in 107 seconds. The backend in each step had a separate IPC namespace and /dev/shm device, distinct from the host. Ctrl+C during scheduled recovery returned 130. Neither namespace had surviving processes. The listeners closed and no new PostgreSQL shared memory remained on the host.
- The Ubuntu run of `mise run test-change 02-run-desktop-tests` completed with zero failures. It built only Linux x64 and passed both Desktop steps, the backend and frontend selectors, 343 browser UI tests, 48 review hook tests and the script suite (374 tests, one skip). The Windows group passed before the final shutdown fix. The Windows process tests and live interruption exercised that fix.

### Series size

From `e26432796b440268137cbc1e18aecf3998cfafd8` through part 01 and the pending part 02 edits, build implementation grew from 446 to 541 lines. Test support grew from 4,837 to 5,272 lines. Counts cover whole owned files, including new files. They count the shared mise manifest once with the build, and the runner, platform rules, Desktop test commands, fixtures and tests with test support. There were no moves. These totals exclude guides and OpenSpec artifacts. The separate addition budgets include guides and measure 133 lines for part 01 and 498 for part 02.

## Not selected

- The direct commands cover profile setup before the runner is available. The final plan includes both managed steps.
- Reuse the checks in `native_runner_selection_test.py` for wrong CI job, platform and revision, suite substitution and preservation of simultaneous test and cleanup errors. Only the application identity checks are specific to Desktop. No additional live window runs are needed for selector parity.
- The frontend tooling file exercises the selected frontend path alongside Desktop. Other screen files use the same setup. No screen behavior changes.
- Browser end-to-end, lifecycle, server upgrade and database version suites use separate execution paths. The change leaves their schedulers and image settings intact. Native process tests cover the shared Windows job shutdown. The Desktop scenario uses only its bundled PostgreSQL 17.
- Linux arm64 selection and packaging are checked separately. Native runtime evidence requires an arm64 host. Record it if available and leave the full hosted matrix to stage 17. Emulation and cross-builds cannot establish a native pass.
- Installed packages, OS integration and release gates are outside this group.

## Selection

```tests
backend ./internal/lib/testplatform
frontend tooling/runChild.test.ts
suite browser-ui
suite desktop
suite scripts
suite review-hooks
```
