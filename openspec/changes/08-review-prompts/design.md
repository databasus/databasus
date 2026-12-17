# Design

## Context

The common prompt at .agent-hooks/common-prompt.md:8–23 applies broadly. Architecture prompts request the whole architecture guide. The exercises at .agent-hooks/test-review-cases.md:7–24 use the original role names and four partial prompts.

## Goals / Non-Goals

Make each surviving reviewer read the material needed for its decision and test the resulting judgment. Leave reviewer selection and permissions unchanged.

## Decisions

- Keep mandatory project and communication rules. Use short assignment-specific reading lists with affected paths, linked sections and enough surrounding context to establish consequences. Read further for cross-boundary changes. Remove universal requests for unrelated specs and complete manuals. Keep generated-file exclusions, relevant committed work and retry instructions.
- Give the existing necessity reviewer the original outcome and the proposal’s linked steps. Follow relevant prerequisites only as needed. Check whether an existing action makes the entire series unnecessary before evaluating individual steps. Preserve the user's explicit guarantees.
- Require a verified cause, concrete consequence and smallest sufficient correction. Coverage findings name a distinct regression and the closest observable assertion. Simplifications show what protects the outcome after deletion.
- Keep each stage’s response format. Only full implementation review uses `baseline` for unrelated old defects. Full reviews use `minor` for unsupported UI wording preferences and `scope` for changes to guarantees. Quick checks retain `ok` and `reason`.
- Adapt the existing examples to the consolidated roles and actual stage preambles. Run both phases with the answer key withheld. Evaluate decisions and reasons, including false positives, rather than matching prose. Keep live calls outside automated tests because credentials, cost and model variability make them unsuitable as unit assertions.

## Risks / Trade-offs

Short prompts can hide a constraint. Use paired examples where removing a duplicate is correct and where removing the only safety check is wrong. Review the sent instructions for retained mandatory boundaries.
