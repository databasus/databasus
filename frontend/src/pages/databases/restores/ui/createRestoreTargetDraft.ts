import {
  DatabaseType,
  type RestoreTargetDraft,
  createDefaultDatabaseSettings,
} from '@/entities/databases';

// The target is usually another server, so it starts as a new database of the backup's engine. A
// physical backup is restored by other means and a SQLite backup by putting the downloaded file in
// place, so neither has a target.
export const createRestoreTargetDraft = (type: DatabaseType): RestoreTargetDraft | undefined =>
  type === DatabaseType.POSTGRES_PHYSICAL || type === DatabaseType.SQLITE
    ? undefined
    : {
        scenario: 'restore',
        settings: createDefaultDatabaseSettings(type),
        hasUserChosenSslMode: false,
      };
