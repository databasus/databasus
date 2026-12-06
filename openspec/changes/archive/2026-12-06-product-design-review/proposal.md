# Proposal

## Why

Frontend work in this repository reaches the user more complicated than it needs to be. None of the review hooks asks whether an interface could be simpler: the reviewers check architecture, names, tests, documentation and comments. So the simplification happens by hand after implementation. The `workspace-invitation-links` change needed seven such rounds:

- three header buttons were folded into one "Add" button whose dialog holds the invitation;
- the mode labels "By email / By link" became "Existing / Invite";
- a red field error for a user who was not found became a quiet hint;
- three stacked text styles on the sign-in screen became one sentence with a link;
- repeated static hints were removed;
- an expiry date that wrapped badly was split into two lines;
- an "Email" label that triggered browser autofill was renamed.

A reviewer that thinks like a product designer would catch most of these before the user sees them.

## What Changes

- A new repository skill, `product-design`, holds the rules a product and interface designer applies:
  - remove before adding;
  - one primary action per screen or dialog;
  - plain copy a junior developer or a non-technical user understands;
  - one message per state;
  - color only where action is needed;
  - ask only for what is needed, with sensible defaults;
  - risky actions, errors, empty states, technical terms and consistency with existing screens;
  - a counter-rule: never hide status, irreversible consequences or what the user needs to decide;
  - a check of the screen in the browser, in the longest interface language and at a narrow width.
- The implementing agent applies that skill when it adds or changes a screen, a dialog or visible copy, through `frontend/AGENTS.md` and the `frontend-design` skill.
- A proposal that changes the interface writes `design.md` with a screen sketch of every new or changed screen and dialog: a plain ASCII drawing in a `## Screens` section. The sketch shows the elements, the primary action and the visible English texts. The rule goes into `openspec/config.yaml`.
- The full proposal review gets an `interface` reviewer for changes whose test plan selects frontend tests or the browser UI suite. It judges the sketches, the scenarios and the copy against the skill, and reports with the existing categories:
  - `simplify` for a simpler interface that costs the user nothing;
  - `scope` for cutting a setting, screen or scenario;
  - `gap` for a missing sketch or unclear copy.
- The full implementation review gets an `interface` reviewer for changes that edit frontend screens, style sheets or interface dictionaries. It reports with a new blocking category, `interface`.
- A new quick check, `interface`, runs when a finished turn changed a frontend screen, a style sheet or an interface dictionary, including work outside OpenSpec. It uses the quick review profile: Opus with low effort in Claude Code, the configured model with medium effort in Codex.
- `mise run review` runs the new quick check alongside the others.
- Full and manual reviews run up to ten reviewers at a time instead of six, so most changes keep one wave of reviewers after the new role is added.

Nothing breaks for existing callers. The review state of every client is invalidated once, because prompts and schemas take part in the review profile identity. Accepted reviews therefore repeat once after the change lands.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `proposal-review`: adds the `interface` reviewer for proposals that change the interface, and raises the parallel limit to ten reviewers.
- `implementation-review`: adds the `interface` reviewer and its blocking `interface` category, adds the quick `interface` check to the quick checks and to manual review, and raises the shared parallel limit to ten reviewers.
- `agent-workflow`: adds the quick `interface` check for finished turns and the requirement that a proposal changing the interface sketches its screens.

## Out of scope

- Screenshots or a running app inside a reviewer. Reviewers stay read-only and judge code, dictionaries, sketches and committed browser references only.
- The website under `website/`. It has its own copy rules and none of the evidence above came from it.
- A plan reviewer for `ExitPlanMode` plans. The quick check runs on finished turns only.
- Changing the existing frontend design conventions in `docs/frontend-design.md`. The skill links to them rather than restating them.
- A separate review profile or effort for the new reviewers. They use the existing quick and full profiles.
- Reworking existing screens to the new rules. The rules apply to screens a change touches.

## Impact

- Hooks: `.agent-hooks/review_gate.py`, a new `.agent-hooks/interface-prompt.md`, `.agent-hooks/proposal-prompt.md`, `.agent-hooks/implementation-prompt.md`, `.agent-hooks/implementation-result.schema.json`, and the hook tests in `.agent-hooks/review_gate_test.py`.
- Hook configuration: `.claude/settings.json` and `.codex/hooks.json` gain the `interface` Stop hook.
- Documentation: `docs/glossary.md` defines "Screen sketch".
- Agent instructions: a new `.agents/skills/product-design/SKILL.md`, a link from `.agents/skills/frontend-design/SKILL.md` and `frontend/AGENTS.md`, and a `design` rule in `openspec/config.yaml`.
- The change answers to the root `AGENTS.md` and `frontend/AGENTS.md`. It edits agent instructions, so it also answers to the `agent-instructions` capability.
- No backend, frontend application or website code changes.
