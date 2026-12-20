# Tasks

## 1. Recover a required physical read in the restored cluster

- [x] 1.1 Extend the physical runner's existing container fixture to time out once on the second database. Run `go -C backend test -count=1 -run TestPhysicalVerification ./internal/agent/runner` and confirm the new case fails because verification stops before the second attempt. Require one restore, no repeat of the first database, correct totals and the enabled checksum check.
- [x] 1.2 Implement the shared required read in the agent's PostgreSQL client. Cover third-attempt success, the three-attempt cap, the two waits, full query budgets, job cancellation and earlier deadlines, safe retry logs and final errors with `go -C backend test -count=1 ./internal/agent/psql`. Prove that authentication, permissions, missing databases, refusal, SQL errors, ambiguous output and execution errors do not trigger retries.
- [x] 1.3 Use the shared operation and job logger for all physical summary reads. Add coverage for recovery after a bootstrap timeout and a final timeout naming the database. Verify the reproduction now passes, retry warnings carry the job's identifiers, session protections survive retries and corruption still fails with `go -C backend test -count=1 -run TestPhysicalVerification ./internal/agent/runner`.

## 2. Recover the logical size check before classifying a failure

- [x] 2.1 Reproduce a timeout followed by a successful size read in the existing verifier tests. Confirm failure before changing the size check, then use the runner's job logger throughout the stats collector and use the shared operation only for that read. Verify job identifiers on retry and optional statistics warnings, recovery without a probe, unchanged optional statistics and one probe after exhaustion with `go -C backend test -count=1 ./internal/agent/verifier ./internal/agent/runner`, including both existing runner verdicts.
- [x] 2.2 Verify agent dependency boundaries and build with `mise run backend:lint` and `go -C backend build -o /dev/null ./cmd/verification-agent`.
