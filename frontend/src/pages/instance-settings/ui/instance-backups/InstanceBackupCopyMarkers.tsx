import { Tooltip } from '@mantine/core';
import { useTranslation } from 'react-i18next';

import {
  INSTANCE_BACKUP_COPY_STATUS_LABEL_KEYS,
  type InstanceBackupCopy,
} from '@/entities/instance-backups';

type CopyMarkerState = 'queued' | 'stored' | 'failed' | 'gone';

const MARKER_PRESENTATIONS: Record<CopyMarkerState, { className: string }> = {
  queued: { className: 'border-accent bg-accent' },
  stored: { className: 'border-success-fill bg-success-fill' },
  failed: { className: 'border-danger bg-danger' },
  gone: { className: 'border-muted bg-transparent' },
};

const COPY_MARKER_STATES: Record<InstanceBackupCopy['status'], CopyMarkerState> = {
  PENDING: 'queued',
  UPLOADING: 'queued',
  RETRYING: 'queued',
  STORED: 'stored',
  FAILED: 'failed',
  INTERRUPTED: 'failed',
  DELETED: 'gone',
};

interface Props {
  copies: InstanceBackupCopy[];
}

// One circle per copy shows at a glance where a backup landed; the label carries the details for
// screen readers and the tooltip for pointer and keyboard users.
export function InstanceBackupCopyMarkers({ copies }: Props) {
  const { t } = useTranslation();

  if (copies.length === 0) return null;

  return (
    <ul
      className="flex flex-wrap items-center gap-1"
      aria-label={t('instanceBackups.history.copies')}
    >
      {copies.map((copy) => {
        // A copy whose storage was deleted cannot be reached any more, whatever its last status.
        const state = copy.storageId ? COPY_MARKER_STATES[copy.status] : 'gone';
        const names = { storage: copy.storageName, workspace: copy.workspaceName };
        const status = t(INSTANCE_BACKUP_COPY_STATUS_LABEL_KEYS[copy.status]);
        let label = t('instanceBackups.history.copy', { ...names, status });

        if (!copy.storageId) {
          label = t('instanceBackups.history.copyUnavailable', names);
        } else if (copy.lastError && state !== 'stored') {
          label = t('instanceBackups.history.copyWithError', {
            ...names,
            status,
            error: copy.lastError,
          });
        }

        return (
          <li key={copy.id} className="flex">
            <Tooltip label={label} multiline maw={320}>
              <span
                role="img"
                tabIndex={0}
                aria-label={label}
                data-copy-state={state}
                className={`inline-block h-2.5 w-2.5 rounded-full border ${MARKER_PRESENTATIONS[state].className}`}
              />
            </Tooltip>
          </li>
        );
      })}
    </ul>
  );
}
