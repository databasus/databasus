# Tasks

## 1. Recover after power loss

- [ ] 1.1 Extend `pnpm --dir desktop test:window` with step 04's crash journey. Verify ordinary replay before removing the required segment. Check refusal with stale, uncertain or mixed diagnostics or an unwritable copy destination. Verify recovery, preserved rows, key and warning across restart.
- [ ] 1.2 Isolate current errors in `postgres.log` and require explicit WAL damage. Persist the attempt, private copy and warning under the lock. Bound shutdown. Check completed publication after migrations only for unresolved Desktop resets. Cover an absent marker in TestPublishedState and repeated refusal for a different marker in the window suite. Define Internal WAL reset and Pre-reset cluster copy in docs/glossary.md, distinguishing the copy from a Databasus archive. Document limits, possible inconsistency and safe manual steps. Run `pnpm --dir desktop test:backend`, the interruption experiment in tests.md and `mise run lint`.
