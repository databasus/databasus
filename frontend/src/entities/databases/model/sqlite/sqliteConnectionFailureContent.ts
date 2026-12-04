import type { ConnectionErrorCode } from '@/entities/databases/model/postgresql/ConnectionErrorCode';
import type { TranslationKey } from '@/shared/i18n';

// The classes a SQLite check reports, one per step of the check.
export type SqliteConnectionFailure = Extract<
  ConnectionErrorCode,
  | 'CONNECTION_FAILED'
  | 'BAD_CREDENTIALS'
  | 'HOST_PLATFORM_UNSUPPORTED'
  | 'READER_NOT_STARTED'
  | 'FILE_NOT_FOUND'
  | 'FILE_NOT_READABLE'
  | 'WAL_SHM_NOT_ACCESSIBLE'
  | 'NOT_SQLITE_DATABASE'
>;

interface SqliteConnectionFailureContent {
  stepKey: TranslationKey;
  hintKey: TranslationKey;
  // Only a server Databasus could not reach may be behind an IP allow list.
  isIpAllowListHintShown: boolean;
}

export const sqliteConnectionFailureContent: Record<
  SqliteConnectionFailure,
  SqliteConnectionFailureContent
> = {
  CONNECTION_FAILED: {
    stepKey: 'databases.sqliteConnectionErrors.connectionFailed.step',
    hintKey: 'databases.sqliteConnectionErrors.connectionFailed.hint',
    isIpAllowListHintShown: true,
  },
  BAD_CREDENTIALS: {
    stepKey: 'databases.sqliteConnectionErrors.badCredentials.step',
    hintKey: 'databases.sqliteConnectionErrors.badCredentials.hint',
    isIpAllowListHintShown: false,
  },
  HOST_PLATFORM_UNSUPPORTED: {
    stepKey: 'databases.sqliteConnectionErrors.hostPlatformUnsupported.step',
    hintKey: 'databases.sqliteConnectionErrors.hostPlatformUnsupported.hint',
    isIpAllowListHintShown: false,
  },
  READER_NOT_STARTED: {
    stepKey: 'databases.sqliteConnectionErrors.readerNotStarted.step',
    hintKey: 'databases.sqliteConnectionErrors.readerNotStarted.hint',
    isIpAllowListHintShown: false,
  },
  FILE_NOT_FOUND: {
    stepKey: 'databases.sqliteConnectionErrors.fileNotFound.step',
    hintKey: 'databases.sqliteConnectionErrors.fileNotFound.hint',
    isIpAllowListHintShown: false,
  },
  FILE_NOT_READABLE: {
    stepKey: 'databases.sqliteConnectionErrors.fileNotReadable.step',
    hintKey: 'databases.sqliteConnectionErrors.fileNotReadable.hint',
    isIpAllowListHintShown: false,
  },
  WAL_SHM_NOT_ACCESSIBLE: {
    stepKey: 'databases.sqliteConnectionErrors.walShmNotAccessible.step',
    hintKey: 'databases.sqliteConnectionErrors.walShmNotAccessible.hint',
    isIpAllowListHintShown: false,
  },
  NOT_SQLITE_DATABASE: {
    stepKey: 'databases.sqliteConnectionErrors.notSqliteDatabase.step',
    hintKey: 'databases.sqliteConnectionErrors.notSqliteDatabase.hint',
    isIpAllowListHintShown: false,
  },
};

export const isSqliteConnectionFailure = (
  reason: ConnectionErrorCode,
): reason is SqliteConnectionFailure => reason in sqliteConnectionFailureContent;
