const MB_IN_GB = 1024;

// From three digits on, a fraction adds length without telling the reader anything.
const WHOLE_NUMBER_FROM = 100;

const roundForDisplay = (value: number) =>
  Number(value.toFixed(value >= WHOLE_NUMBER_FROM ? 0 : 2));

export const formatBackupSize = (
  sizeMb: number,
  formatNumber: (value: number) => string,
): string => {
  if (sizeMb >= MB_IN_GB) {
    return `${formatNumber(roundForDisplay(sizeMb / MB_IN_GB))} GB`;
  }

  return `${formatNumber(roundForDisplay(sizeMb))} MB`;
};
