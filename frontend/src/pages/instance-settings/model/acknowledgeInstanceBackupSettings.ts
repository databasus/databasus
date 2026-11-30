import type { InstanceBackupSettings } from '@/entities/instance-backups';
import { isScheduleChanged } from '@/entities/schedules';
import { haveSameStorages } from '@/pages/instance-settings/model/haveSameStorages';

interface Acknowledgment {
  current: InstanceBackupSettings;
  submitted: InstanceBackupSettings;
  acknowledged: InstanceBackupSettings;
}

// A field edited again while the save was pending keeps the newer input; every other field takes
// the acknowledged value.
export const acknowledgeInstanceBackupSettings = ({
  current,
  submitted,
  acknowledged,
}: Acknowledgment): InstanceBackupSettings => ({
  schedule: isScheduleChanged({ acknowledged: submitted.schedule, shown: current.schedule })
    ? current.schedule
    : acknowledged.schedule,
  retentionDays:
    current.retentionDays === submitted.retentionDays
      ? acknowledged.retentionDays
      : current.retentionDays,
  shouldBackUpEveryStorage:
    current.shouldBackUpEveryStorage === submitted.shouldBackUpEveryStorage
      ? acknowledged.shouldBackUpEveryStorage
      : current.shouldBackUpEveryStorage,
  selectedStorageIds: haveSameStorages(submitted.selectedStorageIds, current.selectedStorageIds)
    ? acknowledged.selectedStorageIds
    : current.selectedStorageIds,
  excludedStorageIds: haveSameStorages(submitted.excludedStorageIds, current.excludedStorageIds)
    ? acknowledged.excludedStorageIds
    : current.excludedStorageIds,
});
