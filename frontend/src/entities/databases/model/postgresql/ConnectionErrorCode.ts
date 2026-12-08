import type { ApiComponents } from '@/shared/api';

// The class of a failed connection test; all user-facing copy lives in the frontend.
export type ConnectionErrorCode = ApiComponents['schemas']['DatabaseConnectionFailure'];

export const ConnectionErrorCode = {
  ConnectionFailed: 'CONNECTION_FAILED',
  PgHbaNoEntry: 'PG_HBA_NO_ENTRY',
  BadCredentials: 'BAD_CREDENTIALS',
  NoReplicationPrivilege: 'NO_REPLICATION_PRIVILEGE',
  WalLevelInvalid: 'WAL_LEVEL_INVALID',
  NoWalSenders: 'NO_WAL_SENDERS',
  NoReplicationSlots: 'NO_REPLICATION_SLOTS',
  WalSummaryDisabled: 'WAL_SUMMARY_DISABLED',
  NoWalSwitchPrivilege: 'NO_WAL_SWITCH_PRIVILEGE',
  NoSlotWalLimit: 'NO_SLOT_WAL_LIMIT',
  CustomTablespaces: 'CUSTOM_TABLESPACES',
  SystemIdentifierMismatch: 'SYSTEM_IDENTIFIER_MISMATCH',
  PhysicalReplicationUnsupported: 'PHYSICAL_REPLICATION_UNSUPPORTED',
  DocumentdbCollections: 'DOCUMENTDB_COLLECTIONS',
  HostPlatformUnsupported: 'HOST_PLATFORM_UNSUPPORTED',
  ReaderNotStarted: 'READER_NOT_STARTED',
  FileNotFound: 'FILE_NOT_FOUND',
  FileNotReadable: 'FILE_NOT_READABLE',
  WalShmNotAccessible: 'WAL_SHM_NOT_ACCESSIBLE',
  NotSqliteDatabase: 'NOT_SQLITE_DATABASE',
  SftpUnavailable: 'SFTP_UNAVAILABLE',
} as const satisfies Record<string, ConnectionErrorCode>;
