import { describe, expect, it } from 'vitest';

import { getBackupCopyMarks } from '@/pages/databases/model/getBackupCopyMarks';

describe('getBackupCopyMarks', () => {
  it('orders the marks by the storage list rather than by the copies', () => {
    const marks = getBackupCopyMarks(
      [
        { storageId: 'cold', status: 'FAILING' },
        { storageId: 'archive', status: 'STORED' },
        { storageId: 'offsite', status: 'PENDING' },
      ],
      ['archive', 'offsite', 'cold'],
    );

    expect(marks).toEqual([
      { storageId: 'archive', status: 'STORED' },
      { storageId: 'offsite', status: 'PENDING' },
      { storageId: 'cold', status: 'FAILING' },
    ]);
  });

  it('leaves out a copy in a storage outside the list', () => {
    const marks = getBackupCopyMarks(
      [
        { storageId: 'archive', status: 'STORED' },
        { storageId: 'removed', status: 'STORED' },
        { storageId: 'offsite', status: 'STORED' },
      ],
      ['archive', 'offsite'],
    );

    expect(marks.map((mark) => mark.storageId)).toEqual(['archive', 'offsite']);
  });

  it('gives no marks with a list of one storage', () => {
    const marks = getBackupCopyMarks([{ storageId: 'archive', status: 'STORED' }], ['archive']);

    expect(marks).toEqual([]);
  });
});
