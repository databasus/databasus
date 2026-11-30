import type { InstanceBackupSettings } from '@/entities/instance-backups';
import { isScheduleChanged } from '@/entities/schedules';
import { haveSameStorages } from '@/pages/instance-settings/model/haveSameStorages';

interface SettingsComparison {
  acknowledged: InstanceBackupSettings;
  shown: InstanceBackupSettings;
}

export const isInstanceBackupSettingsChanged = ({
  acknowledged,
  shown,
}: SettingsComparison): boolean =>
  isScheduleChanged({ acknowledged: acknowledged.schedule, shown: shown.schedule }) ||
  acknowledged.retentionDays !== shown.retentionDays ||
  acknowledged.shouldBackUpEveryStorage !== shown.shouldBackUpEveryStorage ||
  !haveSameStorages(acknowledged.selectedStorageIds, shown.selectedStorageIds) ||
  !haveSameStorages(acknowledged.excludedStorageIds, shown.excludedStorageIds);
