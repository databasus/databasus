import { useTranslation } from 'react-i18next';

import type { BackupStorageRemovalImpact } from '@/entities/backup-configs';
import { isStorageRemovalLossy } from '@/pages/databases/backup-config/model/isStorageRemovalLossy';
import { useLocale } from '@/shared/i18n';

interface Props {
  impact: BackupStorageRemovalImpact | undefined;
  isPhysical: boolean;
}

export const StorageRemovalDescription = ({ impact, isPhysical }: Props) => {
  const { t } = useTranslation();
  const { formatNumber, formatDateTime } = useLocale();

  if (!impact || !isStorageRemovalLossy(impact)) {
    return <p>{t('backups.storageRemoval.copiesDeleted')}</p>;
  }

  if (!isPhysical) {
    return (
      <p>
        {t('backups.storageRemoval.backupsDeleted', {
          count: formatNumber(impact.backupsToDeleteCount),
        })}
      </p>
    );
  }

  const formatWalPeriod = ({
    from,
    to,
  }: BackupStorageRemovalImpact['lostWalTimeRanges'][number]) => {
    const formattedFrom = formatDateTime(from);
    const formattedTo = formatDateTime(to);

    return formattedFrom === formattedTo
      ? formattedFrom
      : t('backups.storageRemoval.walPeriod', { from: formattedFrom, to: formattedTo });
  };

  return (
    <div className="space-y-2">
      <p>{t('backups.storageRemoval.physicalLosses')}</p>

      {(impact.fullBackupsToDeleteCount > 0 || impact.incrementalBackupsToDeleteCount > 0) && (
        <ul>
          {impact.fullBackupsToDeleteCount > 0 && (
            <li>
              {t('backups.storageRemoval.fullBackupsDeleted', {
                count: formatNumber(impact.fullBackupsToDeleteCount),
              })}
            </li>
          )}
          {impact.incrementalBackupsToDeleteCount > 0 && (
            <li>
              {t('backups.storageRemoval.incrementalBackupsDeleted', {
                count: formatNumber(impact.incrementalBackupsToDeleteCount),
              })}
            </li>
          )}
        </ul>
      )}

      {impact.lostWalSegmentCount > 0 && (
        <div>
          <p>
            {t('backups.storageRemoval.walSegmentsDeleted', {
              count: formatNumber(impact.lostWalSegmentCount),
            })}
          </p>
          {impact.lostWalTimeRanges.length > 0 && (
            <>
              <p>{t('backups.storageRemoval.lostWalPeriods')}</p>
              <ul className="list-disc pl-5">
                {impact.lostWalTimeRanges.map((range) => (
                  <li key={`${range.from}-${range.to}`}>{formatWalPeriod(range)}</li>
                ))}
              </ul>
            </>
          )}
        </div>
      )}
    </div>
  );
};
