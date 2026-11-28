import { Button, Loader } from '@mantine/core';
import { TriangleAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import type { BackupConfigStorage } from '@/entities/backup-configs';
import { getStorageLogoFromType, storageApi } from '@/entities/storages';
import { useSessionQuery } from '@/shared/api';
import { translateApiError, useLocale } from '@/shared/i18n';
import { LoadFailure } from '@/shared/ui';

interface Props {
  workspaceId: string;
  storages: BackupConfigStorage[];
  completedBackupCount: number;
  refreshError?: unknown;
  onRetryRefresh?: () => void;
}

export const BackupStorageSyncList = ({
  workspaceId,
  storages,
  completedBackupCount,
  refreshError,
  onRetryRefresh,
}: Props) => {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();

  const namesQuery = useSessionQuery({
    queryKey: ['backup-storage-sync-names', workspaceId],
    enabled: storages.length > 0,
    queryFn: (signal) => storageApi.listAllStorages(workspaceId, { signal }),
  });
  const workspaceStorages = namesQuery.data;
  const namesLoadError = namesQuery.error ?? undefined;
  const isSyncInProgress = storages.some(
    (storage) => storage.sync.pendingBackupCount > 0 || storage.sync.failingBackupCount > 0,
  );

  if (storages.length === 0) {
    return <div className="text-muted">{t('backups.config.noStorages')}</div>;
  }

  return (
    <div className="min-w-0 flex-1">
      <ol aria-label={t('backups.config.storageList')} className="space-y-1">
        {storages.map(({ storageId, sync }, index) => {
          const storage = workspaceStorages?.find((item) => item.id === storageId);
          const storageName =
            storage?.name ?? (workspaceStorages ? t('backups.config.unknownStorage') : '');

          return (
            <li key={storageId} className="min-w-0 wrap-anywhere">
              <div className="flex flex-wrap items-center gap-x-2">
                <span className="min-w-0">{storageName}</span>
                {storage && (
                  <img
                    src={getStorageLogoFromType(storage.settings.type)}
                    alt=""
                    className="h-4 w-4 shrink-0"
                  />
                )}
                {index === 0 && (
                  <span className="rounded bg-raised px-1.5 text-xs text-muted">
                    {t('backups.config.primaryStorage')}
                  </span>
                )}
              </div>
              {sync.storedBackupCount < completedBackupCount && (
                <div className="flex items-center gap-1 text-xs text-muted">
                  {sync.pendingBackupCount > 0 && <Loader size={10} role="status" />}
                  <span>
                    {t('backups.config.syncSummary', {
                      stored: formatNumber(sync.storedBackupCount),
                      total: formatNumber(completedBackupCount),
                    })}
                  </span>
                </div>
              )}
              {sync.failingBackupCount > 0 && (
                <div className="flex items-start gap-1 text-xs text-warning">
                  <TriangleAlert aria-hidden size={12} className="mt-0.5 shrink-0" />
                  <span>
                    {t('backups.config.syncFailing', {
                      count: formatNumber(sync.failingBackupCount),
                    })}
                  </span>
                </div>
              )}
            </li>
          );
        })}
      </ol>

      {namesLoadError !== undefined && (
        <LoadFailure
          className="mt-1"
          error={namesLoadError}
          onRetry={() => void namesQuery.refetch()}
        />
      )}

      {refreshError !== undefined && isSyncInProgress && (
        <div className="mt-1 text-sm text-danger">
          <span>{translateApiError(refreshError, t)}</span>
          <Button
            variant="transparent"
            onClick={onRetryRefresh}
            className="!h-auto max-w-full !whitespace-normal"
          >
            {t('backups.config.retrySyncStatus')}
          </Button>
        </div>
      )}
    </div>
  );
};
