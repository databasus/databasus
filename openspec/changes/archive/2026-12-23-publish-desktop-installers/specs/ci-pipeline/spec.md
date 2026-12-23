# Spec Delta

## ADDED Requirements

### Requirement: Release publishes six versioned Desktop installers

After all required checks pass and CI selects a release version on `main`, CI SHALL build all six Desktop installers with that exact `X.Y.Z` version and attach them to the GitHub Release: Windows x64 (`exe`), Linux `deb` and `rpm` for `amd64` and `arm64`, and Linux `pkg.tar.zst` for `amd64`, each carrying the release version in its filename. If building or staging any installer fails, CI SHALL NOT create the GitHub Release.

#### Scenario: Release succeeds on main

- **WHEN** all required checks pass for a commit on `main` and version selection chooses version `X.Y.Z`
- **THEN** CI builds the Desktop application with version `X.Y.Z`, packages all six versioned installers (`Databasus-X.Y.Z-x64.exe`, `databasus-desktop_X.Y.Z_amd64.deb`, `databasus-desktop_X.Y.Z_arm64.deb`, `databasus-desktop_X.Y.Z_amd64.rpm`, `databasus-desktop_X.Y.Z_arm64.rpm`, `databasus-desktop_X.Y.Z_amd64.pkg.tar.zst`), and attaches all six files to the GitHub Release for `vX.Y.Z`

#### Scenario: One Desktop installer fails to build

- **WHEN** version selection chooses `X.Y.Z` and Docker image publication succeeds, but building or packaging any of the six Desktop installers fails
- **THEN** CI does not create the GitHub Release for `vX.Y.Z`

#### Scenario: An expected installer file is missing before release creation

- **WHEN** the release job prepares to create the GitHub Release for `vX.Y.Z` and one of the six expected versioned installer files is absent (including when a file was built with a different version)
- **THEN** the release job fails before creating the GitHub Release

### Requirement: Desktop release build runs read-only and only for gated releases

The Desktop release build job SHALL run only after the release gate passes and version selection enables a release, and SHALL hold read-only repository contents permissions without elevated write access. Manual runs and commits that skip release SHALL neither build release installers nor attach assets to a GitHub Release.

#### Scenario: A release gate check fails on main

- **WHEN** any required lint, test, image or security check fails on `main`
- **THEN** version selection does not run, the Desktop release build does not run, and no GitHub Release is created

#### Scenario: Workflow runs manually on develop or main

- **WHEN** a maintainer triggers the release workflow manually
- **THEN** verification checks run as before, while neither the Desktop release build nor GitHub Release creation runs

#### Scenario: Commit carries the skip-release marker

- **WHEN** a commit on `main` passes all checks and carries `[skip-release]`
- **THEN** version selection does not enable a release, and neither the Desktop release build nor GitHub Release creation runs
