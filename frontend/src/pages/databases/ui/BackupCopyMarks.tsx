import { Tooltip } from '@mantine/core';
import { useTranslation } from 'react-i18next';

import {
  BACKUP_COPY_STATUS_LABEL_KEYS,
  BackupCopyStatus,
} from '@/pages/databases/model/BackupCopyStatus';
import {
  type BackupCopyMark,
  getBackupCopyMarks,
} from '@/pages/databases/model/getBackupCopyMarks';

interface Props {
  copies: BackupCopyMark[];
  configStorageIds: string[];
  storageNames: Map<string, string>;
}

/* eslint-disable i18next/no-literal-string -- Tailwind classes, not copy */
const MARK_CLASS_NAMES: Record<BackupCopyStatus, string> = {
  [BackupCopyStatus.STORED]: 'border-success-fill bg-success-fill',
  [BackupCopyStatus.PENDING]: 'border-accent bg-accent motion-safe:animate-pulse',
  [BackupCopyStatus.FAILING]: 'border-danger bg-danger',
};
/* eslint-enable i18next/no-literal-string */

export const BackupCopyMarks = ({ copies, configStorageIds, storageNames }: Props) => {
  const { t } = useTranslation();
  const storageMarks = getBackupCopyMarks(copies, configStorageIds);

  if (storageMarks.length === 0) return null;

  return (
    // The first mark lines up with the circle of the logical status icon, which the 16px icon draws
    // 1/24 of its size from the left edge.
    <div className="mt-1 flex flex-wrap items-center gap-1 pl-[calc(1rem/24)]">
      {storageMarks.map(({ storageId, status }) => {
        const label = t(BACKUP_COPY_STATUS_LABEL_KEYS[status], {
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
