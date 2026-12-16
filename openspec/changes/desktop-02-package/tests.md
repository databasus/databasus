# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| New package, scripts, setup, glossary and dependency guide | test:package, frozen install and Desktop lint | Wrong entry points or runtime assets can break relocation |
| Staged Python inventory and recorded pins | suite scripts | Inputs may change between preparation and publication |

Prepare the UI, three tool targets and pinned caches first. Disable networking and assemble all three packages with `pnpm --dir desktop test:package`. Compare UI files, runtime and tool notices with their sources for each target. Verify executable bits, architecture and hashes against the independent reference manifest. Exercise the moved entry on Linux x64 without access to the build tree or system clients. Inject a forbidden command outside the tools tree and check the previous output survives.

## Not selected

No backend or frontend source changes. Other targets get file checks only. Desktop package commands run separately from the repository selector.

## Selection

```tests
suite scripts
```
