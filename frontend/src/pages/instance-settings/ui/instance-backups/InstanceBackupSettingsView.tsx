import { useId } from 'react';
import { useTranslation } from 'react-i18next';

import type { InstanceBackupDestinationHealth } from '@/entities/instance-backups';
import { InstanceBackupDestinationList } from '@/pages/instance-settings/ui/instance-backups/InstanceBackupDestinationList';

interface Props {
  selectedStorageIds: string[];
  destinationHealth: InstanceBackupDestinationHealth[];
}

export function InstanceBackupSettingsView({ selectedStorageIds, destinationHealth }: Props) {
  const { t } = useTranslation();
  const headingId = useId();

  return (
    <section className="mt-6" aria-labelledby={headingId}>
      <h3 id={headingId} className="text-base font-medium">
        {t('instanceBackups.settings.storages')}
      </h3>

      <InstanceBackupDestinationList
        storageIds={selectedStorageIds}
        choices={[]}
        destinationHealth={destinationHealth}
      />
    </section>
  );
}
