import type { ApiComponents } from '@/shared/api';
import type { TranslationKey } from '@/shared/i18n';

export type VerificationChecksumsStatus = ApiComponents['schemas']['VerificationChecksumsStatus'];
export const VerificationChecksumsStatus = {
  VERIFIED: 'VERIFIED',
  DISABLED_ON_SOURCE: 'DISABLED_ON_SOURCE',
} as const satisfies Record<string, VerificationChecksumsStatus>;

export const VERIFICATION_CHECKSUMS_STATUS_LABEL_KEYS: Record<
  VerificationChecksumsStatus,
  TranslationKey
> = {
  [VerificationChecksumsStatus.VERIFIED]: 'verification.runs.checksums.verified',
  [VerificationChecksumsStatus.DISABLED_ON_SOURCE]: 'verification.runs.checksums.disabledOnSource',
};
