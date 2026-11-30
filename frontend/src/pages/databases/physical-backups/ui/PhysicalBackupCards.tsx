import { Loader } from '@mantine/core';
import type { JSX } from 'react';
import { useTranslation } from 'react-i18next';

import { formatBackupSize } from '@/pages/databases/lib/formatBackupSize';
import { getMarkedPhysicalBackupCopies } from '@/pages/databases/physical-backups/lib/getMarkedPhysicalBackupCopies';
import { getPhysicalBackupDuration } from '@/pages/databases/physical-backups/lib/getPhysicalBackupDuration';
import { type PhysicalBackupListItem } from '@/pages/databases/physical-backups/model/PhysicalBackupListItem';
import {
  PhysicalBackupActions,
  type PhysicalBackupRowActions,
} from '@/pages/databases/physical-backups/ui/PhysicalBackupActions';
import { PhysicalBackupCreatedAt } from '@/pages/databases/physical-backups/ui/PhysicalBackupCreatedAt';
import { PhysicalBackupStatusLabel } from '@/pages/databases/physical-backups/ui/PhysicalBackupStatusLabel';
import { PhysicalBackupTypeCellComponent } from '@/pages/databases/physical-backups/ui/PhysicalBackupTypeCellComponent';
import { BackupCopyMarks } from '@/pages/databases/ui/BackupCopyMarks';
import { useLocale } from '@/shared/i18n';

interface Props {
  backups: PhysicalBackupListItem[];
  configStorageIds: string[];
  storageNames: Map<string, string>;
  isLoading: boolean;
  actions: PhysicalBackupRowActions;
  onShowError: (backup: PhysicalBackupListItem) => void;
}

export const PhysicalBackupCards = ({
  backups,
  configStorageIds,
  storageNames,
  isLoading,
  actions,
  onShowError,
}: Props): JSX.Element => {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <Loader role="status" />
      </div>
    );
  }

  return (
    <div>
      {backups.map((backup) => (
        <div
          key={backup.id}
          className="mb-2 rounded-lg border border-border bg-surface p-4 shadow-sm"
        >
          <div className="space-y-3">
            <div className="flex items-start justify-between">
              <div>
                <div className="text-xs text-muted">{t('backups.list.columns.created')}</div>
                <div className="text-sm font-medium">
                  <PhysicalBackupCreatedAt backup={backup} />
                </div>
              </div>
              <div>
                <PhysicalBackupStatusLabel backup={backup} onShowError={onShowError} />
                <BackupCopyMarks
                  copies={getMarkedPhysicalBackupCopies(backup)}
                  configStorageIds={configStorageIds}
                  storageNames={storageNames}
                />
              </div>
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div>
                <div className="text-xs text-muted">{t('common.fields.type')}</div>
                <div className="text-sm font-medium">
                  <PhysicalBackupTypeCellComponent backup={backup} />
                </div>
              </div>
              <div>
                <div className="text-xs text-muted">{t('backups.list.columns.size')}</div>
                <div className="text-sm font-medium">
                  {formatBackupSize(backup.sizeMb, formatNumber)}
                </div>
              </div>
              <div>
                <div className="text-xs text-muted">{t('backups.list.columns.duration')}</div>
                <div className="text-sm font-medium">{getPhysicalBackupDuration(backup)}</div>
              </div>
            </div>

            <div className="flex items-center justify-end border-t border-border pt-3">
              <PhysicalBackupActions backup={backup} actions={actions} />
            </div>
          </div>
        </div>
      ))}
    </div>
  );
};
