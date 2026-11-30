import { type PhysicalBackupListItem } from '@/pages/databases/physical-backups/model/PhysicalBackupListItem';
import { PhysicalBackupStatus } from '@/pages/databases/physical-backups/model/PhysicalBackupStatus';
import { PhysicalBackupType } from '@/pages/databases/physical-backups/model/PhysicalBackupType';

// A running backup already writes a copy into the primary storage, but only a completed backup
// and a WAL range have copies worth marking.
export const getMarkedPhysicalBackupCopies = (
  backup: PhysicalBackupListItem,
): PhysicalBackupListItem['copies'] =>
  backup.type === PhysicalBackupType.WAL || backup.status === PhysicalBackupStatus.COMPLETED
    ? backup.copies
    : [];
