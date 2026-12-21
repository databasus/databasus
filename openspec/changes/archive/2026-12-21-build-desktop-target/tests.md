# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Optional build argument | Task visibility in `suite scripts` and one-time command checks below | Invalid input could trigger a full build or make the hidden command unavailable from a module. |
| Target mapping, tool staging and publication | Rollback and symlink tests in `suite scripts` and one-time staging checks below | Selecting one target could publish a bundle with a missing program, replace an unrelated bundle or bypass rollback. |
| Runtime selection, backend, UI output and build record | Direct single-target and default assembly checks | The packager could download the wrong runtime, mix tools or mark a partial application ready. |

### Assembly checks

1. On Ubuntu run `mise run desktop:build` with the pinned tools and patchelf. Check all three application directories and tool bundles. Record each target and revision, the included files and the unselected outputs' timestamps before a selective rebuild.
2. Run `mise run desktop:build linux-arm64` and `mise run desktop:build win32-x64` separately. Use a module directory for one call. For these builds and the private Linux x64 build in step 4, compare each application with the corresponding full output. Verify the runtime, backend, entry point, icon, UI, platform tools, both Linux readers, Windows-only binding and arm64 MySQL 5.7 exclusion. Check that tool staging, Electron runtime requests and target output writes cover only the requested target. Shared locked dependency installation can fetch the Windows binding even on Linux. Compare neighboring files and timestamps before and after each run.
3. Copy a single completed directory to a temporary location. Compare its record with the requested target and `git rev-parse HEAD`. In a disposable copy of the build inputs omit only `assets/logo-square.png`, which packaging copies after extraction. Run the entire reusable Linux x64 build sequence with a private root containing a previous tool bundle marked with a sentinel. Leave the tool inputs and published bundle untouched during the run. Require failure at the icon copy, a nonzero exit and a partial application with no valid record. Confirm the new tool bundle remains with both readers and required tools and the previous sentinel is absent. In a separate disposable application with an old record and a read-only subdirectory containing a file, trace deletions during a failed replacement. Check that the packager removes the record first. Preserve developer builds and tracked inputs.
4. After the frontend dependencies are installed, run the reusable Linux x64 build steps once with a fresh private root. Record the commands. Require a completed application, UI and tool bundle under that root, no frontend install command and unchanged public tool, UI and application outputs. Check the packaged UI and tools against the private build outputs.
5. Check platform selection, invalid arguments and missing programs once for this change. Keep the existing automated checks for task visibility, symlinks and rollback. Trace executable launches for invalid requests to rule out setup before rejection. Compare the tool selections for default and Linux x64 builds against the platforms in steps 1 and 4.
6. In disposable copies of the inputs, put sentinels in all three existing bundles and application directories. Omit Windows `pg_dump.exe`, Windows `postgres.exe` and Linux `lib/postgresql/17/bin/postgres` separately. Use the full selection for the missing Windows server with both Linux targets before Windows. Require a nonzero exit naming the target and file and all six sentinels unchanged. This catches publication of earlier targets before the last target passes staging.

### Verification results on Ubuntu x64

The full build and the three selective builds passed at checkout `e26432796b440268137cbc1e18aecf3998cfafd8` with local edits. Linux arm64 ran from `frontend/`. All selective outputs matched the full build by path, SHA-256 and mode. Each selected build opened only its own cached Electron archive and reported only its own tool bundle. Unselected outputs retained the same paths, sizes, inodes and modification and change times. The copied Windows application retained its target and revision.

The private Linux x64 run used these commands in order. `<root>` stands for the absolute temporary output path and `<revision>` for the checkout above.

```text
go -C backend mod tidy -diff
python scripts/desktop_tools.py <root> linux-x64
pnpm --dir frontend build --outDir <root>/ui
pnpm --dir desktop install --frozen-lockfile --ignore-scripts
node desktop/build.js '{"targets":{"linux-x64":"x64"},"outputRoot":"<root>","uiSource":"<root>/ui","revision":"<revision>"}'
```

The packaged UI and tools matched the private outputs. No frontend install ran. Public applications, tools and `frontend/dist` were unchanged.

- Removing the icon caused a nonzero exit at the copy step. The partial application had no record. The new bundle retained both readers and all required tools, and the previous sentinel was gone.
- During failed replacement of a read-only subtree, the first deletion was `build.json`. Replacing a symlink left its destination intact.
- Tool preparation failed as required for missing Windows `pg_dump.exe` (Windows only), Windows `postgres.exe` (all targets) and Linux `postgres` (Linux x64 only). Each error identified the target and missing path. All six sentinels retained their contents, inodes and modification and change times.
- With inputs restored, the default command published all three bundles and the Linux x64 command published only `x64`. Each bundle included both readers.
- From `frontend/`, `strace -f -e trace=execve,execveat` showed only mise and the Python entry point for both `unknown` and `linux-x64 win32-x64`. Both exited with status 2 before setup.
- `mise run desktop:lint` and `mise run python:lint` passed.

## Not selected

- Desktop execution has no suite selector yet. This part covers preparation and packaging. Part 02 verifies the native commands and scheduled restore against these builds.
- Backend engine and frontend screen suites do not exercise target selection, publication or application metadata. No runtime source, database version mapping or client input changes.
- Hosted release jobs and installers are unchanged. The default local build exercises the release command.

## Selection

```tests
suite scripts
```
