import type { ApiComponents } from '@/shared/api';
import type { TranslationKey } from '@/shared/i18n';

export type BackupCopyStatus =
  | ApiComponents['schemas']['LogicalBackupCopyStatus']
  | ApiComponents['schemas']['PhysicalBackupCopyStatus'];

export const BackupCopyStatus = {
  PENDING: 'PENDING',
  STORED: 'STORED',
  FAILING: 'FAILING',
} as const satisfies Record<string, BackupCopyStatus>;

export const BACKUP_COPY_STATUS_LABEL_KEYS: Record<BackupCopyStatus, TranslationKey> = {
  [BackupCopyStatus.STORED]: 'backups.list.copies.stored',
  [BackupCopyStatus.PENDING]: 'backups.list.copies.pending',
  [BackupCopyStatus.FAILING]: 'backups.list.copies.failing',
};
