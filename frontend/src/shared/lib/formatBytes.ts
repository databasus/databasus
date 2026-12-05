/* eslint-disable i18next/no-literal-string -- unit symbols stay English in every language, like the backup lists */
const BYTE_UNITS = ['B', 'KB', 'MB', 'GB', 'TB'] as const;

const BYTES_PER_UNIT_STEP = 1024;

// From three digits on, a fraction adds length without telling the reader anything.
const WHOLE_NUMBER_FROM = 100;

type NumberFormatter = (value: number, options?: Intl.NumberFormatOptions) => string;

// Base 1024, the way PostgreSQL and the backup lists count, so 16 MB is one WAL segment. The
// number goes through the formatter from useLocale(), so digits are grouped by the selected
// language.
export const formatBytes = (bytes: number, formatNumber: NumberFormatter): string => {
  let unitIndex = 0;
  let unitValue = Math.abs(bytes);

  while (unitValue >= BYTES_PER_UNIT_STEP && unitIndex < BYTE_UNITS.length - 1) {
    unitValue /= BYTES_PER_UNIT_STEP;
    unitIndex++;
  }

  const signedValue = bytes < 0 ? -unitValue : unitValue;

  const fractionDigits = unitValue >= WHOLE_NUMBER_FROM ? 0 : 1;

  return `${formatNumber(signedValue, { maximumFractionDigits: fractionDigits })} ${BYTE_UNITS[unitIndex]}`;
};
