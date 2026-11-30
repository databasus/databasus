import type { BackupStorageRemovalImpact } from '@/entities/backup-configs';

export const isStorageRemovalLossy = (impact: BackupStorageRemovalImpact | undefined): boolean =>
  impact !== undefined && (impact.backupsToDeleteCount > 0 || impact.lostWalSegmentCount > 0);
