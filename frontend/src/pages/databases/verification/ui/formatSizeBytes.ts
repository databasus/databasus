import type { LocaleContextValue } from '@/shared/i18n';

export const formatSizeBytes = (
  sizeBytes: number | undefined,
  formatNumber: LocaleContextValue['formatNumber'],
) => {
  if (sizeBytes === undefined || sizeBytes === null || sizeBytes <= 0) {
    return '-';
  }

  const sizeMb = sizeBytes / (1024 * 1024);

  if (sizeMb >= 1024) {
    return `${formatNumber(Number((sizeMb / 1024).toFixed(2)))} GB`;
  }

  return `${formatNumber(Number(sizeMb.toFixed(2)))} MB`;
};
