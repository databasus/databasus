import { useState } from 'react';

import {
  type InstanceBackupStatus,
  type OnboardingStep,
  onboardingStepApi,
} from '@/entities/instance-backups';
import { LanguageStep } from '@/pages/master-key-onboarding/ui/LanguageStep';
import { MasterKeyStep } from '@/pages/master-key-onboarding/ui/MasterKeyStep';
import type { StepProgress } from '@/pages/master-key-onboarding/ui/OnboardingStepFrame';
import { RecoveryStep } from '@/pages/master-key-onboarding/ui/RecoveryStep';
import { SetupChoiceStep } from '@/pages/master-key-onboarding/ui/SetupChoiceStep';
import { useSessionMutation } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { useScreenHeight } from '@/shared/hooks';
import { BrandNavbar } from '@/shared/ui';

interface Props {
  status: InstanceBackupStatus;
  onCompleted: () => Promise<unknown>;
}

// The application opens only after root admin completes every pending step, and this screen
// offers no way around that. The list is the one the page received: the status is read again only
// after the last step, so the numbering never changes under root admin's eyes.
export function MasterKeyOnboardingPage({ status, onCompleted }: Props) {
  const screenHeight = useScreenHeight();
  const isCurrent = useSessionGuard();
  const [steps] = useState(() => status.pendingOnboardingSteps);
  const [stepIndex, setStepIndex] = useState(0);
  const [completionError, setCompletionError] = useState<unknown>();

  const completeMutation = useSessionMutation({
    mutationFn: async (step: OnboardingStep) => {
      await onboardingStepApi.complete(step);
      if (isCurrent() && isLast) await onCompleted();
    },
  });

  const step = steps[stepIndex];
  const isLast = stepIndex === steps.length - 1;

  const complete = async () => {
    if (completeMutation.isPending) return;

    setCompletionError(undefined);

    try {
      await completeMutation.mutateAsync(step);
      if (!isCurrent()) return;

      if (!isLast) setStepIndex(stepIndex + 1);
    } catch (failure: unknown) {
      if (isCurrent()) setCompletionError(failure);
    } finally {
      if (isCurrent()) completeMutation.reset();
    }
  };

  const progress: StepProgress = {
    stepNumber: stepIndex + 1,
    stepCount: steps.length,
    isLast,
    isCompleting: completeMutation.isPending,
    completionError,
    onComplete: () => void complete(),
  };

  return (
    <div
      className="flex min-h-0 min-w-0 flex-col overflow-y-auto bg-surface text-content"
      style={{ height: screenHeight }}
    >
      {/* On a phone the onboarding needs the whole screen; the language step offers the language. */}
      <BrandNavbar shouldHideControlsOnMobile />

      {step === 'LANGUAGE' && <LanguageStep key={step} progress={progress} />}
      {step === 'SETUP_CHOICE' && (
        <SetupChoiceStep progress={progress} isCodeRequired={status.isConfirmationCodeRequired} />
      )}
      {step === 'MASTER_KEY' && <MasterKeyStep key={step} status={status} progress={progress} />}
      {(step === 'SERVER_LOSS' || step === 'CLOUD_LOSS') && (
        <RecoveryStep key={step} story={step} progress={progress} />
      )}
    </div>
  );
}
