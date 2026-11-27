import { CircleAlert, CircleCheck, CircleX, type LucideIcon, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import {
  INSTANCE_BACKUP_COPY_STATUS_LABEL_KEYS,
  INSTANCE_BACKUP_STATUS_LABEL_KEYS,
  type InstanceBackup,
} from '@/entities/instance-backups';
import { InstanceBackupCopyMarkers } from '@/pages/instance-settings/ui/instance-backups/InstanceBackupCopyMarkers';
import { InstanceBackupDownloadAction } from '@/pages/instance-settings/ui/instance-backups/InstanceBackupDownloadAction';
import { useLocale } from '@/shared/i18n';
import { formatBytes } from '@/shared/lib';

const OUTCOME_PRESENTATIONS: Record<
  InstanceBackup['status'],
  { Icon: LucideIcon; className: string }
> = {
  IN_PROGRESS: { Icon: RefreshCw, className: 'text-accent [&>svg]:animate-spin' },
  COMPLETED: { Icon: CircleCheck, className: 'text-success' },
  PARTIAL: { Icon: CircleAlert, className: 'text-warning' },
  FAILED: { Icon: CircleX, className: 'text-danger' },
  INTERRUPTED: { Icon: CircleX, className: 'text-danger' },
};

interface Props {
  backup: InstanceBackup;
}

export function InstanceBackupRow({ backup }: Props) {
  const { t } = useTranslation();
  const { formatNumber, formatDateTime, formatDateTimeWithRelativeTime } = useLocale();
  const instant = backup.snapshotAt ?? backup.startedAt;
  const time = formatDateTime(instant);
  const { Icon, className } = OUTCOME_PRESENTATIONS[backup.status];
  // A retrying copy keeps the error of its last attempt but has not failed, so it is not listed.
  const failedCopies = backup.copies.filter(
    (copy) => copy.status === 'FAILED' || copy.status === 'INTERRUPTED',
  );

  return (
    // From the small breakpoint the rows share the columns of the list, so times, outcomes and sizes
    // line up; narrower screens wrap each row instead.
    <li className="flex flex-wrap items-center gap-x-4 gap-y-1 px-3 py-1 sm:col-span-full sm:grid sm:grid-cols-subgrid sm:gap-y-0">
      <time dateTime={instant}>{formatDateTimeWithRelativeTime(instant)}</time>
      <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
        <span className={`inline-flex items-center gap-1 ${className}`}>
          <Icon aria-hidden size={14} className="shrink-0" />
          {t(INSTANCE_BACKUP_STATUS_LABEL_KEYS[backup.status])}
        </span>
        <InstanceBackupCopyMarkers copies={backup.copies} />
      </span>
      <span className="text-muted sm:text-right">
        {typeof backup.sizeBytes === 'number' && formatBytes(backup.sizeBytes, formatNumber)}
      </span>
      <span className="hidden sm:block" />
      {/* The height of the md download button, so a row without a download keeps the same height. */}
      <span className="ml-auto flex min-h-7 items-center sm:ml-0">
        <InstanceBackupDownloadAction
          backup={backup}
          label={t('instanceBackups.history.downloadBackup', { time })}
        />
      </span>

      {(backup.failureReason || failedCopies.length > 0) && (
        <div className="mb-1 basis-full space-y-1 text-xs break-words text-danger sm:col-span-full">
          {backup.failureReason && <p>{backup.failureReason}</p>}
          {failedCopies.map((copy) => (
            <p key={copy.id} className="wrap-anywhere">
              {t('instanceBackups.history.copy', {
                storage: copy.storageName,
                workspace: copy.workspaceName,
                status: t(INSTANCE_BACKUP_COPY_STATUS_LABEL_KEYS[copy.status]),
              })}
              <span className="block">{copy.lastError}</span>
            </p>
          ))}
        </div>
      )}
    </li>
  );
}
