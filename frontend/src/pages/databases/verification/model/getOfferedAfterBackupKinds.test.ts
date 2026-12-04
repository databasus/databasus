import { describe, expect, it } from 'vitest';

import { getOfferedAfterBackupKinds } from '@/pages/databases/verification/model/getOfferedAfterBackupKinds';

describe('getOfferedAfterBackupKinds', () => {
  it('offers both kinds when the database makes incrementals', () => {
    const offeredKinds = getOfferedAfterBackupKinds({
      databaseBackupType: 'FULL_INCREMENTAL',
      savedKinds: ['FULL'],
    });

    expect(offeredKinds).toEqual(['FULL', 'INCREMENTAL']);
  });

  it('offers only FULL when the database makes only fulls and no incremental is saved', () => {
    const offeredKinds = getOfferedAfterBackupKinds({
      databaseBackupType: 'FULL',
      savedKinds: ['FULL'],
    });

    expect(offeredKinds).toEqual(['FULL']);
  });

  it('keeps a saved incremental offered when the database makes only fulls', () => {
    const offeredKinds = getOfferedAfterBackupKinds({
      databaseBackupType: 'FULL',
      savedKinds: ['FULL', 'INCREMENTAL'],
    });

    expect(offeredKinds).toEqual(['FULL', 'INCREMENTAL']);
  });
});
