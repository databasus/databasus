import type { LogicalBackupConfigInput, LogicalBackupSettings } from '@/entities/backup-configs';
import { isScheduleComplete } from '@/entities/schedules';
import { hasShownGfsPeriod } from '@/pages/databases/backup-config/model/hasShownGfsPeriod';
import { LogicalRetentionPolicy } from '@/pages/databases/backup-config/model/LogicalRetentionPolicy';

const isRetentionComplete = (settings: LogicalBackupSettings): boolean => {
  const { retention } = settings;

  switch (retention.policy) {
    case LogicalRetentionPolicy.TIME_PERIOD:
      return Boolean(retention.period);
    case LogicalRetentionPolicy.COUNT:
      return retention.count > 0;
    case LogicalRetentionPolicy.GFS:
      return hasShownGfsPeriod(settings);
  }
};

// The server validates retention with backups off too, while a schedule and encryption apply only
// to running backups. The storage list stays out, because a saved configuration may leave it empty.
export const isLogicalBackupConfigComplete = (config: LogicalBackupConfigInput): boolean => {
  if (!isRetentionComplete(config.settings)) return false;
  if (!config.isBackupsEnabled) return true;

  return Boolean(config.encryption) && isScheduleComplete(config.settings.schedule);
};
