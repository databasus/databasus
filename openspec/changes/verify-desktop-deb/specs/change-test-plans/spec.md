# Spec Delta

## MODIFIED Requirements

### Requirement: Selectable suites and their reported results

A `suite` selector SHALL name one of `browser-ui`, `desktop`, `desktop-smoke-debian-12`, `e2e-browser`, `e2e-unit`, `lifecycle`, `lifecycle-interruption-checks`, `upgrade`, `scripts` or `review-hooks`. Reports use those names for applicable suites with two exceptions. `lifecycle` lists crashed-run checks and each remaining shard separately. `desktop` reports `desktop` and `desktop-offline` separately. An excluded suite keeps its original name and includes the reason.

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

- **WHEN** a change plan omits both `suite desktop` and `suite desktop-smoke-debian-12`
- **THEN** the runner performs no Desktop application preparation or native window tests

#### Scenario: Select only the installed Debian package

- **WHEN** a Linux x64 plan selects only `suite desktop-smoke-debian-12`
- **THEN** the report shows one installed-package result without native Desktop steps, browser suites or a server image build
- **AND** selecting both Desktop suites runs each once with separate results

#### Scenario: Plan on another platform

- **WHEN** the installed Debian x64 suite is selected by a local plan on Windows x64 or Linux arm64
- **THEN** the report names the platform exclusion and starts no Debian x64 environment
