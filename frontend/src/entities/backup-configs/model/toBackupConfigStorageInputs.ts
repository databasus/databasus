import type { BackupConfigStorage } from '@/entities/backup-configs/model/BackupConfigStorage';
import type { BackupConfigStorageInput } from '@/entities/backup-configs/model/BackupConfigStorageInput';

export const toBackupConfigStorageInputs = (
  storages: BackupConfigStorage[],
): BackupConfigStorageInput[] => storages.map(({ storageId }) => ({ storageId }));
