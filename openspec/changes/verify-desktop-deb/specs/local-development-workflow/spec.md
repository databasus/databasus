# Spec Delta

## ADDED Requirements

### Requirement: Run the Debian Desktop scenario independently

On Linux x64, `mise run test-group desktop-smoke-debian-12` and the matching change-plan selector SHALL run the same installed-package scenario once and report its outcome, duration and failing stage. Neither the full local run nor the native Desktop group SHALL select it implicitly. It SHALL use its own test services without the server application image or shared test database.

#### Scenario: Prepare the applications for one run

- **WHEN** the developer runs the group on Linux x64 without a supplied application
- **THEN** the runner builds the pinned older revision A and the current checkout B for Linux x64
- **AND** it packages each once in private temporary storage and uses the same B file throughout the run

#### Scenario: Reuse an unpacked candidate

- **WHEN** the developer or CI supplies the matching unpacked B through `DATABASUS_DESKTOP_APP`
- **THEN** the runner builds the pinned A, packages both versions once and never rebuilds B

#### Scenario: Reject a missing or unsuitable candidate

- **WHEN** CI omits B or the supplied application is incomplete or does not match the native target, candidate revision or requested version
- **THEN** the group fails before installation without substituting a local build

#### Scenario: Missing result

- **WHEN** setup fails, an obligatory stage is missing or the scenario exits without completing both database restores
- **THEN** the group returns a nonzero result and identifies where it stopped

### Requirement: Isolate and clean up package checks

The runner MUST hold the usual test lock until its package check has stopped its processes and cleaned up its own containers, networks, display, temporary packages and private data on success, failure and interruption. It MUST preserve the supplied unpacked application and unrelated resources. Cleanup errors SHALL fail the run without obscuring scenario failures.

#### Scenario: Interrupt the upgrade check

- **WHEN** the run is interrupted with the first installation and external services active
- **THEN** the run fails, releases its resources and leaves other runs, developer data and shared services intact
