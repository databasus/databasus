import { isScheduleChanged } from '@/entities/schedules';
import type { VerificationConfig } from '@/pages/databases/verification/model/verificationContract';
import { VerificationScheduleType } from '@/pages/databases/verification/model/VerificationScheduleType';

interface VerificationConfigComparison {
  acknowledged: VerificationConfig;
  shown: VerificationConfig;
}

const areTriggersChanged = ({ acknowledged, shown }: VerificationConfigComparison): boolean =>
  acknowledged.notificationTriggers.length !== shown.notificationTriggers.length ||
  shown.notificationTriggers.some(
    (trigger) => !acknowledged.notificationTriggers.includes(trigger),
  );

const areBackupKindsChanged = ({ acknowledged, shown }: VerificationConfigComparison): boolean =>
  acknowledged.afterBackupKinds.length !== shown.afterBackupKinds.length ||
  shown.afterBackupKinds.some((kind) => !acknowledged.afterBackupKinds.includes(kind));

// Compares what the form shows, so an edit it no longer shows never counts as a difference.
export const isVerificationConfigChanged = ({
  acknowledged,
  shown,
}: VerificationConfigComparison): boolean => {
  if (acknowledged.isAutomaticVerificationEnabled !== shown.isAutomaticVerificationEnabled) {
    return true;
  }

  if (!shown.isAutomaticVerificationEnabled) return false;

  if (
    acknowledged.scheduleType !== shown.scheduleType ||
    areTriggersChanged({ acknowledged, shown })
  ) {
    return true;
  }

  if (shown.scheduleType === VerificationScheduleType.AFTER_BACKUP) {
    return areBackupKindsChanged({ acknowledged, shown });
  }

  return isScheduleChanged({ acknowledged: acknowledged.schedule, shown: shown.schedule });
};
