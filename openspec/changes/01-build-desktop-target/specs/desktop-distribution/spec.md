# Spec Delta

## ADDED Requirements

### Requirement: Build a single Desktop target

On Ubuntu, `mise run desktop:build` SHALL accept one optional target from `linux-x64`, `linux-arm64` and `win32-x64`. A named build SHALL prepare only that target's tools and application, with the same contents as in a full build. The command SHALL leave other targets' outputs intact even on failure. Omitting the argument SHALL continue to build all three targets.

#### Scenario: Prepare a Windows application on Linux

- **WHEN** a developer runs `mise run desktop:build win32-x64`
- **THEN** the command prepares only the Windows x64 tool bundle, runtime and application
- **AND** the application includes both Linux SQLite readers for remote machines
- **AND** no Linux application runtime download is required

#### Scenario: Prepare either Linux application

- **WHEN** a developer selects `linux-x64` or `linux-arm64`
- **THEN** the application includes the requested architecture's local programs, the interface and both remote readers
- **AND** the build neither prepares nor replaces the other two applications or their tool bundles

#### Scenario: Tool preparation fails

- **WHEN** compiling or copying either remote reader fails, copying a required Linux client fails, a Windows client or PostgreSQL 17 server program is missing from the staged tools, or another staging operation fails
- **THEN** the build reports the target and failure, exits nonzero before publishing any staged bundle and preserves existing bundles and applications

#### Scenario: Invalid request

- **WHEN** a developer supplies an unknown target or more than one argument
- **THEN** the command exits nonzero before dependency setup, downloads or output changes

### Requirement: Identify a completed Desktop build

Each completed unpacked application SHALL identify the selected target and the full source revision used for the build. The identity SHALL travel with the application when copied. A partial application SHALL NOT carry a completion record.

#### Scenario: Copy one result of a full build

- **WHEN** a developer copies the Windows application alone to another machine
- **THEN** its build record identifies Windows x64 and the source commit without requiring the original build directory

#### Scenario: Packaging stops early

- **WHEN** packaging fails while writing a new application after successful tool publication
- **THEN** the build exits nonzero and no completion record identifies the partial output as ready for testing
- **AND** the newly published tool bundles remain available and unselected applications remain unchanged
