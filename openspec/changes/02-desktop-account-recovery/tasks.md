# Tasks

## 1. Run account commands through Desktop

- [ ] 1.1 Reuse Go argument validation before profile access. Cover help and missing email with an unreadable profile. Run `go -C backend test ./cmd/databasus -run '^Test(Run|SelectCommand)$'` and `mise run backend:lint`.
- [ ] 1.2 Dispatch before window handling. Check the selected profile and both running services without starting or stopping anything. Cover refusal on stopped profiles and zero connections to competing listeners. Update `docs/architecture.md`. Run `pnpm --dir desktop lint` and the current host's packaged checks in `tests.md`.

## 2. Verify account recovery

- [ ] 2.1 Exercise real password and authenticator resets, account creation, administrator listing and the installation switch through the executable. Verify sign-in and terminal results. Document the running Desktop prerequisite, commands, profile selection, secret handling and both 2FA scopes in `desktop/README.md`. Run `pnpm --dir desktop test` on the current host per `tests.md`. Record each host's result separately. Ubuntu does not wait for Windows.
