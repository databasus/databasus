# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| New package, scripts, setup, glossary and dependency guide | test:package, frozen install and Desktop lint | Wrong entry points or runtime assets can break relocation |
| Python staging and recorded pins | suite scripts | Inputs may change between preparation and publication |

Prepare the UI and pinned Electron archives. Run `mise run desktop:build` and leave the tools in their output directories. Disable networking and assemble all three packages with `pnpm --dir desktop test:package`. Verify the cached Electron archive checksum before extraction. Check Electron and backend headers for ELF x86-64, ELF AArch64 or PE x64 as appropriate.

On each target compare `ui/build/` beside the backend with the frontend build. Compare the entire `assets/tools/<target>/` tree and both `sqlite-reader-binaries/databasus-sqlite-reader-linux-{amd64,arm64}` files beside the backend with the prepared bundle. Require matching relative paths, file contents and executable bits, including both readers on every target.

Launch the moved entry as an ordinary user on the [clean Linux x64 baseline](specs/desktop-distribution/spec.md#requirement-relocatable-desktop-application) with no build tree, development packages, system clients or extra libraries. Keep the sandbox enabled.

Starting from the verified output, run five independent failures. Change an extractable cached Electron archive without updating its pin. For a Linux x64 build, supply the valid Linux arm64 Electron archive with its matching checksum in a temporary record. Require an Electron target error after checksum verification. Separately substitute Linux arm64 and Windows x64 backends for Linux x64. Place `pg_resetwal.exe` under a sibling target in `assets/tools/` outside the selected subtree. Restore valid inputs between cases. Reject the modified archive before extraction for its checksum, the two backends for architecture and format respectively, and the extra command by name. Check the last verified output remains unchanged after each failure.

## Not selected

No backend or frontend source changes. Other targets get file checks only. Desktop package commands run separately from the repository selector.

## Selection

```tests
suite scripts
```
