# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Local storage provider: settings, validation, reserved folders, merge rule, file operations through `os.Root`, connection test | `backend ./internal/modules/storages/internal/providers/local/...` | The provider and its startup probe are tested there directly, including the cross-filesystem copy path |
| Startup storage probe, whose `SaveFile` and `DeleteFile` move onto `os.Root` and which now passes `ReservedFolders` | `TestProbeStorage` in `./internal/app`, `TestBinary` in `./cmd/databasus` | `TestProbeStorage` calls `ProbeStorage` directly; the `TestBinary` subtest runs `--test-storage` in the built binary and checks that the probe is saved and removed |
| Storages API: the new `subPath` field, its validation, its fixed value and the conversion between API and settings | `TestCreateStorage`, `TestCreateInvalidStorage`, `TestUpdateStorage`, `TestTestStorage`, `TestTestStorageSettings`, `TestListStorages`, `TestLocalStorageAfterRecovery`, `TestStorageFileCleanup` in `./internal/modules/storages` | They create, change, test, list and clean up local storages through the API, and the new subtests live in the first six |
| `lib/config` deriving `WalQueueFolder`, and `internal/app` filling `ReservedFolders` and `WalQueueDir` from it | `TestLoad` in `./internal/lib/config`, plus the storages and backups module tests above | The config test checks every derived data path, and both modules build the application through `apptest`, which wires the folders |
| Migration adding `storages_local.sub_path` | `TestStorages*` in `./migrations` | The new `TestStoragesLocalSubPathMigration` and the existing storages migration tests read `storages_local` rows |
| File operations every backup uses on local storage | `TestLogicalBackupInLocalSubPath`, `TestStartLogicalBackup`, `TestDownloadLogicalBackup`, `TestLogicalBackupCopy`, `TestDeleteLogicalBackup` in `./internal/modules/backups` | The backups module tests save, read, copy and delete through local storages, and the new test covers the sub-path |
| Local storage editor and the storages screens | `frontend src/features/edit-storage`, `frontend src/pages/storages` | The editor gains the advanced settings and the details gain a local storage view |
| Generated API types and the storage entity | `frontend src/entities/storages` | The local storage settings type gains `subPath` |
| Interface dictionaries of all seven locales | `frontend src/shared/i18n/dictionaries.test.ts` | It checks that every locale has the new keys |

## Not selected

- Physical backups, WAL archiving and their e2e suites: they reach local storage through the same `SaveFile`, `OpenFile` and `DeleteFile` that the provider tests and the backups module tests cover with an empty sub-path, and nothing in them reads the sub-path. The local WAL queue itself is not touched; only its path is now also handed to `storages`.
- Databasus backups in `./internal/modules/instancebackups`: they write through the same provider methods without any sub-path logic of their own.
- Engine e2e suites under `./internal/modules/backups/e2e`: they differ by engine, not by how the local storage publishes a file.
- `suite upgrade`: the migration only adds a column with a default, and the selected migration test covers a row created before it.
- `suite e2e-browser`: the browser scenario creates a local storage without a sub-path, which the API tests cover.
- The Docker filesystem suite: it is not a plan selector and needs NFS and CIFS support on the host. The probe path it exercises is covered here by `probe_test.go` and `TestBinary`.

## Selection

```tests
backend ./internal/modules/storages/internal/providers/local/...
backend ./cmd/databasus -run 'TestBinary'
backend ./internal/app -run 'TestProbeStorage'
backend ./internal/modules/storages -run 'TestCreateStorage|TestCreateInvalidStorage|TestUpdateStorage$|TestTestStorage|TestListStorages$|TestLocalStorageAfterRecovery|TestStorageFileCleanup'
backend ./migrations/... -run 'TestStorages'
backend ./internal/modules/backups -run 'TestLogicalBackupInLocalSubPath|TestStartLogicalBackup|TestDownloadLogicalBackup$|TestLogicalBackupCopy$|TestDeleteLogicalBackup'
backend ./internal/lib/config -run 'TestLoad'
frontend src/features/edit-storage
frontend src/pages/storages
frontend src/entities/storages
frontend src/shared/i18n/dictionaries.test.ts
```
