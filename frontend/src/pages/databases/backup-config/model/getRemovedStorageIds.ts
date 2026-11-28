import type { BackupConfigStorageInput } from '@/entities/backup-configs';

export const getRemovedStorageIds = ({
  acknowledged,
  shown,
}: {
  acknowledged: BackupConfigStorageInput[];
  shown: BackupConfigStorageInput[];
}): string[] => {
  const shownIds = shown.map((storage) => storage.storageId);

  return acknowledged
    .map((storage) => storage.storageId)
    .filter((storageId) => !shownIds.includes(storageId));
};
