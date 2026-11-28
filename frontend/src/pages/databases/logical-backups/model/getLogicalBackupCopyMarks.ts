import type { LogicalBackup } from '@/pages/databases/logical-backups/model/logicalBackupContract';
import type { LogicalBackupCopyStatus } from '@/pages/databases/logical-backups/model/LogicalBackupCopyStatus';
import { LogicalBackupStatus } from '@/pages/databases/logical-backups/model/LogicalBackupStatus';

interface StorageCopyMark {
  storageId: string;
  status: LogicalBackupCopyStatus;
}

// With one storage the backup status already says where the backup is, and a backup that has not
// completed has no copies to mark. A storage added a moment ago may have no copy in a list read
// before the save.
export const getLogicalBackupCopyMarks = (
  backup: LogicalBackup,
  configStorageIds: string[],
): StorageCopyMark[] => {
  if (configStorageIds.length < 2) return [];

  if (backup.status !== LogicalBackupStatus.COMPLETED) return [];

  return configStorageIds.flatMap((storageId) => {
    const storageCopy = backup.copies.find((copy) => copy.storageId === storageId);

    return storageCopy ? [{ storageId, status: storageCopy.status }] : [];
  });
};
