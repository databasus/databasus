import { describe, expect, it } from 'vitest';

import { isWalRangeVerification } from '@/pages/databases/verification/model/isWalRangeVerification';
import type { Verification } from '@/pages/databases/verification/model/verificationContract';

const buildVerification = (change: Partial<Verification>): Verification => ({
  id: 'verification-id',
  databaseId: 'database-id',
  method: 'PHYSICAL',
  backupId: null,
  trigger: 'MANUAL',
  status: 'PENDING',
  attemptCount: 1,
  createdAt: '2026-10-27T10:00:00Z',
  ...change,
});

describe('isWalRangeVerification', () => {
  it('names a manual physical verification without a backup a WAL range verification', () => {
    expect(isWalRangeVerification(buildVerification({}))).toBe(true);
  });

  it('does not name a manual physical verification of a backup a WAL range verification', () => {
    expect(isWalRangeVerification(buildVerification({ backupId: 'backup-id' }))).toBe(false);
  });

  it('does not name a scheduled physical verification of the latest moment a WAL range verification', () => {
    expect(isWalRangeVerification(buildVerification({ trigger: 'SCHEDULED' }))).toBe(false);
  });

  it('does not name a logical verification a WAL range verification', () => {
    expect(
      isWalRangeVerification(buildVerification({ method: 'LOGICAL', backupId: 'backup-id' })),
    ).toBe(false);
  });
});
