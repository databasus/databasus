import { PhysicalDatabaseBackupType } from '@/entities/databases';
import { AfterBackupKind } from '@/pages/databases/verification/model/AfterBackupKind';

interface OfferedAfterBackupKindsSource {
  databaseBackupType: PhysicalDatabaseBackupType;
  savedKinds: AfterBackupKind[];
}

// A saved INCREMENTAL stays offered after the database stops making incrementals, so the member can
// still remove it.
export const getOfferedAfterBackupKinds = ({
  databaseBackupType,
  savedKinds,
}: OfferedAfterBackupKindsSource): AfterBackupKind[] => {
  const isIncrementalOffered =
    databaseBackupType !== PhysicalDatabaseBackupType.FULL ||
    savedKinds.includes(AfterBackupKind.INCREMENTAL);

  return isIncrementalOffered
    ? [AfterBackupKind.FULL, AfterBackupKind.INCREMENTAL]
    : [AfterBackupKind.FULL];
};
