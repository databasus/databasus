# Proposal

## Why

An agent can add a database before the owner first opens Databasus. The owner then sees a choice between starting setup and restoring Databasus from a backup, even though setup is already under way. An earlier upgrade skipped this question for databases present at that time. Databases added later do not count today.

## What Changes

When any workspace gets its first database, Databasus records the setup choice as complete for the installation. This also covers existing installations with a database and the question still pending. Deleting the last database does not bring the question back. An empty workspace or storage alone changes nothing.

On a fresh installation with a database, the owner chooses a language and goes straight to the same master key the agent handed over. The owner still saves and confirms it in the UI and sees both recovery explanations. Recovery stays available in settings.

## Capabilities

### New Capabilities

### Modified Capabilities

- `master-key-export`: skip only the setup choice after database creation, preserving the owner's remaining steps and control over key acknowledgment.

## Impact

Change baseline: 6e5ebead942c09a2a7c7829a27911ae0c87ab57b

Owned paths:
- backend/internal/app/app.go
- backend/internal/app/wiring.go
- backend/internal/modules/instancebackups/internal/module/module.go
- backend/internal/modules/instancebackups/internal/onboarding/service.go
- backend/internal/modules/instancebackups/module.go
- backend/internal/modules/instancebackups/onboarding_step_test.go
- backend/migrations/20261227202300_instancebackups_complete_setup_with_database.sql
- backend/migrations/instancebackups_setup_choice_test.go
- frontend/src/pages/master-key-onboarding/ui/MasterKeyOnboardingPage.test.tsx
- openspec/changes/02-skip-setup-choice-after-database-creation/design.md
- openspec/changes/02-skip-setup-choice-after-database-creation/proposal.md
- openspec/changes/02-skip-setup-choice-after-database-creation/tasks.md
- openspec/changes/02-skip-setup-choice-after-database-creation/tests.md

Part 02 of 02, after `01-publish-databasus-agent-skills`. No build or test dependency on the guides. The existing API can reproduce the first visit without an agent. Verification uses the local database, migration and onboarding tests.

Applies to root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md` for screen coverage. Estimate 100 handwritten lines: 25 for event handling and wiring, 10 for the upgrade and 65 for regression tests. The API returns one fewer pending step when applicable. Its shape stays the same.

Out of scope: changing the key, acknowledging it for the owner, skipping other steps, altering recovery or redesigning onboarding.
