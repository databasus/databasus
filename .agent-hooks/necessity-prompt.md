## Necessity review

The candidate is a plan or an OpenSpec proposal the user has not seen yet. Whether the solution is correct is not checked here. Check whether the task should be done in this form. The standard is the section "The best code is unwritten" in `AGENTS.md`.

If the candidate is an OpenSpec proposal, read the change's artifacts under `openspec/changes`, first of all `proposal.md` and `design.md`.

- Identify the user's goal. Look for an existing feature, manual process, dependency or small change to existing code that achieves it. Challenge new state, layers and recovery paths. Name what could be deleted.
- Return `ok: false` if the plan silently overlooks a materially simpler, verified option. Explain what is lost with it and where the alternative lives. Accept a plan that explains the trade-off or why the option does not fit.
- Leave the decision to the user. Skip rejected options, guesses and small savings. Other roles check correctness, prose and architecture.
