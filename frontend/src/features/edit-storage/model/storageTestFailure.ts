import type { StorageSettings, StorageTestResult } from '@/entities/storages';

export type StorageTestFailure =
  | { kind: 'lock'; days: number; diagnostic?: string }
  | {
      kind: 'multipart';
      stage: NonNullable<StorageTestResult['multipartStage']>;
      diagnostic: string;
    }
  | { kind: 'connection'; diagnostic: string };

export const getStorageTestFailure = (
  result: StorageTestResult,
  settings: StorageSettings,
): StorageTestFailure => {
  if (result.failureCode && 'objectLockDays' in settings && settings.objectLockDays)
    return {
      kind: 'lock',
      days: settings.objectLockDays,
      diagnostic: result.multipartStage ? result.error : undefined,
    };
  const diagnostic = result.error ?? '';
  if (result.multipartStage) return { kind: 'multipart', stage: result.multipartStage, diagnostic };
  return { kind: 'connection', diagnostic };
};
