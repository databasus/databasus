## Purpose

Defines what a distributor needs to publish an offline Databasus application for a supported computer.

## ADDED Requirements

### Requirement: Relocatable Desktop application

The build SHALL assemble an unpacked application for Linux x64, Linux arm64 and Windows x64 from an application entry, the existing interface, the local backend and the target's verified tool bundle.

#### Scenario: Assemble offline from cached inputs
- **WHEN** a builder with pinned dependencies, cached runtime archives and prepared tools assembles a target
- **THEN** the output contains the matching runtime, entry, UI, backend, notices, database tools and both remote SQLite readers without requiring network access

#### Scenario: Move the application
- **WHEN** an ordinary Linux x64 user launches the moved package with no access to the build directory or installed database clients
- **THEN** the supplied entry runs using only the distribution and supported system prerequisites

### Requirement: Verify before publication

The builder MUST reject a corrupt runtime, mismatched target or changed tool inventory and keep prohibited utilities out of the entire application.

#### Scenario: Reject an invalid distribution
- **WHEN** assembly encounters a checksum mismatch, wrong architecture or a forbidden executable outside the tools directory
- **THEN** no incomplete or invalid application replaces the last verified output
