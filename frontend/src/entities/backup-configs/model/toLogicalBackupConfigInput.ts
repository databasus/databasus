import type { BackupConfig } from '@/entities/backup-configs/model/BackupConfig';
import { BackupSettingsType } from '@/entities/backup-configs/model/BackupSettingsType';
import type { LogicalBackupConfigInput } from '@/entities/backup-configs/model/LogicalBackupConfigInput';
import { toBackupConfigStorageInputs } from '@/entities/backup-configs/model/toBackupConfigStorageInputs';

export const toLogicalBackupConfigInput = (
  backupConfig: BackupConfig,
): LogicalBackupConfigInput | undefined => {
  const { settings } = backupConfig;
  if (settings.type !== BackupSettingsType.LOGICAL) return undefined;

  return {
    isBackupsEnabled: backupConfig.isBackupsEnabled,
    storages: toBackupConfigStorageInputs(backupConfig.storages),
    encryption: backupConfig.encryption,
    settings,
  };
};
