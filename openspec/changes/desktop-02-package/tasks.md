# Tasks

## 1. Build the unpacked application

- [ ] 1.1 Create a locked desktop package with build, lint and format scripts. Define Desktop distribution in docs/glossary.md as the runtime, application entry, UI, backend and tool bundle. Document clean setup and dependency refresh. Verify `pnpm --dir desktop install --frozen-lockfile --ignore-scripts` and `pnpm --dir desktop lint`.
- [ ] 1.2 Assemble a disposable package from a test entry, built frontend, Go backend and existing tools. Add `pnpm --dir desktop test:package` to verify offline assembly of all targets with networking disabled, staged UI and redistribution notices against the inputs, target architecture, reader and client hashes, startup of the moved Linux x64 entry and refusal of a corrupt input or forbidden extra program. Document offline cache requirements and staging in desktop/README.md. Cross-build other targets without executing them.
