# Tasks

## 1. Restore a real offline backup

- [ ] 1.1 Add `pnpm --dir desktop test:offline` using the existing window and PostgreSQL helpers. Start bundled PostgreSQL 17 in a separate temporary profile. Verify that a scheduled encrypted backup finishes while the window is hidden. Reopen it, restore that archive into an empty database and compare the rows.
- [ ] 1.2 Document the offline restrictions and command in `docs/testing.md`. Run `pnpm --dir desktop test:offline` as documented on Linux x64 and run `mise run lint`.
