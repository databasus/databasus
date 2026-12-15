export function getLockDaysError(days?: number) {
  if (days === undefined) return undefined;
  if (!Number.isInteger(days) || days < 1) return 'storages.lock.invalid';
  if (Date.now() + days * 86400000 > Date.UTC(9999, 11, 31, 23, 59, 59))
    return 'storages.lock.tooLong';
  return undefined;
}
