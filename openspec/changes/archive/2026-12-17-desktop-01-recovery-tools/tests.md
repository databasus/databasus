# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Shared Linux and Windows clients and verify-deps | suite scripts | Client setup and offline verification use local files |
| Desktop builder, Go command inventory, mise and release workflow | suite scripts, desktop:build and workflow lint | The named command must work from every module and build all targets without stale verification files |

Install Windows clients into a temporary directory. Check PostgreSQL client selection, omitted server and backup tools, DLLs and a nested MySQL resource. Edit an installed file and confirm a second installation preserves it. Run the dependency suite without Desktop records.

Force a failure on the second build output replacement. Check all previous outputs survive. Stage all targets, rename the last destination’s reader directory and require refusal with all files intact. Link the original path to the renamed directory and repeat. Check the link, its contents and earlier targets survive.

In temporary storage compare the MariaDB 10.6 x64 pair and all three pg_resetwal programs with their verified vendor archives. Run both MariaDB version commands with matching libraries.

With no vendor archives or `tools/dependencies` directory, run `mise run desktop:build`. Compare all three tool and reader trees and executable bits with the previous build. Confirm that the license directories are absent. Check tracked inputs remain unchanged. Place a temporary sentinel in each output. With cached Go modules run `GOPROXY=off python3 scripts/desktop_tools.py >/dev/full` and require exit zero and replacement of all three outputs, including removal of the sentinels. In `temp/desktop-tools/{x64,arm,windows-x64}` expect only `bundle/`, including both Linux SQLite readers, logical clients and PostgreSQL 17 with pg_resetwal and no physical backup programs. Run `mise run lint-workflows`.

## Not selected

License coverage for vendor notices, EDB DLL sources, Microsoft terms, OpenSSL and Go modules is deferred to a separate change before distribution.

The build does not execute target binaries or compare manifests. We drop probes for library resolution, exact MongoDB versions, incorrect client lines, broken reset tools and PostgreSQL restart. Probe cleanup and timeout tests leave with the probe. Reader architectures and the Windows psql import map no longer receive dedicated checks. Backend startup still checks required clients. Step 04 covers PostgreSQL restart. Docker clients are unchanged.

Removing the updater ends automated coverage of missing archives and records, release conflicts, cache paths, URL handling, unsafe archive entries, extraction collisions, DLL provider selection and failed dependency replacements. The maintainer reviews inputs manually. Build rollback remains covered.

## Selection

```tests
suite scripts
```
