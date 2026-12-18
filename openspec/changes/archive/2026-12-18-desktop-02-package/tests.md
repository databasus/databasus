# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Ruff configuration | scripts | The Desktop directory changes how Ruff groups imports from scripts/desktop |
| Dependency checks, mise and workflow | scripts, verify-deps, lint-workflows | Keep offline tool and image checks and publication gates |
| Security page in all languages | Website lint and build | The HTML and Markdown exports must omit the removed claims in every language |
| Desktop package, lockfile, dependency guide and glossary | mise run lint and mise run desktop:build | Stale locks, missing inputs or incorrect paths can break a target |
| Release workflow | scripts and lint-workflows | The amd64 scripts job must run the same Desktop build as a local checkout |

Run `mise run lint` and `mise run desktop:build` on Ubuntu with the pinned tools and patchelf. Require all three application directories under `temp/desktop/` with the Electron executable, `resources/app/main.cjs`, its package manifest and `resources/icon.png`.

During implementation, inspect each output once with `ls -l`. Locate the backend and check for `ui/build/index.html` beside it. Use the matching prepared bundle as a reference for the paths and executable bits of both `sqlite-reader-binaries/databasus-sqlite-reader-linux-{amd64,arm64}` files and PostgreSQL 17's `pg_dump` (`pg_dump.exe` on Windows) under `assets/tools/<target>/`. Expect `x64`, `arm` and `windows-x64` respectively. This catches misplaced resources before the service and UI journeys exist.

## Not selected

The build does not launch the application. Later packaged journeys exercise services and the UI. The Python tool builder, backend and frontend remain unchanged.

## Selection

```tests
suite scripts
```
