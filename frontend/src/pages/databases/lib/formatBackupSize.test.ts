import { describe, expect, it } from 'vitest';

import { formatBackupSize } from '@/pages/databases/lib/formatBackupSize';
import { formatNumber } from '@/shared/i18n/formatNumber';

const formatEnglishNumber = (value: number) => formatNumber(value, 'en');

describe('formatBackupSize', () => {
  it.each([
    [0, '0 MB'],
    [12.345, '12.35 MB'],
    [99.5, '99.5 MB'],
    [100.81, '101 MB'],
    [1024, '1 GB'],
    [1.5 * 1024, '1.5 GB'],
    [150.4 * 1024, '150 GB'],
  ])('formats %d MB as %s', (sizeMb, shownSize) => {
    expect(formatBackupSize(sizeMb, formatEnglishNumber)).toBe(shownSize);
  });
});
