# Spec Delta

## MODIFIED Requirements

### Requirement: Selectable suites and their reported results

A `suite` selector SHALL name one of `browser-ui`, `desktop`, a registered `desktop-e2e-<distribution>`, `e2e-browser`, `e2e-unit`, `lifecycle`, `lifecycle-interruption-checks`, `upgrade`, `scripts` or `review-hooks`. Reports use those names for applicable suites with two exceptions. `lifecycle` lists crashed-run checks and each remaining shard separately. `desktop` reports `desktop` and `desktop-offline` separately. An excluded suite keeps its original name and includes the reason.

#### Scenario: Browser suite and tooling tests run separately

- **WHEN** a plan selects only `suite browser-ui`
- **THEN** browser checks run without implicitly adding tooling unit tests
- **AND** if the plan also selects `frontend tooling/runBrowser.test.ts`, that file runs once and either failure appears separately and causes a nonzero exit

#### Scenario: The lifecycle suite in the summary

- **WHEN** a run finishes with `suite lifecycle` remaining after selection
- **THEN** the report includes results for `lifecycle-crashed-runs` and each `lifecycle-<n>-of-<count>` shard

#### Scenario: Entire suite excluded

- **WHEN** Windows excludes `suite scripts`
- **THEN** the report names `scripts` and the reason without an execution result

#### Scenario: A plan selects Desktop alone

- **WHEN** a change plan selects only `suite desktop` on a supported host
- **THEN** the command runs the general Desktop checks and scheduled recovery once each and reports the duration and outcome of each
- **AND** it runs no frontend tests, browser suites, standalone backend tests or server image build

#### Scenario: A result name is used as a selector

- **WHEN** a plan selects `suite desktop-offline`
- **THEN** validation rejects the unknown suite before preparing resources

#### Scenario: An unrelated plan

- **WHEN** a change plan omits all Desktop suites
- **THEN** the runner performs no Desktop application preparation or native window tests

#### Scenario: A plan selects installed Desktop checks

- **WHEN** a Linux arm64 plan selects `suite desktop-e2e-debian-12` and `suite desktop-e2e-arch`
- **THEN** the Debian 12 check runs once and the report identifies Arch Linux as x64 only
- **AND** an unregistered distribution name fails validation before resource preparation
