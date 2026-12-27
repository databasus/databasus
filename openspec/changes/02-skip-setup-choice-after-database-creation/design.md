# Design

## Context

The migration at `backend/migrations/20261216142713_instancebackups_setup_choice.sql:2-5` records the choice only for databases present when it runs. The backend builds pending steps from recorded progress and the current key acknowledgment (`backend/internal/modules/instancebackups/internal/onboarding/service.go:39-60`). The UI takes that ordered list once when onboarding opens (`frontend/src/pages/master-key-onboarding/ui/MasterKeyOnboardingPage.tsx:23-30`).

## Goals / Non-Goals

**Goals:** Use one durable fact to handle new databases and installations missed by the previous upgrade. Keep the same ordered list for UI and API clients.

**Non-Goals:** Polling for changes while a screen is open, a client-specific flag or a new way to export or confirm the key.

## Decisions

### Record the choice in the existing creation transaction

The databases module already publishes `DatabaseCreated` for creation and copying (`backend/internal/modules/databases/module.go:68-70`). Subscribe the instance backups module in `backend/internal/app/wiring.go:62-71` and `backend/internal/app/app.go:342-350`. Follow `backend/AGENTS.md` and `docs/architecture.md:62,85-87`: expose the handler through the module and let the onboarding service own the write. Use its existing insert-if-missing operation with the application clock. No count query is needed. A failed transaction leaves no completion, repeated creates preserve it and deletion requires no action.

Keep the explicit root-admin completion checks in `backend/internal/modules/instancebackups/internal/onboarding/service.go:65-100`. Hiding the choice only in the browser would leave it pending on the server, which would then reject the key step as out of order. Filtering on each read would also bring back the question after deletion.

### Cover databases already added

The earlier migration cannot run twice on an upgraded installation. Add one forward data migration with the same conditional insert and conflict handling. Preserve existing completion times, acknowledgments and encrypted data. No schema change or recurring job. Clarify the existing step description in `backend/api/openapi.yaml:7932-7937` and regenerate using the normal tooling.

## Screens

The same UI renders fewer pending steps. Keep the existing texts and actions under `frontend/AGENTS.md` (`frontend/src/shared/i18n/locales/en.ts:2670-2680,2698-2711`). No new controls or translations.

```text
Databasus                         Step 1 of 4
Choose the interface language
[Language choices in their native names]
[Next]
                  |
                  v
Databasus                         Step 2 of 4
Save the master key
Databasus encrypts backups with this key. If you lose this server,
you will need the key to decrypt your backups (including the backup
of Databasus itself)
[Partial key preview] [Copy] [Download]
[I've saved it in a safe place]
                  |
                  v
SERVER_LOSS (3 of 4) --> CLOUD_LOSS (4 of 4)
```

Language selection advances directly to the key on a new installation with a database. The usual code challenge, copy or download and timed confirmation still apply. The owner sees the same key even after the agent has downloaded it. If the choice is still pending, the owner can open the recovery dialog from that step.

## Risks / Trade-offs

- An already open page has its original numbering → Preserve that snapshot. The next opening or reload uses current progress.
- A database can belong to another workspace → Record the installation-wide choice without revealing that database's identity.

## Migration Plan

Create the migration with Goose as required by `backend/AGENTS.md:110`. Apply before serving requests. Upgrades are one-way (`docs/architecture.md:114-118`); fix forward and never delete recorded choices to undo a deployment.
