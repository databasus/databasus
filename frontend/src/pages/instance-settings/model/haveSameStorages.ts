// The order of storages in a list means nothing, so only membership counts.
export const haveSameStorages = (first: string[], second: string[]): boolean =>
  first.length === second.length && first.every((storageId) => second.includes(storageId));
