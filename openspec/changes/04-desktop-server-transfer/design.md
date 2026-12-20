# Design

## Context

At `2ad620ea`, `backend/cmd/databasus/desktop_recovery_test.go:226` transfers an installation between a Desktop process and a clean server in the test process. The helper at line 186 accepts any completed archive. Creating the first storage can trigger an archive before the user backup exists.

## Goals / Non-Goals

Exercise the existing [recovery path](../../../docs/architecture.md#recovery) through the API under `backend/AGENTS.md`. Use a matching release and the same migration bundle. Keep Docker packaging and cloud-provider matrices separate.

## Decisions

- Use the real MinIO container and a unique bucket as the only destination for both backups. Reuse the storage setup where possible. `backend/internal/app/apptest/storage_namespace.go:39` requires an in-process session, so reuse the bucket setup separately for the external Desktop client.
- Use the plain PostgreSQL 17 branch of the round trip at `backend/cmd/databasus/desktop_backups_test.go:107`. Capture schema and a checksum over rows ordered by primary key before backup. One text value cannot detect lost constraints or missing rows.
- Before creating any storage, save manual mode with an empty destination list. Only selected storages count in manual mode (`backend/internal/modules/instancebackups/internal/configs/destination_service.go:20`). Create S3 storage directly after signup and workspace creation. Once the encrypted logical copy succeeds, reuse `waitForDesktopBackup` to select this first destination. Its first completed archive must now contain the logical backup. This avoids an earlier dump and separate run tracking. Keep the successful S3 copy and exported key separately.
- Stop Desktop before starting the target to avoid competing schedules. Remove the disposable source profile from its original location. Use a fresh server session and the recovered storage without supplying its credentials again. Check the same backup ID and restore into the empty database.

## Risks / Trade-offs

Keep the existing workspace and runtime type assertions. MinIO proves the transfer through the S3 interface without external credentials. Provider-specific behavior remains covered separately.
