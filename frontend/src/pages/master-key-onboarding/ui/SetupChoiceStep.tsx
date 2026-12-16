import { Button } from '@mantine/core';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { InstanceRecoveryDialog } from '@/features/instance-recovery';
import {
  OnboardingStepFrame,
  type StepProgress,
} from '@/pages/master-key-onboarding/ui/OnboardingStepFrame';
import { useSession } from '@/shared/auth';

interface Props {
  progress: StepProgress;
  isCodeRequired: boolean;
}

export function SetupChoiceStep({ progress, isCodeRequired }: Props) {
  const { t } = useTranslation();
  const session = useSession();
  const [isRecoveryOpen, setIsRecoveryOpen] = useState(false);

  return (
    <>
      <OnboardingStepFrame
        progress={progress}
        title={t('setupChoice.title')}
        isWide={false}
        actionLabel={
          progress.isLast ? t('masterKey.onboarding.open') : t('setupChoice.continueSetup')
        }
        isActionDisabled={progress.isCompleting}
        secondaryAction={
          <>
            <Button
              fullWidth
              className="mt-3"
              styles={{
                root: { height: 'auto', minHeight: '2.25rem', paddingBlock: '0.5rem' },
                inner: { height: 'auto' },
                label: { whiteSpace: 'normal', overflowWrap: 'anywhere', lineHeight: 1.4 },
              }}
              disabled={progress.isCompleting}
              onClick={() => setIsRecoveryOpen(true)}
            >
              {t('setupChoice.recover')}
            </Button>
            <p className="mt-3 text-center text-sm text-balance text-muted">
              {t('setupChoice.later')}
            </p>
          </>
        }
      />
      {isRecoveryOpen && (
        <InstanceRecoveryDialog
          key={session.generation}
          isOnboarding
          isCodeRequired={isCodeRequired}
          onClose={() => setIsRecoveryOpen(false)}
        />
      )}
    </>
  );
}
