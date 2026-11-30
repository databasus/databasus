import type { BackupCopyStatus } from '@/pages/databases/model/BackupCopyStatus';

export interface BackupCopyMark {
  storageId: string;
  status: BackupCopyStatus;
}

// With one storage the row status already says where the backup is. A copy in a storage outside
// the list is on its way out, and a storage added a moment ago may have no copy in a list read
// before the save.
export const getBackupCopyMarks = (
  copies: BackupCopyMark[],
  configStorageIds: string[],
): BackupCopyMark[] => {
  if (configStorageIds.length < 2) return [];

  return configStorageIds.flatMap((storageId) => {
    const storageCopy = copies.find((copy) => copy.storageId === storageId);

    return storageCopy ? [{ storageId, status: storageCopy.status }] : [];
  });
};
