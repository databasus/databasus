import type { ApiComponents } from '@/shared/api';

export type VerificationMethod = ApiComponents['schemas']['VerificationMethod'];
export const VerificationMethod = {
  LOGICAL: 'LOGICAL',
  PHYSICAL: 'PHYSICAL',
} as const satisfies Record<string, VerificationMethod>;
