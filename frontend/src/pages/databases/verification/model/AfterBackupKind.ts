import type { ApiComponents } from '@/shared/api';
import type { TranslationKey } from '@/shared/i18n';

export type AfterBackupKind = ApiComponents['schemas']['PhysicalBackupKind'];

export const AfterBackupKind = {
  FULL: 'FULL',
  INCREMENTAL: 'INCREMENTAL',
} as const satisfies Record<string, AfterBackupKind>;

export const AFTER_BACKUP_KIND_LABEL_KEYS: Record<AfterBackupKind, TranslationKey> = {
  [AfterBackupKind.FULL]: 'backups.physical.types.full',
  [AfterBackupKind.INCREMENTAL]: 'backups.physical.types.incremental',
};
