import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import type { InstanceBackupStatus } from '@/entities/instance-backups';
import { MasterKeyExport } from '@/features/export-master-key';
import { useStepWait } from '@/pages/master-key-onboarding/model/useStepWait';
import {
  OnboardingStepFrame,
  type StepProgress,
} from '@/pages/master-key-onboarding/ui/OnboardingStepFrame';

// Root admin reads the step before its action unlocks, instead of clicking through.
const KEY_STEP_WAIT_MILLISECONDS = 15_000;

interface Props {
  status: InstanceBackupStatus;
  progress: StepProgress;
}

export function MasterKeyStep({ status, progress }: Props) {
  const { t } = useTranslation();
  const { secondsLeft } = useStepWait(KEY_STEP_WAIT_MILLISECONDS);
  const [isKeySaved, setIsKeySaved] = useState(false);

  const isWaiting = secondsLeft > 0;

  return (
    <OnboardingStepFrame
      progress={progress}
      title={t('masterKey.onboarding.title')}
      description={t('masterKey.description')}
      isWide={false}
      actionLabel={
        isWaiting
          ? t('masterKey.onboarding.closeIn', { seconds: secondsLeft })
          : t('masterKey.onboarding.close')
      }
      isActionDisabled={!isKeySaved || isWaiting}
    >
      <MasterKeyExport
        isCodeRequired={status.isConfirmationCodeRequired}
        onKeySaved={() => setIsKeySaved(true)}
      />
    </OnboardingStepFrame>
  );
}
