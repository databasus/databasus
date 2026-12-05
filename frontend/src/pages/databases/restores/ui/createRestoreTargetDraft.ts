import {
  DatabaseType,
  type RestoreTargetDraft,
  createDefaultDatabaseSettings,
} from '@/entities/databases';

// The target is usually another server, so it starts as a new database of the backup's engine. A
// physical backup is restored by other means, and a SQLite or Files backup by putting the
// downloaded file in place, so none of them has a target.
export const createRestoreTargetDraft = (type: DatabaseType): RestoreTargetDraft | undefined =>
  type === DatabaseType.POSTGRES_PHYSICAL ||
  type === DatabaseType.SQLITE ||
  type === DatabaseType.FILES
    ? undefined
    : {
        scenario: 'restore',
        settings: createDefaultDatabaseSettings(type),
        hasUserChosenSslMode: false,
      };
