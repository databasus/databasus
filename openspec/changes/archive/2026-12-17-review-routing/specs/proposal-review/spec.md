# Spec Delta

## MODIFIED Requirements

### Requirement: Quick checks yield to the full proposal review

Quick checks SHALL leave completed proposals to full proposal review, including when a turn also touches unrelated files or unfinished work. Apply the relevant quick checks to the remaining edits. A decision assigned to full review MUST NOT be requested again by a quick check.

#### Scenario: A turn with only artifacts
- **WHEN** only a completed proposal changed
- **THEN** only full proposal review runs

#### Scenario: An unfinished proposal
- **WHEN** the agent wrote only the proposal and finishes the turn with a question to the user
- **THEN** the full proposal review does not start and the quick necessity check reviews the proposal

#### Scenario: A mixed turn
- **WHEN** a completed proposal, an unfinished proposal and an unrelated guide change together
- **THEN** full review covers the completed proposal once, quick necessity covers the unfinished one and the guide receives applicable quick checks
- **AND** the quick checks leave the completed proposal outside their scope

## ADDED Requirements

### Requirement: Planning decisions have one owner

Planning review SHALL assign decisions once per change across deltas. Keep scope and simplification independent of test adequacy. Combine checks for requirements, consistency, naming and task coverage. Give each reviewer its assigned material and reject out-of-role verdicts without expanding scope. Keep identical findings once per change in the report and unresolved set. Preserve distinct consequences on the same path.

#### Scenario: Related deltas
- **WHEN** a single proposal includes several related deltas and a test plan
- **THEN** the requirements assessment considers their combined effect, the test assessment checks the evidence and simplification looks for cheaper equivalent coverage

#### Scenario: Repeated planning findings
- **WHEN** a proposal receives the same blocker twice and another blocker with a different consequence on the same path
- **THEN** the report and unresolved set each contain both distinct blockers once, and the repeat requests each repair once

#### Scenario: Invalid verdict
- **WHEN** a reviewer assigned only to architecture returns a test design verdict
- **THEN** the proposal remains unaccepted with an explanation of the invalid response and no direction to change the tests on that basis
