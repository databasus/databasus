# Design

## Context

Root admin sees pending steps in `frontend/src/pages/master-key-onboarding/ui/MasterKeyOnboardingPage.tsx:25-89`. Recovery is available in `frontend/src/pages/instance-settings/ui/instance-backups/InstanceBackupsSection.tsx:171-241`. The catalog records the encrypted size before delivery in `backend/internal/modules/instancebackups/internal/catalog/production_service.go:151`.

## Goals / Non-Goals

Restore before training and make S3 archives easy to download. Keep the existing recovery protocol and storage protections.

## Decisions

Follow the module boundaries in `docs/architecture.md`, `backend/AGENTS.md`, `frontend/AGENTS.md` and `website/AGENTS.md`.

- Persist a separate step using the existing onboarding table. A language-screen link would disappear after language selection.
- Share the settings dialog as a feature. A second form would duplicate key handling, confirmation and cancellation.
- Pass the known size to the S3 writer. A filename heuristic could change unrelated streams. Use the existing multipart loop under one key through 5 GiB, checking size before completion. Preserve the split layout above that limit.
- Publish two join commands instead of maintaining an assembly program. Users check part numbers and sizes against the manifest themselves.

## Screens

```text
Step 2 of 5
How would you like to start?
[ Continue Databasus setup ]
[ Recover Databasus from backup ]
You can also recover from a backup later in Databasus settings.
```

The hint is gray. When this is the only pending step, omit the counter and use “Open Databasus”.

```text
Recover from a Databasus backup file                        [x]
Databasus backup file     [ Choose or drop a file ]
Choose the .dbbackup file from your backup storage.
How to combine a split backup
Master key of the source installation [ ******** ]
[ Cancel ] [ Upload and check ]

Replace this installation                                  [x]
Stop the old Databasus server before continuing. Otherwise both servers will run the same backups.
Snapshot of <date and time>, made by Databasus <version>.
Current accounts, settings and backup history are replaced by the snapshot.
Your current session ends, and you sign in with an account from the Databasus backup.
This also replaces your current master key. Save it first if you need to open backups from this installation.
[ ] I understand that the current state of this installation is replaced
[ Cancel ] [ Replace this installation ]
```

Settings keeps its history hint. Show “Choose a Databasus backup file.” and “Enter the master key.” beside missing inputs and disable upload until both are present. After a failed replacement, keep the failure alert above the empty fields, their hints and the onboarding FAQ link. Keep the existing code prompt when required.

```text
FAQ
[ S3 illustration with arrows to .dbbackup and Download ]
> How to combine a split backup
[ Before setup → Recover from backup beside Set up backups ]
[ After setup → Recover from backup below Recent backups ]
```

## Risks / Trade-offs

Commands do not verify checksums. Download all parts of one copy into an empty folder. Keep the source key, match the exact release and check the upload limit.

## Migration Plan

Record SETUP_CHOICE once if any database exists. Preserve all prior progress. Rollback removes only this step. Deploy server and client together.
