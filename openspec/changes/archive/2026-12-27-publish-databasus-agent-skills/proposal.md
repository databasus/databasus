# Proposal

## Why

Someone asking an AI agent to back up PostgreSQL to S3 should be able to get a first backup without knowing the Databasus API or choosing between backup methods unaided. The installed API reference describes individual calls. It leaves the agent to piece together installation, the order of those calls and how to get the master key to the instance's first administrator (root admin).

## What Changes

- Publish two short, handwritten Agent Skills on GitHub. Link to `https://databasus.com/SKILL.MD` from `llms.txt` and serve the running release's backup guidance at `<instance>/SKILL.MD`. Include a short installation recap in the latter so it works on its own.
- Ask first about an always-on server. Recommend Docker Compose with persistent data and automatic restart after reboot. Offer Desktop when no server is available.
- Give beginners one short recommendation to approve. For PostgreSQL, lead with encrypted daily logical backups, three months of history and a read-only account. Start the first backup and report its outcome. Leave optional work for explicit requests.
- Export the existing master key only on behalf of root admin and deliver it privately to that same person. Workspace ownership alone gives no access. Explain recovery briefly and leave onboarding to root admin, who will see the same key again.
- Add one instruction to `api-design`: when changing the user API, check operation and error descriptions and update affected skill examples.

## Capabilities

### New Capabilities

### Modified Capabilities

- `website-agent-access`: publish the standalone installation skill.
- `api-http-server`: serve the release's skill and specify the backup workflow and safety rules it teaches.

## Impact

Change baseline: eb05d9476ebd6cd124f97ba6ad11994a3ba46d5e

Owned paths:
- .agents/skills/api-design/SKILL.md
- backend/README.md
- backend/api/SKILL.MD
- backend/api/api.go
- backend/internal/app/api_docs.go
- backend/internal/app/server_test.go
- docs/architecture.md
- frontend/vite.config.ts
- openspec/changes/01-publish-databasus-agent-skills/design.md
- openspec/changes/01-publish-databasus-agent-skills/proposal.md
- openspec/changes/01-publish-databasus-agent-skills/specs/api-http-server/spec.md
- openspec/changes/01-publish-databasus-agent-skills/specs/website-agent-access/spec.md
- openspec/changes/01-publish-databasus-agent-skills/tasks.md
- openspec/changes/01-publish-databasus-agent-skills/tests.md
- website/public/SKILL.MD
- website/public/llms.txt

Part 01 of 02. The website takes the agent through installation, then the running release guides it to the first backup. Part 02 handles root admin's first visit independently. No prerequisite code changes. Verification uses the existing website and frontend builds and server route tests.

Applies to root `AGENTS.md`, `backend/AGENTS.md`, `frontend/AGENTS.md` and `website/AGENTS.md`. Estimate 150 handwritten lines: 110 for both guides, 25 for serving, development proxy and documentation, 15 for route tests.

Out of scope: changes to `review-gate` or the website build, new API operations or backup defaults, MCP, a new CLI, automatic onboarding and agent benchmarks.
