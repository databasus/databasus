import {
  BackupSettingsType,
  type LogicalBackupConfigInput,
  type PhysicalBackupConfigInput,
} from '@/entities/backup-configs';
import { logicalBackupApi } from '@/pages/databases/logical-backups/api/logicalBackupApi';
import { ApiError } from '@/shared/api';

export const startFirstBackup = async (
  databaseId: string,
  backupConfig: LogicalBackupConfigInput | PhysicalBackupConfigInput,
): Promise<void> => {
  if (!backupConfig.isBackupsEnabled || backupConfig.settings.type === BackupSettingsType.PHYSICAL)
    return;

  try {
    await logicalBackupApi.startLogicalBackup(databaseId);
  } catch (error) {
    // The scheduler can start the first backup as soon as the configuration is saved.
    if (error instanceof ApiError && error.status === 409 && error.code === 'already_running')
      return;

    throw error;
  }
};
