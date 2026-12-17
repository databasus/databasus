# Design

## Context

At `db192c5f`, `.agent-hooks/common-prompt.md:8–23` asks every role to read all 246 lines of root `AGENTS.md`. The shape check relies on named sections there (`.agent-hooks/code-shape-prompt.md:7–18`). The exercises at `.agent-hooks/test-review-cases.md:7–24` use the original roles and partial prompts.

## Goals / Non-Goals

Reduce shared reading while keeping rules available before edits and during review. Follow root `AGENTS.md` and preserve the backend and frontend guides’ links to code conventions. Leave reviewer selection and permissions to the preceding changes.

## Decisions

- Keep the decisions an agent needs across tasks in the root. Preserve skill and module prerequisites, scope and reuse, security, worktree isolation, consent, verification, responses to findings and OpenSpec safeguards including pack and merge. Drop the command catalog and repeated skill instructions. Move the explore discussion sequence into `openspec-explore` and update the regeneration instructions so it survives a refresh.
- Keep concise naming rules, logical units, spacing and comment principles in the root, including the bans on historical comments, production issue numbers and unrequested compatibility. Move detailed cross-module rules, including parameter grouping, to `.agents/skills/code-shape/SKILL.md`. The root directs authors there before proposing names or writing code. Planning and code-shape prompts link to the same applicable sections and contain only review instructions and examples. A hook alone would teach authors the rules only after a failure and leave them outside the ownership boundary in `openspec/specs/agent-instructions/spec.md:39–41`.
- Replace the documentation table with a few sentences that still identify each owner required by `agent-instructions`. Keep detailed review examples in the documentation prompt. Link the English-only rule to the exact permitted translation locations in their existing guides, retaining any exceptions with no other owner. Update references in `openspec/config.yaml`, skills and prompts together. A general permission to translate UI text would also allow hardcoded fallback strings.
- Keep mandatory project and communication rules. Use short assignment-specific reading lists with affected paths, linked sections and enough surrounding context to establish consequences. Read further for cross-boundary changes. Remove universal requests for unrelated specs and complete manuals. Keep generated-file exclusions, relevant committed work and retry instructions.
- Give the existing necessity reviewer the original outcome and the proposal’s linked steps. Follow relevant prerequisites only as needed. Check whether an existing action makes the entire series unnecessary before evaluating individual steps. Preserve the user's explicit guarantees.
- Require a verified cause, concrete consequence and smallest sufficient correction. Coverage findings name a distinct regression and the closest observable assertion. Simplifications show what protects the outcome after deletion.
- Keep each stage’s response format. Only full implementation review uses `baseline` for unrelated old defects. Full reviews use `minor` for unsupported UI wording preferences and `scope` for changes to guarantees. Quick checks retain `ok` and `reason`.
- Adapt the existing examples to the consolidated roles and actual stage preambles. Run both phases with the answer key withheld. Evaluate decisions and reasons, including false positives, rather than matching prose. Keep live calls outside automated tests because credentials, cost and model variability make them unsuitable as unit assertions.

## Risks / Trade-offs

Short prompts can hide a constraint. Use paired examples where removing a duplicate is correct and where removing the only safety check is wrong. Review the sent instructions for retained mandatory boundaries.
