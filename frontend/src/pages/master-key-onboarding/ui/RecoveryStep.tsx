import type { TFunction } from 'i18next';
import { useTranslation } from 'react-i18next';

import type { OnboardingStep } from '@/entities/instance-backups';
import {
  createCloudLossScene,
  getCloudRoles,
} from '@/pages/master-key-onboarding/lib/cloudLossScene';
import type { CreateRecoveryScene } from '@/pages/master-key-onboarding/lib/recoveryScene';
import { createServerLossScene } from '@/pages/master-key-onboarding/lib/serverLossScene';
import { useStepWait } from '@/pages/master-key-onboarding/model/useStepWait';
import {
  OnboardingStepFrame,
  type StepProgress,
} from '@/pages/master-key-onboarding/ui/OnboardingStepFrame';
import { RecoverySceneView } from '@/pages/master-key-onboarding/ui/RecoverySceneView';

// Long enough to watch the story at least once, then think about it.
const RECOVERY_STEP_WAIT_MILLISECONDS = 30_000;

export type RecoveryStory = Extract<OnboardingStep, 'SERVER_LOSS' | 'CLOUD_LOSS'>;

interface StoryCopy {
  title: string;
  getStages: (passIndex: number) => string[];
  createScene: CreateRecoveryScene;
  isNarrowScene: boolean;
  isTitleNarrow: boolean;
}

const getStoryCopy = (story: RecoveryStory, t: TFunction): StoryCopy => {
  switch (story) {
    case 'SERVER_LOSS':
      return {
        title: t('masterKey.onboarding.serverLoss.title'),
        getStages: () => [
          t('masterKey.onboarding.serverLoss.stages.backups'),
          t('masterKey.onboarding.serverLoss.stages.serverLost'),
          t('masterKey.onboarding.serverLoss.stages.newServer'),
          t('masterKey.onboarding.serverLoss.stages.restore'),
          t('masterKey.onboarding.serverLoss.stages.backupsContinue'),
        ],
        createScene: createServerLossScene,
        isNarrowScene: true,
        isTitleNarrow: true,
      };
    case 'CLOUD_LOSS':
      return {
        title: t('masterKey.onboarding.cloudLoss.title'),
        getStages: (passIndex) => {
          const { lostCloud, rescueCloud } = getCloudRoles(passIndex);

          return [
            t('masterKey.onboarding.cloudLoss.stages.backups'),
            t('masterKey.onboarding.cloudLoss.stages.cloudLost', { number: lostCloud + 1 }),
            t('masterKey.onboarding.cloudLoss.stages.newServer', { number: rescueCloud + 1 }),
            t('masterKey.onboarding.cloudLoss.stages.databasusRestore'),
            t('masterKey.onboarding.cloudLoss.stages.databaseRestore'),
          ];
        },
        createScene: createCloudLossScene,
        isNarrowScene: false,
        isTitleNarrow: false,
      };
  }
};

const getActionLabel = (t: TFunction, isLast: boolean, secondsLeft: number) => {
  if (isLast) {
    return secondsLeft > 0
      ? t('masterKey.onboarding.openIn', { seconds: secondsLeft })
      : t('masterKey.onboarding.open');
  }

  return secondsLeft > 0
    ? t('masterKey.onboarding.nextIn', { seconds: secondsLeft })
    : t('masterKey.onboarding.next');
};

interface Props {
  story: RecoveryStory;
  progress: StepProgress;
}

export function RecoveryStep({ story, progress }: Props) {
  const { t, i18n } = useTranslation();
  const { appearedAt, secondsLeft } = useStepWait(RECOVERY_STEP_WAIT_MILLISECONDS);

  const copy = getStoryCopy(story, t);

  return (
    <OnboardingStepFrame
      progress={progress}
      title={copy.title}
      isTitleNarrow={copy.isTitleNarrow}
      isWide
      actionLabel={getActionLabel(t, progress.isLast, secondsLeft)}
      isActionDisabled={secondsLeft > 0}
    >
      {/* A language change remounts the scene with new labels and restarts its pass. */}
      <RecoverySceneView
        key={i18n.language}
        createScene={copy.createScene}
        getStages={copy.getStages}
        isNarrowScene={copy.isNarrowScene}
        appearedAt={appearedAt}
      />
    </OnboardingStepFrame>
  );
}
