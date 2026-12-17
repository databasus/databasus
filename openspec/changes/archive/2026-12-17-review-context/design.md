# Design

## Context

The snapshot replaces the prompt and starting revision at `.agent-hooks/review_gate.py:418–439`. Quick and full prompts quote only the latest submission at lines 500 and 1087. The summary instructions at `AGENTS.md:51` and `openspec/config.yaml:104` omit series totals.

## Goals / Non-Goals

Keep request evidence local to the active turn. Use existing Git history for longer comparisons. Root `AGENTS.md` applies. No application boundaries change.

## Decisions

Use matching nonempty session and turn identifiers on prompt submissions. [Codex](https://developers.openai.com/codex/hooks/#userpromptsubmit) documents `turn_id`. [Claude Code](https://code.claude.com/docs/en/hooks#userpromptsubmit-input) does not promise it for this event. Verify the correction sequence against actual client events during apply. Never guess from punctuation or timing.

In the existing snapshot record HEAD and local `refs/heads/develop` at each user submission. Give quick and full reviewers the ordered messages with both revisions and the corresponding tips at review. Mark absent refs unavailable. Keep branch evidence separate from patch selection.

The linked checkout retains HEAD when another checkout merges the pack commit (`AGENTS.md:101–106`). Check whether HEAD contained the commit at cancellation and separately whether local develop already contained it. Compare each with its review tip using ancestry. Ignore unrelated branch movement. Report uncertainty when history cannot establish timing or attribution.

Keep the first revision, pending tree, hashes and retry state. Check planning commands across user messages. Exclude automatic feedback. Leave manual review independent.

Put the series rule once in the root summary guidance. Identify the last member from the declared plan. Compare final file contents against the first member’s baseline across all members’ owned paths, including moves and pending files. Adding individual budgets counts intermediate rewrites. Use existing Git comparisons and separate implementation, test support and other material. For this series use the audit baseline `569b979c`.

## Risks / Trade-offs

Missing turn identity can hide intent. Start fresh and flag limited context. Stop review comes too late to prevent an unauthorized action. In root guidance require the acting agent to verify current permission against the conversation before each consent-dependent action. Pause if permission is unclear and honor withdrawals immediately.

Missing history or mixed edits can invalidate totals. Explain the gap and withhold unsupported savings.
