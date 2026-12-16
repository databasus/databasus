# Test plan

## Impact

| Area | Checks | Risk |
|---|---|---|
| Progress | Migration, upgrade, onboarding, status and key tests | Preserve previous progress and enforce order. |
| Delivery | Instance backup tests and TestRecoveryCycle | Recover an archive above 16 MiB directly from MinIO and compare history bytes. |
| S3 | Provider, file registration, compliance and cleanup | Check boundary sizes, split files, failures, deletion and ordinary streams. |
| Interface | Onboarding, navigation, dialogs, dictionaries, browser UI | Check both entries, permissions, progress, keyboard and localization. |
| Registration | Browser E2E | Complete onboarding or recover, then verify access to restored workspaces. |
| FAQ | Website build and Playwright outside the selector | Check illustrations and commands across locales. Run the Unix example on Linux. |

## Not selected

No database engine commands, other storage layouts, agent workflows, environment imports or test infrastructure change. The website has separate checks. Windows and macOS execution require those platforms.

## Selection

```tests
backend ./migrations -run ^TestSetupChoiceMigration$
backend ./internal/modules/instancebackups -run '^Test(CompleteOnboardingStep|CreateMasterKeyExport|RequestMasterKeyConfirmation|MasterKeyExportCodeRequirement|GetInstanceBackupSetupReminder|TrackInstanceBackupHealth|StartInstanceBackup|DeliverInstanceBackup|RestartDuringInstanceBackup|BackUpToEveryStorage|ApplyInstanceBackupRetention|DownloadInstanceBackup|GetInstanceRecovery|CreateInstanceRecovery|CancelInstanceRecovery|ApplyInstanceRecovery|RequestInstanceRecoveryConfirmation|RecoveredInstallation|InstanceBackupsAfterRecovery)$'
backend ./internal/modules/instancebackups/e2e -run ^TestRecoveryCycle$
backend ./internal/modules/storages/internal/files -run '^Test(WriteFile|ConfirmFileWrites|RequestFileDeletions|StartBackgroundWrite|GetStorageReader)$'
backend ./internal/modules/storages -run '^Test(S3MultipartProbe|S3Publication|S3Compliance|StorageFileCleanup.*)$'
backend ./internal/modules/storages/internal/providers/s3 -run '^Test(TestConnectionReplay|TestConnectionMultipartFailure|TestConnectionCompliance|SaveFile.*|OpenFile|ReadChunkedStream|DeleteFile|CheckDeletion)$'
backend ./internal/modules/storages/internal/providers -run ^TestFileOperations$/^S3$
frontend src/pages/master-key-onboarding
frontend src/app/ui/WorkspaceNavigation.test.tsx -t "Master key onboarding"
frontend src/widgets/instance-backup-status/ui/FloatingBackupNotice.test.tsx
frontend src/shared/i18n/dictionaries.test.ts
frontend src/shared/i18n/websitePages.test.ts
frontend src/features/instance-recovery
frontend src/pages/instance-settings/ui/instance-backups
suite browser-ui
suite e2e-browser
suite upgrade
```
