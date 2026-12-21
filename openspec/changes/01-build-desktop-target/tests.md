# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Optional build argument and documented examples | Development command checks in `suite scripts` and direct builds below | Invalid input could trigger a full build or make the hidden command unavailable from a module. |
| Target mapping, tool staging and publication | Desktop tool tests in `suite scripts` | Selecting one target could publish a bundle with a missing program, replace an unrelated bundle or bypass rollback. |
| Runtime selection, backend, UI output and build record | Direct single-target and default assembly checks | The packager could download the wrong runtime, mix tools or mark a partial application ready. |

### Assembly checks

1. On Ubuntu run `mise run desktop:build` with the pinned tools and patchelf. Check all three application directories and tool bundles. Record each target and revision, the included files and the unselected outputs' timestamps before a selective rebuild.
2. Run `mise run desktop:build linux-x64`, `mise run desktop:build linux-arm64` and `mise run desktop:build win32-x64` separately. Use a module directory for one call. Compare each application with the corresponding full output. Verify the runtime, backend, entry point, icon, UI, platform tools, both Linux readers, Windows-only binding and arm64 MySQL 5.7 exclusion. Check that tool staging, Electron runtime requests and target output writes cover only the requested target. Shared locked dependency installation can fetch the Windows binding even on Linux. Compare neighboring files and timestamps before and after each run.
3. Copy a single completed directory to a temporary location. Compare its record with the requested target and `git rev-parse HEAD`. In a disposable copy of the build inputs omit only `assets/logo-square.png`, which packaging copies after extraction. Run the entire reusable Linux x64 build sequence with a private root containing a previous tool bundle marked with a sentinel. Leave the tool inputs and published bundle untouched during the run. Require failure at the icon copy, a nonzero exit and a partial application with no valid record. Confirm the new tool bundle remains with both readers and required tools and the previous sentinel is absent. Preserve developer builds and tracked inputs.
4. After the frontend dependencies are installed, run the reusable Linux x64 build steps once with a fresh private root. Record the commands. Require a completed application, UI and tool bundle under that root, no frontend install command and unchanged public tool, UI and application outputs. Check the packaged UI and tools against the private build outputs.
5. Extend the existing command and publication fixtures for malformed arguments, symlinks, untouched neighbors and rollback. Use one table of missing files in disposable staging. Omit one required Windows client and `postgres.exe` in separate cases. For each omission check the target and file diagnostic and that no bundle was replaced. A successful build cannot exercise a missing program or a mid-publication failure.

## Not selected

- Desktop execution has no suite selector yet. This part covers preparation and packaging. Part 02 verifies the native commands and scheduled restore against these builds.
- Backend engine and frontend screen suites do not exercise target selection, publication or application metadata. No runtime source, database version mapping or client input changes.
- Hosted release jobs and installers are unchanged. The default local build exercises the release command.

## Selection

```tests
suite scripts
```
