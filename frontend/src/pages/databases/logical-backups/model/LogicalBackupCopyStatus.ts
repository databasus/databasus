import type { ApiComponents } from '@/shared/api';
import type { TranslationKey } from '@/shared/i18n';

export type LogicalBackupCopyStatus = ApiComponents['schemas']['LogicalBackupCopyStatus'];

export const LogicalBackupCopyStatus = {
  PENDING: 'PENDING',
  STORED: 'STORED',
  FAILING: 'FAILING',
} as const satisfies Record<string, LogicalBackupCopyStatus>;

export const LOGICAL_BACKUP_COPY_STATUS_LABEL_KEYS: Record<
  LogicalBackupCopyStatus,
  TranslationKey
> = {
  [LogicalBackupCopyStatus.STORED]: 'backups.logical.list.copies.stored',
  [LogicalBackupCopyStatus.PENDING]: 'backups.logical.list.copies.pending',
  [LogicalBackupCopyStatus.FAILING]: 'backups.logical.list.copies.failing',
};
