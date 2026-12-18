# Tasks

## 1. Protect the profile

- [x] 1.1 Add a filesystem and loopback integration journey using a disposable data home and real listeners. Add `pnpm --dir desktop test:profile` to check private creation, opt-out preservation, occupied ports, damaged settings and refusal of redirected storage without changing the target.
- [x] 1.2 Implement profile selection, locked temporary cleanup, strict settings, atomic publication and candidate port choice. Define the Desktop profile lock in docs/glossary.md as exclusion during service and data operations, distinct from window activation. Document the settings contract and fresh profile in docs/architecture.md. Verify with `pnpm --dir desktop test:profile` and `mise run lint`.
