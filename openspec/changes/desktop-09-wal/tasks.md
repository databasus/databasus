# Tasks

## 1. Recover after power loss

- [ ] 1.1 Extend `pnpm --dir desktop test:window` with step 04's crash journey. Verify ordinary replay before removing the required segment. Check refusal with stale, uncertain or mixed diagnostics or an unwritable copy destination. Verify recovery, preserved rows, key and warning across restart.
- [ ] 1.2 Isolate each startup's appended messages in `postgres.log`. Require explicit WAL damage before reset. Implement durable attempt state, private copy, pending warning and bounded shutdown under the lock. Check the completed publication after migrations only for unresolved Desktop resets. Verify marker mismatch in TestPublishedState and refusal before readiness or scheduled work in the window suite. Define Internal WAL reset and Pre-reset cluster copy in docs/glossary.md, distinguishing the copy from a Databasus archive. Document backup limits, possible inconsistency and safe manual next steps. Run the interruption experiment in tests.md and `mise run lint`.
