# Tasks

## 1. Select the application and its tools

- [x] 1.1 Give the hidden build task one optional target. Validate it before setup, share the target mapping and expose the existing build steps for a caller with a private output root and prepared frontend. Check unknown and extra arguments and platform selection once as described in tests.md. Keep the existing task visibility check. Run `python -m unittest discover -s scripts -p development_commands_test.py`.
- [x] 1.2 Prepare, publish and report only the selected bundles. Check Windows clients and PostgreSQL server programs copied as directory trees. Preserve target-specific errors from individual Linux client copies and both reader builds. Check missing Windows clients and Windows and Linux server programs in disposable inputs. Keep the rollback and neighbor checks. Run `python -m unittest discover -s scripts -p desktop_tools_test.py`.

## 2. Package the selected targets

- [x] 2.1 Limit Electron runtime downloads, backend builds and application writes to selected targets. Write the target and full revision only on completion. Run `mise run desktop:build` once as the baseline, then `mise run desktop:build linux-arm64` and `mise run desktop:build win32-x64`. Compare contents and identity, check unchanged neighboring outputs and verify that a packaging failure in the full build sequence preserves the new tools as described in tests.md.
- [x] 2.2 Run the reusable build commands once for Linux x64 with the prepared frontend and a private root as described in tests.md. Compare with the full build and verify successful assembly, no frontend install and no writes to public outputs. Run `mise run desktop:lint` and `mise run python:lint`.
