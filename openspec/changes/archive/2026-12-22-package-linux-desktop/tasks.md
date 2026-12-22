# Tasks

## 1. Preserve the Debian installation and recovery journey

- [x] 1.1 Pin nFPM for both Linux architectures, update locks and document provenance and packaging prerequisites in docs/how-to-upgrade-deps.md and docs/testing.md. Run `mise run verify-deps` and `mise run test-group scripts` with the updated tool checks.
- [x] 1.2 Use the shared Linux staging tree and nFPM for DEB. Verify ownership, modes, version, paths and dependencies against the previous x64 package before removing its writer. Run `VITE_APP_VERSION=0.0.2 mise run desktop:build`, `mise run desktop:deb` and `mise run desktop:nsis`. Check the unpacked builds and Windows kit as in tests.md.

## 2. Run one installed journey on both Linux architectures

- [x] 2.1 Register Debian 12 and 13 as literal opt-in suites for both Linux architectures in the existing platform registry. Add manager and image metadata, derive plan selectors from those records and extend offline pin checks. Update selection regressions and docs/testing.md including the generated platform table. Run `go -C backend test -count=1 ./internal/lib/testplatform`, `go -C backend run ./tools/testplatform -table check`, `mise run verify-deps` and `mise run test-group scripts`.
- [x] 2.2 Run the same installed scenario on one package pair per format and architecture. Give each suite its own fixtures and test subnet. Reuse Docker cleanup after each suite and retain the final run-wide sweep. Document local usage. Select Debian 12 and 13 together on both native architectures in tests.md. Verify cleanup between suites, failure and interruption as described there. Run `mise run test-group scripts`.
- [x] 2.3 Derive one Linux matrix from the registry and supply the package pairs and Windows kit from the same build. Dispatch all selected installation groups and fail on missing recovery results. Extend the Debian 13 CI command regression to verify dispatch, complete reporting and failure without completion. Require independent Linux and Windows results before release. Document reproduction and run `mise run test-group scripts` and `mise run lint-workflows`.

## 3. Complete the distribution list

- [x] 3.1 Register all three Ubuntu releases and add their selectors to tests.md. Keep signed dependency resolution and ship the scoped AppArmor profile. Document Ubuntu setup. Run the automated restricted-host check in tests.md and `mise run verify-deps`.
- [x] 3.2 Package RPM for both targets, register the five dnf and zypper systems and add their selectors to tests.md. Document the RPM command. Verify both managers install on minimal systems in the installed journey. Run `mise run verify-deps`.
- [x] 3.3 Add and document Pacman x64 packaging and installation, preserving key verification. Add Arch to tests.md. Extend selection and release regressions for the exact 21 rows, including local Arch exclusion and failed CI preparation on arm64. Update the generated platform table and run `go -C backend run ./tools/testplatform -table check`, `mise run test-group scripts`, `mise run verify-deps` and `mise run lint-workflows`.

## 4. Simplify the installed checks

- [x] 4.1 Share one local candidate across unpacked checks and packaging, derive the format from a typed distribution, package the static menu entry and clean each suite by its own label. Keep the final sweep. Mount installers read-only, verify the emitted matrix and check actual Docker filters.
- [x] 4.2 Defer the remaining Tumbleweed recovery check with signed repo-oss to the required CI matrix at the owner's request. Both restores still require confirmation before release.
