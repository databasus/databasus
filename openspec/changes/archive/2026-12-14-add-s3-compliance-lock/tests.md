# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| S3 settings, destinations and deadlines | Migrations and upgrade | Existing settings and published files must load without invented protection. |
| Storage API and settings repository | Storage HTTP tests | Creation, replacement, access, secret retention and probes share the schema. |
| Ordinary uploads and uploads with explicit Object Lock | S3, shared provider and file store tests | Ordinary uploads skip lock calls. Explicit Object Lock requires a fresh configuration check before each attempt and an immutable version ID. Lost responses, partial failure and restart must preserve cleanup without replaying commits. |
| Azure Blob retry behavior | Azure Blob TestSaveFile | The shared retry requirement keeps retries after throttling for Azure Blob. |
| Deletion in progress | Storage cleanup lifecycle and abandonment | The deletion proxy must be the same destination that received the upload. |
| Backup callers | Logical copy, physical publication, instance delivery and recovery | The same receipt publishes primary data, secondary copies and archives. |
| Saved test revision | StorageComponent, request lifecycle and SFTP connection tests | A stale page must refresh before writing, and other providers still test without a revision. |
| S3 details and advanced options | Browser UI | The provider details scenario checks the editor, advanced controls and narrow screens. |
| Storage forms and generated types | Edit, lifecycle, detail and dictionary tests | Existing drafts and localized descriptions must reflect the optional duration. |
| Operator guidance | Provider permission tests | Both probes must reject even a longer default when a minimum is set and follow the documented bucket rules, permissions, ownership checks and verification behavior. |
| Real backup pipelines | Files, SQLite, PostgreSQL, MySQL, MariaDB and MongoDB end-to-end backups | Each publishes a receipt or cleans up an unpublished write. |
| Physical and instance recovery | PostgreSQL 17 and 19 chain and secondary restore, TestRecoveryCycle | Archives in MinIO, WAL and physical copies must still publish and restore. |

## Not selected

- The logical and physical backup suites cover the oldest and newest server versions. Intermediate versions, including PostgreSQL 18, use the same publication path, as do Patroni and CloudNativePG. Files and SQLite use their host fixtures.
- Removal-time discovery of inherited protection belongs to `respect-backup-object-lock`. This plan checks that ordinary publication succeeds without inspecting protection and keeps its destination for that check.
- The managed Neon test runs only when credentials are available. MinIO covers COMPLIANCE locally.
- The website runtime is unchanged. The README translations and website text have no executable behavior.

## Selection

```tests
backend ./migrations
backend ./internal/lib/apierror
suite upgrade
suite browser-ui
backend ./internal/modules/storages -run Test(S3|AbandonStorageCleanup|LocalStorageAfterRecovery|SftpSelectedConnection|SftpConnectionIdentity|CreateStorage|CreateInvalidStorage|UpdateStorage|TestStorage|ListStorages|StorageAccess|StorageSecrets|StorageFileCleanup|ChangeResourceAddress)
backend ./internal/modules/storages/internal/providers/s3
backend ./internal/modules/storages/internal/providers/azureblob -run TestSaveFile
backend ./internal/modules/storages/internal/providers -run Test(FileOperations|SaveFile|NeonObjectStorage)
backend ./internal/modules/storages/internal/files
backend ./internal/modules/backups -run Test(LogicalBackupCopy|StorageCleanupLifecycle)
backend ./internal/modules/backups/physicalapitests/backuping -run TestStaleStoragePublication
backend ./internal/modules/backups/physicalapitests/catalog -run TestPhysicalBackup
backend ./internal/modules/instancebackups -run Test(BackUpToEveryStorage|DeliverInstanceBackup|StartInstanceBackup|RecoveredInstallation)
backend ./internal/modules/backups/e2e/files -run '^TestBackupFiles$'
backend ./internal/modules/backups/e2e/sqlite -run '^Test(BackupSqlite|SqliteBackupInterruption)$'
backend ./internal/modules/backups/e2e/postgresql -run '^TestBackupAndRestorePostgresql$/^PostgreSQL_(12|19)$'
backend ./internal/modules/backups/e2e/mysql -run '^TestBackupAndRestoreMysql$/^MySQL_(5[.]7|26)$'
backend ./internal/modules/backups/e2e/mariadb -run '^TestBackupAndRestoreMariadb$/^MariaDB_(5[.]5|13[.]0)$'
backend ./internal/modules/backups/e2e/mongodb -run '^TestBackupAndRestoreMongodb$/^MongoDB_(4[.]2|9[.]0)$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run '^TestRestorePhysicalBackup(Chain|FromSecondaryStorage)$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run '^TestRestorePhysicalBackup(Chain|FromSecondaryStorage)$'
backend ./internal/modules/instancebackups/e2e -run '^TestRecoveryCycle$'
frontend src/features/edit-storage
frontend src/pages/storages/ui/show
frontend src/pages/storages/ui/StorageComponent.test.tsx
frontend src/app/ui/RequestLifecycle.test.tsx
frontend src/shared/i18n
```
