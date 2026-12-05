import { DatabaseType } from '@/entities/databases';
import type { TranslationKey } from '@/shared/i18n';

interface SourceSizeTextKeys {
  size: TranslationKey;
  tooltip: TranslationKey;
}

// A Files backup records the bytes of the archived files, not the size of a database.
export const getSourceSizeTextKeys = (databaseType: DatabaseType): SourceSizeTextKeys =>
  databaseType === DatabaseType.FILES
    ? { size: 'backups.logical.list.filesSize', tooltip: 'backups.logical.list.filesSizeTooltip' }
    : { size: 'backups.logical.list.databaseSize', tooltip: 'backups.logical.list.sizeTooltip' };
