# Tasks

## 1. Run the existing scenarios against a supplied application

- [x] 1.1 Let both package commands use an explicit application directory while keeping their direct defaults. Reproduce the inherited Windows permissions failure, then use the shared profile root for the scheduled cluster. Run `pnpm --dir desktop test` and `pnpm --dir desktop test:offline` in the automated Windows session described in tests.md. Verify that unsafe profiles still fail and restored rows match.
- [x] 1.2 Derive the Linux PostgreSQL executable for ownership checks and the conflicting copy from `getTools`. Verify the lookup against both packaged Linux targets as described in tests.md. Run `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test` on Ubuntu x64 with the matching build. Keep all conflict, recovery and cleanup assertions. Run `mise run desktop:lint`.

## 2. Execute the group under the shared runner

- [x] 2.1 Register the platform row and selector. Run both commands against a validated supplied application or one private Linux build using part 01. Share frontend installation, isolate homes, report real cases and clean up before unlocking. Add `suite desktop` to tests.md. Run `go -C backend run ./tools/testplatform -table write`, `go -C backend test -count=1 ./internal/lib/testplatform` and `python -m unittest discover -s scripts -p test_plan_test.py`.
- [x] 2.2 Verify selection parity once, invalid inputs, empty results and failure isolation as described in tests.md. Extend the existing full-run fixture for scheduling and interruption, clearing the parent build path. Run `DATABASUS_DESKTOP_APP=/outside/fixture python -m unittest discover -s scripts -p runner_linux_test.py` and `python -m unittest discover -s scripts -p native_runner_selection_test.py`.
- [x] 2.3 Update `docs/testing.md` and `docs/how-to-setup-vm.md` with prerequisites, build input, both report names, direct reruns and the current CI boundary. Run `go -C backend run ./tools/testplatform -table check`, `mise run python:lint` and `mise run backend:lint`.

## 3. Verify native execution

- [x] 3.1 Run `mise run test-group desktop` on Linux x64 and Windows x64 using the environments in tests.md. Confirm both results, platform exclusions and use of the supplied application. Record the applications, revisions and hosts actually exercised.
- [x] 3.2 Interrupt a real `mise run test-group desktop` during the window scenario on Linux and Windows. Verify nonzero status, teardown of the owned services and data, preservation of a neighbor and release of the lock. Verify the process regression with `python -m unittest discover -s scripts -p native_runner_processes_test.py` on both hosts. Record the evidence in tests.md.
