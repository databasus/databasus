import { Alert, Button, Loader } from '@mantine/core';
import { CircleAlert, TriangleAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import type { FileScan } from '@/entities/databases';
import type { FileScanState } from '@/features/database-connection/model/FileScanState';
import { translateApiError, useLocale } from '@/shared/i18n';
import { formatBytes } from '@/shared/lib';

interface Props {
  scanState?: FileScanState;
  startFailure?: unknown;
  isStarting: boolean;
  // How many of the shown unreadable paths a whole-path pattern can still exclude.
  excludableUnreadableCount: number;
  onStop: () => void;
  onScanAgain: () => void;
  onExcludeUnreadable: () => void;
}

const hasMatchedNothing = (excluded: FileScan['total']) =>
  excluded.fileCount === 0 && excluded.directoryCount === 0;

export const FileScanPanel = ({
  scanState,
  startFailure,
  isStarting,
  excludableUnreadableCount,
  onStop,
  onScanAgain,
  onExcludeUnreadable,
}: Props) => {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();

  const formatSize = (bytes: number) => formatBytes(bytes, formatNumber);

  const scanAgainButton = (
    <Button variant="light" size="xs" onClick={onScanAgain} loading={isStarting}>
      {t('databases.files.scan.scanAgain')}
    </Button>
  );

  if (startFailure !== undefined) {
    return (
      <div className="mt-5">
        <Alert
          color="danger"
          icon={<CircleAlert aria-hidden size={16} />}
          title={translateApiError(startFailure, t)}
        />
        <div className="mt-2">{scanAgainButton}</div>
      </div>
    );
  }

  if (!scanState) {
    return isStarting ? (
      <div className="mt-5 flex items-center gap-2 text-sm text-muted">
        <Loader size={14} />
        {t('databases.files.scan.running')}
      </div>
    ) : null;
  }

  const { scan, isStoppedByUser } = scanState;

  const renderCounters = () => (
    <dl className="m-0 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
      <dt className="text-muted">{t('databases.files.scan.labels.files')}</dt>
      <dd className="m-0">{formatNumber(scan.included.fileCount)}</dd>
      <dt className="text-muted">{t('databases.files.scan.labels.size')}</dt>
      <dd className="m-0">{formatSize(scan.included.sizeBytes)}</dd>
      {scan.currentDirectory && (
        <>
          <dt className="text-muted">{t('databases.files.scan.labels.reading')}</dt>
          <dd className="m-0 truncate font-mono text-xs leading-5">{scan.currentDirectory}</dd>
        </>
      )}
    </dl>
  );

  if (scan.status === 'RUNNING') {
    return (
      <section aria-label={t('databases.files.scan.title')} className="mt-5">
        <div className="mb-2 flex items-center gap-2 text-sm font-semibold">
          <Loader size={14} />
          {t('databases.files.scan.running')}
        </div>
        {renderCounters()}
        <Button variant="light" size="xs" className="mt-3" onClick={onStop}>
          {t('databases.files.scan.stop')}
        </Button>
      </section>
    );
  }

  if (scan.status === 'FAILED') {
    return (
      <section aria-label={t('databases.files.scan.title')} className="mt-5">
        <Alert
          color="danger"
          icon={<CircleAlert aria-hidden size={16} />}
          title={t('databases.files.scan.failed')}
        >
          {scan.failureReason && (
            <div className="font-mono text-xs break-all">{scan.failureReason}</div>
          )}
        </Alert>
        <div className="mt-2">{scanAgainButton}</div>
      </section>
    );
  }

  if (scan.status === 'CANCELED') {
    return (
      <section aria-label={t('databases.files.scan.title')} className="mt-5">
        {isStoppedByUser && (
          <div className="mb-2 text-sm text-muted">{t('databases.files.scan.stopped')}</div>
        )}
        {renderCounters()}
        <div className="mt-3">{scanAgainButton}</div>
      </section>
    );
  }

  // A pattern that leaves nothing out is most likely mistyped; the other sums only add noise to the
  // size the user decides on.
  const unmatchedPatterns = scan.excludedByPattern
    .filter(({ excluded }) => hasMatchedNothing(excluded))
    .map(({ pattern }) => pattern);

  const excluded = {
    sizeBytes: scan.total.sizeBytes - scan.included.sizeBytes,
    fileCount: scan.total.fileCount - scan.included.fileCount,
    directoryCount: scan.total.directoryCount - scan.included.directoryCount,
  };
  const isAnythingExcluded = !hasMatchedNothing(excluded) || excluded.sizeBytes > 0;

  return (
    <section aria-label={t('databases.files.scan.title')} className="mt-5 flex flex-col gap-3">
      <dl className="m-0 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm text-muted">
        <dt>{t('databases.files.scan.result.toBackUp')}</dt>
        <dd className="m-0">{formatSize(scan.included.sizeBytes)}</dd>
        <dt>{t('databases.files.scan.result.files')}</dt>
        <dd className="m-0">{formatNumber(scan.included.fileCount)}</dd>
        {isAnythingExcluded && (
          <>
            <dt className="mt-2">{t('databases.files.scan.result.excluded')}</dt>
            <dd className="m-0 mt-2">{formatSize(excluded.sizeBytes)}</dd>
            <dt>{t('databases.files.scan.result.excludedFiles')}</dt>
            <dd className="m-0">{formatNumber(excluded.fileCount)}</dd>
            <dt>{t('databases.files.scan.result.excludedFolders')}</dt>
            <dd className="m-0">{formatNumber(excluded.directoryCount)}</dd>
          </>
        )}
      </dl>

      {unmatchedPatterns.length > 0 && (
        <div className="text-sm text-muted">
          {t('databases.files.scan.result.unmatchedPatterns')}{' '}
          <span className="font-mono text-xs break-all">{unmatchedPatterns.join(', ')}</span>
        </div>
      )}

      {scan.unreadableCount > 0 && (
        <Alert
          color="warning"
          icon={<TriangleAlert aria-hidden size={16} />}
          title={t('databases.files.scan.result.unreadableTitle', {
            count: formatNumber(scan.unreadableCount),
          })}
        >
          <div>{t('databases.files.scan.result.unreadableHint')}</div>
          <ul className="m-0 mt-2 list-none p-0 font-mono text-xs break-all">
            {scan.unreadablePaths.map((unreadablePath) => (
              <li key={unreadablePath}>{unreadablePath}</li>
            ))}
          </ul>
          {excludableUnreadableCount > 0 && (
            <Button variant="light" size="xs" className="mt-3" onClick={onExcludeUnreadable}>
              {t('databases.files.scan.result.excludeUnreadable')}
            </Button>
          )}
        </Alert>
      )}
    </section>
  );
};
