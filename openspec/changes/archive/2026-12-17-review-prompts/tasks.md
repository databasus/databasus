# Tasks

## 1. Share rules between authors and reviewers

- [x] 1.1 Shorten root `AGENTS.md`, move detailed coding rules into the shared `code-shape` skill, link it from the root and relevant prompts, condense documentation guidance, move explore guidance and update affected references. Check the author workflows in `tests.md` and resolve links and named sections with `rg`.
- [x] 1.2 Shorten shared, quick, full and repeat prompts. Inspect assembled prompts through existing hook fixtures for relevant inputs, exclusions and isolation. Compare required reading with `wc` as described in `tests.md`.

## 2. Check reviewer decisions

- [x] 2.1 Align the reviewer exercise with actual prompts. Run the coverage and simplification exercises across both stages and the paired retry, code-shape, documentation, correctness and UI cases in `tests.md`. Compare decisions with the withheld key. Keep automated tests on stubbed clients.
