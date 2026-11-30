import { Button, Tooltip } from '@mantine/core';
import { CircleAlert, CircleCheck, CircleX, RefreshCw, TriangleAlert } from 'lucide-react';
import type { JSX } from 'react';
import { useTranslation } from 'react-i18next';

import { type PhysicalBackupListItem } from '@/pages/databases/physical-backups/model/PhysicalBackupListItem';
import {
  PhysicalBackupStatus,
  PHYSICAL_BACKUP_STATUS_LABEL_KEYS,
} from '@/pages/databases/physical-backups/model/PhysicalBackupStatus';

interface Props {
  backup: PhysicalBackupListItem;
  onShowError: (backup: PhysicalBackupListItem) => void;
}

export const PhysicalBackupStatusLabel = ({ backup, onShowError }: Props): JSX.Element => {
  const { t } = useTranslation();

  // A missing segment before a WAL range is its health state, so it takes the
  // place of the status, styled like the other broken-chain warning.
  if (backup.hasGapBefore) {
    return (
      <Tooltip label={t('backups.physical.list.walRange.gapBeforeTooltip')}>
        <div className="flex w-fit cursor-help items-center text-warning">
          <TriangleAlert className="mr-2 inline-block shrink-0 align-middle" size={16} />
          <div>{t('backups.physical.list.walRange.gap')}</div>
        </div>
      </Tooltip>
    );
  }

  const label = t(PHYSICAL_BACKUP_STATUS_LABEL_KEYS[backup.status]);

  if (backup.failMessage) {
    return (
      <Tooltip label={t('backups.list.clickToSeeErrorDetails')}>
        <Button
          variant="transparent"
          size="xs"
          color={backup.status === PhysicalBackupStatus.CHAIN_BROKEN ? 'warning' : 'danger'}
          className="!h-auto !px-0 underline"
          leftSection={<CircleAlert size="1em" className="inline-block shrink-0 align-middle" />}
          onClick={() => onShowError(backup)}
        >
          {label}
        </Button>
      </Tooltip>
    );
  }

  switch (backup.status) {
    case PhysicalBackupStatus.COMPLETED:
      return (
        <div className="flex items-center text-success">
          <CircleCheck className="mr-2 inline-block shrink-0 align-middle" size={16} />
          <div>{label}</div>
        </div>
      );
    case PhysicalBackupStatus.IN_PROGRESS:
      return (
        <div className="flex items-center font-bold text-accent">
          <RefreshCw className="mr-2 inline-block shrink-0 animate-spin align-middle" size={16} />
          <div>{label}</div>
        </div>
      );
    case PhysicalBackupStatus.ERROR:
      return (
        <div className="flex items-center text-danger">
          <CircleAlert className="mr-2 inline-block shrink-0 align-middle" size={16} />
          <div>{label}</div>
        </div>
      );
    case PhysicalBackupStatus.CHAIN_BROKEN:
      return (
        <div className="flex items-center text-warning">
          <TriangleAlert className="mr-2 inline-block shrink-0 align-middle" size={16} />
          <div>{label}</div>
        </div>
      );
    case PhysicalBackupStatus.CANCELED:
      return (
        <div className="flex items-center text-muted">
          <CircleX className="mr-2 inline-block shrink-0 align-middle" size={16} />
          <div>{label}</div>
        </div>
      );
  }
};
