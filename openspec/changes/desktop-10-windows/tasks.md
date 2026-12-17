# Tasks

## 1. Support Windows x64

- [ ] 1.1 Adapt private access, Unicode paths, process identification and lock inheritance to Windows x64. Keep one launcher and build through `pnpm --dir desktop build win32 x64`. From Linux verify the target and native dependencies with `pnpm --dir desktop test:package`.
- [ ] 1.2 Make the shared profile, PostgreSQL and window journeys portable. Include rejection of invalid roots, unsafe access and reparse points, comparing original contents and ACLs for every destination including junction targets. Update desktop/README.md and docs/testing.md with prerequisites and verification limits. Run the shared journeys on Linux x64 and `mise run lint`. Record native Windows evidence separately only if authorized.
