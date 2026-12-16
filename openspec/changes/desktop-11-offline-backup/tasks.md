# Tasks

## 1. Restore a real offline backup

- [ ] 1.1 Add `pnpm --dir desktop test:offline` to the existing packaged fixture. Use a supplied isolated loopback source and empty target. Confirm the window is hidden before enabling the schedule via the API. Verify encrypted backup completion while hidden, restore the actual archive after reopening and compare source and destination rows.
- [ ] 1.2 Document endpoint preparation, offline restrictions and cleanup in docs/testing.md. Verify the documented run with `pnpm --dir desktop test:offline` on Linux x64 and run `pnpm --dir desktop lint`.
