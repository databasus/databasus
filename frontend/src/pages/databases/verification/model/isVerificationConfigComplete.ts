import { isScheduleComplete } from '@/entities/schedules';
import type { VerificationConfig } from '@/pages/databases/verification/model/verificationContract';
import { VerificationScheduleType } from '@/pages/databases/verification/model/VerificationScheduleType';

interface VerificationConfigCompleteness {
  config: VerificationConfig;
  // A physical database names the backup kinds it verifies after; a logical one has no kinds.
  isBackupKindRequired: boolean;
}

// The server validates the schedule only while verification is on and runs on it.
export const isVerificationConfigComplete = ({
  config,
  isBackupKindRequired,
}: VerificationConfigCompleteness): boolean => {
  if (!config.isAutomaticVerificationEnabled) return true;

  if (config.scheduleType === VerificationScheduleType.AFTER_BACKUP) {
    return !isBackupKindRequired || config.afterBackupKinds.length > 0;
  }

  return isScheduleComplete(config.schedule);
};
