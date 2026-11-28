import type { Storage } from '@/entities/storages';

export interface DatabaseCardStorages {
  primaryStorage: Storage;
  otherStorageCount: number;
}
