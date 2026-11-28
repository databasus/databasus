import { useEffect } from 'react';

import { type BackupConfig, backupConfigApi } from '@/entities/backup-configs';
import { useSessionQuery } from '@/shared/api';

interface ProgressSource {
  databaseId: string;
  workspaceId: string;
  initial: BackupConfig | undefined;
  revision: number;
}

const PROGRESS_REFRESH_MS = 2000;

export const useBackupStorageProgress = ({
  databaseId,
  workspaceId,
  initial,
  revision,
}: ProgressSource) => {
  const query = useSessionQuery({
    queryKey: ['backup-storage-progress', workspaceId, databaseId, revision],
    enabled: false,
    queryFn: (signal) => backupConfigApi.getBackupConfig(databaseId, { signal }),
  });
  const config = query.data ?? initial;
  const { refetch, isFetching, error, isSessionActive } = query;

  const isInProgress =
    !!config?.cleanup.pendingFileCount ||
    !!config?.storages.some(
      (storage) => storage.sync.pendingBackupCount > 0 || storage.sync.failingBackupCount > 0,
    );

  useEffect(() => {
    if (!isSessionActive || !isInProgress || error !== null || isFetching) return;

    const timer = setTimeout(() => void refetch(), PROGRESS_REFRESH_MS);

    return () => clearTimeout(timer);
  }, [config, isInProgress, error, isFetching, refetch, isSessionActive]);

  return {
    cleanup: config?.cleanup,
    storages: config?.storages ?? [],
    completedBackupCount: config?.completedBackupCount ?? 0,
    progressError: error ?? undefined,
    retryProgress: () => void refetch(),
  };
};
