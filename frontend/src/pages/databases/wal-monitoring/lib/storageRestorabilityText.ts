import dayjs from 'dayjs';

import { getRoundedDuration } from '@/pages/databases/wal-monitoring/lib/roundedDuration';
import type { MonitoringText } from '@/pages/databases/wal-monitoring/model/MonitoringText';
import type { WalStreamStorageRestorability } from '@/pages/databases/wal-monitoring/model/WalStreamStorageRestorability';

// A distance that rounds to zero minutes reads as none, because the rounded duration never says
// zero and "1 min behind" would overstate a storage a few seconds behind.
const SHOWN_BEHIND_FROM_SECONDS = 30;

export const getStorageRestorabilityText = (
  { latestRestorableAt, secondsBehindLatestRestorable }: WalStreamStorageRestorability,
  now: Date,
): MonitoringText => {
  if (latestRestorableAt === null) {
    return { key: 'backups.physical.monitoring.storageRestorability.notRestorable' };
  }

  const moment = {
    kind: 'moment' as const,
    at: latestRestorableAt,
    isToday: dayjs(latestRestorableAt).isSame(now, 'day'),
  };

  if (
    secondsBehindLatestRestorable === null ||
    secondsBehindLatestRestorable < SHOWN_BEHIND_FROM_SECONDS
  ) {
    return { key: 'backups.physical.monitoring.storageRestorability.upTo', params: { moment } };
  }

  return {
    key: 'backups.physical.monitoring.storageRestorability.upToBehind',
    params: {
      moment,
      duration: { kind: 'text', text: getRoundedDuration(secondsBehindLatestRestorable) },
    },
  };
};
