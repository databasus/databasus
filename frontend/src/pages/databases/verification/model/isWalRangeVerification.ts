import type { Verification } from '@/pages/databases/verification/model/verificationContract';
import { VerificationMethod } from '@/pages/databases/verification/model/VerificationMethod';
import { VerificationTrigger } from '@/pages/databases/verification/model/VerificationTrigger';

// A manual physical verification names either a backup or a WAL range, and only the backup is kept.
export const isWalRangeVerification = (verification: Verification): boolean =>
  verification.method === VerificationMethod.PHYSICAL &&
  verification.trigger === VerificationTrigger.MANUAL &&
  verification.backupId === null;
