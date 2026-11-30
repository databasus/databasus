import dayjs from 'dayjs';
import type { JSX } from 'react';
import { useTranslation } from 'react-i18next';

import { type PhysicalBackupListItem } from '@/pages/databases/physical-backups/model/PhysicalBackupListItem';
import { PhysicalBackupType } from '@/pages/databases/physical-backups/model/PhysicalBackupType';
import { useLocale } from '@/shared/i18n';

interface Props {
  backup: PhysicalBackupListItem;
}

export const PhysicalBackupCreatedAt = ({ backup }: Props): JSX.Element => {
  const { t } = useTranslation();
  const { formatRelativeTime, formatDateTime } = useLocale();

  const createdAt = dayjs.utc(backup.createdAt).local();

  if (backup.type === PhysicalBackupType.WAL && backup.completedAt) {
    const lastReceivedAt = dayjs.utc(backup.completedAt).local();

    return (
      <div className="grid grid-cols-[auto_1fr] gap-x-2">
        <span className="text-muted">{t('backups.physical.list.walRange.from')}</span>
        <span>
          {formatDateTime(backup.createdAt)}{' '}
          <span className="text-muted">({formatRelativeTime(createdAt)})</span>
        </span>

        <span className="text-muted">{t('backups.physical.list.walRange.to')}</span>
        <span>
          {formatDateTime(backup.completedAt)}{' '}
          <span className="text-muted">({formatRelativeTime(lastReceivedAt)})</span>
        </span>

        <span className="text-muted">{t('backups.physical.list.walRange.segments')}</span>
        <span>{backup.walSegmentsCount}</span>
      </div>
    );
  }

  return (
    <div>
      {formatDateTime(backup.createdAt)}
      <div className="text-muted">({formatRelativeTime(createdAt)})</div>
    </div>
  );
};
