import type { ApiComponents } from '@/shared/api';

export type OnboardingStep = ApiComponents['schemas']['OnboardingStep'];

export const OnboardingStep = {
  LANGUAGE: 'LANGUAGE',
  SETUP_CHOICE: 'SETUP_CHOICE',
  MASTER_KEY: 'MASTER_KEY',
  SERVER_LOSS: 'SERVER_LOSS',
  CLOUD_LOSS: 'CLOUD_LOSS',
} as const satisfies Record<string, OnboardingStep>;
