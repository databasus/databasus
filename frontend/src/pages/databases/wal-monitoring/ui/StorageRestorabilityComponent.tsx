import { useTranslation } from 'react-i18next';

import { getStorageRestorabilityText } from '@/pages/databases/wal-monitoring/lib/storageRestorabilityText';
import type { WalStreamStorageRestorability } from '@/pages/databases/wal-monitoring/model/WalStreamStorageRestorability';
import { MonitoringTextComponent } from '@/pages/databases/wal-monitoring/ui/MonitoringTextComponent';

interface Props {
  storageRestorability: WalStreamStorageRestorability[];
  // Undefined while the names load, so a storage is not called unknown before they arrive.
  storageNames: Map<string, string> | undefined;
  now: Date;
}

// With one storage its moment is the overall one the banner already names.
export const StorageRestorabilityComponent = ({
  storageRestorability,
  storageNames,
  now,
}: Props) => {
  const { t } = useTranslation();

  if (storageRestorability.length < 2) return null;

  return (
    <div className="mt-4">
      <div className="font-semibold">
        {t('backups.physical.monitoring.storageRestorability.title')}
      </div>

      <ul className="mt-1 space-y-1 text-sm">
        {storageRestorability.map((storage) => (
          <li key={storage.storageId} className="flex min-w-0 flex-wrap gap-x-2">
            <span className="min-w-0 font-medium wrap-anywhere">
              {storageNames
                ? (storageNames.get(storage.storageId) ?? t('backups.config.unknownStorage'))
                : ''}
            </span>
            <span className={storage.latestRestorableAt === null ? 'text-warning' : 'text-muted'}>
              <MonitoringTextComponent text={getStorageRestorabilityText(storage, now)} />
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
};
