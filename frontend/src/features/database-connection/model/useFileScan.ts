import { useEffect, useRef, useState } from 'react';

import { type DatabaseSettingsTarget, type FileScan, databaseApi } from '@/entities/databases';
import type { FileScanState } from '@/features/database-connection/model/FileScanState';
import { useFixedQueryPolling, useSessionQuery } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { RequestRevision } from '@/shared/lib/RequestRevision';

const SCAN_POLL_INTERVAL_MS = 1000;
const SCAN_QUERY_NAME = 'file-scan';

const isRunning = (scan: FileScan | undefined) => scan?.status === 'RUNNING';

// The server ends a scan nobody reads after its own limit, so a cancel that fails is left to it.
const cancelInBackground = (fileScanId: string) => {
  databaseApi.cancelFileScan(fileScanId).catch(() => undefined);
};

// A file scan the form starts after a successful connection test and reads every second until it
// ends. Answers that arrive after the settings changed are ignored, as connection test answers are.
export const useFileScan = () => {
  const [scanState, setScanState] = useState<FileScanState>();
  const [startFailure, setStartFailure] = useState<unknown>();
  const [isStarting, setIsStarting] = useState(false);
  const revision = useRef(new RequestRevision());
  const runningScanId = useRef<string | undefined>(undefined);
  const isActive = useSessionGuard();

  const shownScan = scanState?.scan;
  const isScanRunning = isRunning(shownScan);
  const fileScanId = shownScan?.id ?? '';

  const pollQuery = useSessionQuery({
    queryKey: [SCAN_QUERY_NAME, fileScanId],
    queryFn: (signal) => databaseApi.getFileScan(fileScanId, { signal }),
    enabled: isScanRunning,
    gcTime: 0,
  });

  useFixedQueryPolling({
    query: pollQuery,
    intervalMs: SCAN_POLL_INTERVAL_MS,
    isEnabled: isScanRunning,
    shouldRunInBackground: true,
  });

  const polledScan = pollQuery.data;

  useEffect(() => {
    if (!polledScan) return;

    setScanState((currentState) =>
      currentState && currentState.scan.id === polledScan.id && isRunning(currentState.scan)
        ? { ...currentState, scan: polledScan }
        : currentState,
    );
  }, [polledScan]);

  useEffect(() => {
    runningScanId.current = isScanRunning ? fileScanId : undefined;
  }, [isScanRunning, fileScanId]);

  useEffect(
    () => () => {
      if (runningScanId.current) cancelInBackground(runningScanId.current);
    },
    [],
  );

  const start = async (target: DatabaseSettingsTarget) => {
    const startRevision = revision.current.Invalidate();
    const isCurrent = () => isActive() && revision.current.IsCurrent(startRevision);

    setScanState(undefined);
    setStartFailure(undefined);
    setIsStarting(true);

    try {
      const startedScan = await databaseApi.startFileScan(target);

      if (isCurrent()) {
        setScanState({ scan: startedScan, isStoppedByUser: false });
      } else if (isRunning(startedScan)) {
        cancelInBackground(startedScan.id);
      }
    } catch (e) {
      if (isCurrent()) setStartFailure(e);
    } finally {
      if (isCurrent()) setIsStarting(false);
    }
  };

  const cancelShownScan = async (isStoppedByUser: boolean) => {
    if (!shownScan || !isRunning(shownScan)) return;

    const stopRevision = revision.current.GetCurrent();

    try {
      const stoppedScan = await databaseApi.cancelFileScan(shownScan.id);
      if (!isActive() || !revision.current.IsCurrent(stopRevision)) return;

      setScanState((currentState) =>
        currentState?.scan.id === stoppedScan.id
          ? { ...currentState, scan: stoppedScan, isStoppedByUser }
          : currentState,
      );
    } catch (e) {
      if (isActive() && revision.current.IsCurrent(stopRevision)) setStartFailure(e);
    }
  };

  const stop = () => cancelShownScan(true);

  // Saving ends the scan without telling the user they stopped it.
  const endForSave = () => cancelShownScan(false);

  // A path, a pattern or an SSH setting changed: the numbers describe other settings, and the
  // connection test must run again before another scan.
  const discard = () => {
    revision.current.Invalidate();
    if (shownScan && isRunning(shownScan)) cancelInBackground(shownScan.id);

    setScanState(undefined);
    setStartFailure(undefined);
    setIsStarting(false);
  };

  return { scanState, startFailure, isStarting, start, stop, endForSave, discard };
};
