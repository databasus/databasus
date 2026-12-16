# Recover Databasus during onboarding

## Why

After losing a server, root admin should be able to restore a backup before saving a temporary key or completing training.

## What Changes

- Offer recovery after language selection. Skip the choice on upgrade if any database exists.
- Store new Databasus archives up to 5 GiB as one S3 object. Illustrate download and recovery in all seven FAQs and show how to join older or larger split copies.

## Capabilities

### Modified Capabilities

- `master-key-export` adds the persisted choice.
- `databasus-backup-ui` shares the settings dialog with onboarding.
- `storages` selects the S3 layout by encrypted size.
- `databasus-recovery` describes the FAQ.

## Impact

**BREAKING** Clients must handle `SETUP_CHOICE` before key acknowledgment. Ship client and server together. See `backend/AGENTS.md`, `frontend/AGENTS.md` and `website/AGENTS.md`.

## Out of scope

- Changing recovery requests, retries, authentication, backup history or protection policies.
- Rewriting old objects, changing database backups or adding an assembly tool.
