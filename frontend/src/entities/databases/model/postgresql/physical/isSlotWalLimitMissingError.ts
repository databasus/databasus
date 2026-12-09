import { ApiError } from '@/shared/api';

export const isSlotWalLimitMissingError = (error: unknown): boolean =>
  error instanceof ApiError && error.code === 'slot_wal_limit_missing';
