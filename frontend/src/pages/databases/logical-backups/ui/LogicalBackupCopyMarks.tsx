import { Tooltip } from '@mantine/core';
import { useTranslation } from 'react-i18next';

import { getLogicalBackupCopyMarks } from '@/pages/databases/logical-backups/model/getLogicalBackupCopyMarks';
import type { LogicalBackup } from '@/pages/databases/logical-backups/model/logicalBackupContract';
import {
  LOGICAL_BACKUP_COPY_STATUS_LABEL_KEYS,
  LogicalBackupCopyStatus,
} from '@/pages/databases/logical-backups/model/LogicalBackupCopyStatus';

interface Props {
  backup: LogicalBackup;
  configStorageIds: string[];
  storageNames: Map<string, string>;
}

/* eslint-disable i18next/no-literal-string -- Tailwind classes, not copy */
const MARK_CLASS_NAMES: Record<LogicalBackupCopyStatus, string> = {
  [LogicalBackupCopyStatus.STORED]: 'border-success-fill bg-success-fill',
  [LogicalBackupCopyStatus.PENDING]: 'border-accent bg-accent motion-safe:animate-pulse',
  [LogicalBackupCopyStatus.FAILING]: 'border-danger bg-danger',
};
/* eslint-enable i18next/no-literal-string */

export const LogicalBackupCopyMarks = ({ backup, configStorageIds, storageNames }: Props) => {
  const { t } = useTranslation();
  const storageMarks = getLogicalBackupCopyMarks(backup, configStorageIds);

  if (storageMarks.length === 0) return null;

  return (
    // The 16px status icon draws its circle 1/24 of its size from the left edge, and the first mark
    // starts at that circle.
    <div className="mt-1 flex flex-wrap items-center gap-1 pl-[calc(1rem/24)]">
      {storageMarks.map(({ storageId, status }) => {
        const label = t(LOGICAL_BACKUP_COPY_STATUS_LABEL_KEYS[status], {
          storage: storageNames.get(storageId) ?? t('backups.config.unknownStorage'),
        });

        return (
          <Tooltip key={storageId} label={label}>
            <span
              role="img"
              aria-label={label}
              className={`inline-block h-2.5 w-2.5 shrink-0 rounded-full border-2 ${MARK_CLASS_NAMES[status]}`}
            />
          </Tooltip>
        );
      })}
    </div>
  );
};
