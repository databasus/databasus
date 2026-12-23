# Spec Delta

## ADDED Requirements

### Requirement: Release CI verifies the Ubuntu GNOME graphical session before release

Release CI SHALL run the Ubuntu 24.04 GNOME graphical session check (`test-desktop-session-gnome`) on a native Linux `amd64` runner with KVM after `build-desktop`, consuming the run's `deb-amd64` package artifact through the shared test runner without rebuilding Desktop. The check MUST run independently of other Desktop checks, require the explicit session completion result and gate release version selection and publication.

#### Scenario: GNOME session check consumes the built Debian package

- **WHEN** release CI completes `build-desktop` for a commit
- **THEN** `test-desktop-session-gnome` starts on a native Linux `amd64` runner with KVM, downloads the `deb-amd64` package artifact and runs `desktop-session-gnome` through the shared test runner without rebuilding Desktop

#### Scenario: GNOME session check fails or is unavailable

- **WHEN** `test-desktop-session-gnome` fails, times out, is cancelled, is skipped or finishes without reporting the session completion result
- **THEN** other Desktop and backend checks continue to completion
- **AND** release version selection and publication remain blocked

#### Scenario: Manual verification run on develop

- **WHEN** a maintainer runs release CI manually on `develop`
- **THEN** `test-desktop-session-gnome` runs with the same package artifact and assertions without selecting a release version or publishing release artifacts
