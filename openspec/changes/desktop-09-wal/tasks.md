# Tasks

## 1. Recover after power loss

- [ ] 1.1 Extend `pnpm --dir desktop test:window` using a disposable installation with checkpointed data from the step 04 replay scenario. Verify ordinary abrupt-stop replay before removing the required segment. Check a refusal without a writable copy destination, then successful recovery, preserved rows, key and warning across restart.
- [ ] 1.2 Implement guarded reset, durable attempt state, private copy, pending warning and bounded lock-preserving shutdown. Verify refusal of an inconsistent completed publication in TestPublishedState. Define Internal WAL reset and Pre-reset cluster copy in docs/glossary.md, distinguishing the copy from a Databasus archive. Document backup limits, possible inconsistency and safe manual next steps. Verify with the same window suite, the separate reset interruption experiment in tests.md and `mise run lint`.
