# Databasus agent rules

Before the first user-facing message or prose edit in a context (including after compaction), read `.agents/skills/humanizer/SKILL.md` once. Apply embedded mode to all prose, preserve technical accuracy and identifiers, and reply in the user's language. Subagents that only search, inspect or return internal findings do not need to load it.

Before editing a module, read its guide once: `backend/AGENTS.md`, `frontend/AGENTS.md`, `website/AGENTS.md` or `assets/readme/AGENTS.md`. Also follow `docs/how-to-upgrade-deps.md`, `docs/frontend-design.md` and `docs/frontend-localization.md` when applicable.

## Environment and boundaries

- Work in the Ubuntu VM or remote Ubuntu server using pinned `mise` tasks (`mise.toml`). Edit repository skills in `.agents/skills/`.
- Search with `rg`, use LSP for navigation and diagnostics, install JS deps with `pnpm`, and check shell scripts with `shellcheck`.
- Run tests, lint and builds in the foreground. Stop long-lived processes you start before finishing. Only a person may start `mise run test`.
- Never prune Docker. Stop shared test PostgreSQL only for crash recovery (`docs/testing.md#isolation`) with no active run.
- Stay in the starting checkout (only an explicit user request lets the main agent create a worktree). Never delete, revert, format, stage or commit edits outside your current request. Never write local agent memory outside the repository.
- Check consent in the current conversation before actions requiring it. A later cancellation stops remaining steps without undoing completed work.

## Language and documentation

- Commit English only across code, comments, identifiers, logs, API strings, tests and commit messages. Uncommitted working drafts (including OpenSpec proposals, designs, specs, tasks and test plans) may be written in any language and only need translation to English before commit; do not flag or block them for language before commit. Only website localized copy (`website/AGENTS.md`), README translations (`assets/readme/AGENTS.md`) and the six language-switcher labels in root `README.md`, frontend dictionaries (`frontend/src/shared/i18n/locales/<locale>.ts`), and quoted examples in `humanizer/SKILL.md` are exempt.
- Update affected docs, guides and references in the same task. State rules once and link elsewhere. Keep internals, inventories and usage in source, comments, API contracts or program READMEs; procedures, terms and boundaries with architectural reasons (no separate decision records) in `docs/` and `docs/architecture.md`; product behavior in OpenSpec specs; and review behavior in `.opencode/plugins/review-gate/` and its specs.
- Keep reports of individual verification runs with the change, outside shared documentation.

## Engineering and security

- Check existing features, helpers and dependencies before adding code. Simplify within agreed scope; leave unrelated defects alone and ask before a wider redesign. Delete replaced code instead of keeping compatibility shims unless requested.
- Never log secrets, tokens or credentials (redact at the logger layer) and never weaken security checks to make a build pass.

## Skills and review workflow

Load the matching skill before specialized work:
- `code-shape` (naming, logical units, blank lines, comments), `api-design` (HTTP contracts), `testing` (writing/running tests), `run-app` (local app and `chrome-devtools`; use `host-browser` only on request), `git-commits` (branches and commits), `ci-and-docker-security` (workflows, Dockerfiles, `.trivyignore`), and `openspec-*` (proposals, apply, update, archive/pack).
- Run `mise run doctor` before creating, editing or applying an OpenSpec change.
- Before finishing, run the formatter, linter and relevant tests (`mise run test-change <change>` for OpenSpec changes, otherwise affected tests). End the turn to trigger the OpenCode `databasus.review-gate` plugin; use `mise run review [<change>]` only as a manual fallback.
