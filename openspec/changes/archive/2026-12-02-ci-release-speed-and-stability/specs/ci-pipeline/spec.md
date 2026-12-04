# Spec Delta

## MODIFIED Requirements

### Requirement: Browser UI verification gates frontend release

CI SHALL run the browser UI suite as three `test-frontend-browser-ui` shards on each required architecture, using the same entry point, pinned toolchain and visual environment as local verification. Dependency installation SHALL preserve the committed lockfile. Each UI test SHALL run in exactly one shard per architecture, and newly added tests SHALL be included without changing the workflow. Checks and retained failure artifacts SHALL identify the architecture and shard. Each shard SHALL retain two workers, zero retries and exact screenshot comparison. The self-checks of the browser runner, which prove that shard selection covers the suite and that the harness catches unexpected requests and page errors, SHALL run in the first shard of each architecture and not in the others. Release version selection and subsequent release publication SHALL require all six shard results to pass alongside their existing requirements. A failed, cancelled, skipped, missing or timed-out required shard SHALL prevent these operations. The checks SHALL not require the shared development application or a real-backend test service.

The local command without shard selection SHALL continue to run the complete UI suite and the runner's self-checks. Invalid or repeated shard selection SHALL fail before starting the browser environment. A shard selection combined with reference updates SHALL be rejected.

#### Scenario: Browser UI verification fails on main

- **WHEN** ordinary frontend tests pass but any browser UI shard fails for a commit on the release branch
- **THEN** release version selection and release publication do not proceed for that commit

#### Scenario: CI starts the browser UI check

- **WHEN** CI prepares browser UI verification
- **THEN** each shard uses the documented local entry point with its explicit selection, committed dependency pins and the same screenshot environment
- **AND** it requires no manually started application

#### Scenario: UI shards cover the complete suite

- **WHEN** the three shard selections are combined for either architecture
- **THEN** every test from the complete UI suite appears exactly once
- **AND** a newly added test requires no hand-maintained file-list change

#### Scenario: The runner's self-checks run once per architecture

- **WHEN** CI runs the three browser UI shards of one architecture
- **THEN** the first shard runs the runner's self-checks before its tests and fails if any of them fails
- **AND** the second and third shards start their tests without running the self-checks

#### Scenario: One UI shard is unavailable

- **WHEN** five UI shard results pass and the sixth is cancelled, skipped, missing or times out
- **THEN** release version selection and publication remain blocked

#### Scenario: A developer runs the whole UI suite

- **WHEN** the local UI command is invoked without shard selection
- **THEN** it runs the runner's self-checks and the complete suite with the same assertions and reference images

#### Scenario: A developer supplies an invalid shard

- **WHEN** shard selection has an invalid index or count, or is supplied more than once
- **THEN** the command fails before starting the browser environment and identifies the invalid selection

#### Scenario: A developer tries to update references through a shard

- **WHEN** reference updates and shard selection are requested together
- **THEN** the command fails without modifying the stored reference images

## ADDED Requirements

### Requirement: CI keeps backend test durations

Every backend test check SHALL keep, as an artifact named by its architecture and its matrix group, including any shard suffix, the duration of each test it ran. The check SHALL keep it when its tests pass and when they fail. Keeping it SHALL NOT change which tests run or the check's result.

#### Scenario: A backend shard passes

- **WHEN** a backend shard finishes its tests successfully on either architecture
- **THEN** the run holds an artifact for that architecture and shard with the duration of every top-level test and subtest it ran

#### Scenario: A backend shard fails

- **WHEN** a test fails in a backend shard
- **THEN** the shard still keeps its artifact with the durations of the tests that finished
- **AND** the shard reports the failure as before

### Requirement: Shard weights are refreshed from a CI run

A repository command SHALL rewrite the shard duration weights from the artifacts of one finished CI run, using the arm64 durations. The rewrite SHALL give every top-level test of every sharded group a weight and SHALL be deterministic for the same artifacts. When an arm64 shard of a sharded group has no artifact, the command SHALL fail, name that shard and leave the recorded weights unchanged.

#### Scenario: Weights are refreshed

- **WHEN** a maintainer refreshes the weights from a CI run in which every backend check kept its artifact
- **THEN** every top-level test of every sharded group has a weight taken from that run's arm64 durations
- **AND** running the command again on the same run produces the same weights

#### Scenario: A test runs its scenarios as parallel subtests

- **WHEN** a top-level test of a sharded group ran its scenarios as parallel subtests in the arm64 artifacts
- **THEN** its refreshed weight is the sum of its subtest durations, without the time its subtests waited for a parallel slot

#### Scenario: A run lacks an artifact

- **WHEN** a maintainer refreshes the weights from a run in which an arm64 shard kept no artifact
- **THEN** the command fails, names the missing shard and leaves the recorded weights unchanged

### Requirement: A CloudNativePG check fails fast on a host that cannot start k3s

When one k3s start of a `cnpg` package run exceeds its total startup limit, the rest of that package run, including its fixture child processes, SHALL start no further k3s. Every later start SHALL fail at once and name the earlier timed-out start, and cleanup of the clusters already started SHALL use a shortened limit.

#### Scenario: The first cluster start times out on an overloaded host

- **WHEN** a k3s start in a `cnpg` package run exceeds its total startup limit
- **THEN** every later k3s start of that package run, in the test process or a fixture child process, fails without waiting for its own startup limit
- **AND** the failure names the time and the error of the earlier timed-out start
- **AND** the cleanup of a cluster on an already started k3s uses the shortened limit

#### Scenario: A healthy host

- **WHEN** every k3s start of a `cnpg` package run finishes within its limit
- **THEN** every selected scenario runs as before, and cleanup keeps its current limit
