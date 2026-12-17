# Tasks

## 1. Recover after power loss

- [ ] 1.1 Extend `pnpm --dir desktop test:window` using a disposable installation with checkpointed data from step 04. Verify ordinary crash replay before removing the required segment. Check refusal with mixed diagnostics or an unwritable copy destination, then successful recovery, preserved rows, key and warning across restart.
- [ ] 1.2 Gate reset on explicit WAL errors in the current startup log. Implement durable attempt state, private copy, pending warning and bounded lock-preserving shutdown. Verify refusal of an inconsistent completed publication in TestPublishedState. Define Internal WAL reset and Pre-reset cluster copy in docs/glossary.md, distinguishing the copy from a Databasus archive. Document backup limits, possible inconsistency and safe manual next steps. Verify with the same window suite, the separate reset interruption experiment in tests.md and `mise run lint`.
