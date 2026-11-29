import type { OnboardingStep } from '@/entities/instance-backups/model/OnboardingStep';
import { getApiClient, requireData, type ApiComponents } from '@/shared/api';

export const onboardingStepApi = {
  // Completing MASTER_KEY is what records the current key as saved; the export and the download
  // never do.
  async complete(
    step: OnboardingStep,
  ): Promise<ApiComponents['schemas']['OnboardingStepCompletion']> {
    return requireData(
      await getApiClient().PUT('/onboarding-steps/{onboardingStep}', {
        params: { path: { onboardingStep: step } },
        body: { isCompleted: true },
      }),
    );
  },
};
