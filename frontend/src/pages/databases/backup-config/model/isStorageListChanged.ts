import type { BackupConfigStorageInput } from '@/entities/backup-configs';

interface StorageListComparison {
  acknowledged: BackupConfigStorageInput[];
  shown: BackupConfigStorageInput[];
}

// The order counts, because the first storage is the primary one the dump is written to.
export const isStorageListChanged = ({ acknowledged, shown }: StorageListComparison): boolean =>
  acknowledged.length !== shown.length ||
  shown.some((storage, index) => storage.storageId !== acknowledged[index]?.storageId);
