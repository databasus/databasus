# Proposal

## Why

Every reviewer reads the root instructions, even for a narrow decision. Repeating those rules in prompts costs attention and makes it easy for authors and reviewers to follow different standards.

## What Changes

- Aim for 80–120 readable lines in root `AGENTS.md`. Keep common decisions there and share detailed coding rules through one repository-owned skill for authors and reviewers.
- Shorten prompts and measure the combined reading required for each role. Check whether the original request needs any of the proposed work. Exercise both safe removal of a whole series and protection of a required guarantee.
- Follow `review-routing` in the numbered review series.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
None.

## Impact

Root `AGENTS.md` governs this work. Estimate 90 added or replaced lines in the root, 40 in the new `code-shape` skill, 105 in hook prompts and exercises, and 25 in the explore skill, OpenSpec guidance and affected references. No module conventions change.

**Out of scope** — Changing review eligibility, categories, mandatory checks, model settings, the communication skill or language exceptions, and adding live model calls to the automated suite.

Change baseline: 540fadb7b2e8096bbf4a1465ad97e6acf3bd4bca

Owned paths:
- AGENTS.md
- .agents/skills/code-shape/SKILL.md
- .agents/skills/openspec-explore/SKILL.md
- docs/testing.md
- docs/how-to-setup-vm.md
- docs/architecture.md
- openspec/config.yaml
- .agent-hooks/architecture-prompt.md
- .agent-hooks/code-shape-prompt.md
- .agent-hooks/common-prompt.md
- .agent-hooks/diff-prompt.md
- .agent-hooks/documentation-prompt.md
- .agent-hooks/implementation-prompt.md
- .agent-hooks/interface-prompt.md
- .agent-hooks/necessity-prompt.md
- .agent-hooks/plan-prompt.md
- .agent-hooks/proposal-prompt.md
- .agent-hooks/quick-prompt.md
- .agent-hooks/test-simplification-prompt.md
- .agent-hooks/test-review-cases.md
