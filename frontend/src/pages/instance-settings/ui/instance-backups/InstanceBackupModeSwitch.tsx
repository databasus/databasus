import { Button, Switch } from '@mantine/core';
import { Pencil } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { type InstanceBackupSettings, instanceBackupApi } from '@/entities/instance-backups';
import { useSessionMutation } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { translateApiError } from '@/shared/i18n';
import { useFeedback } from '@/shared/lib/feedback';

interface Props {
  settings: InstanceBackupSettings;
  hasDestinations: boolean;
  onSaved: (settings: InstanceBackupSettings) => Promise<void>;
  onChooseStorages: () => void;
  onEdit: () => void;
}

export function InstanceBackupModeSwitch({
  settings,
  hasDestinations,
  onSaved,
  onChooseStorages,
  onEdit,
}: Props) {
  const { t, i18n } = useTranslation();
  const notify = useFeedback();
  const isCurrent = useSessionGuard();
  const updateSettingsMutation = useSessionMutation({
    mutationFn: (changed: InstanceBackupSettings) => instanceBackupApi.updateSettings(changed),
  });
  const isSaving = updateSettingsMutation.isPending;

  const changeMode = async (shouldBackUpEveryStorage: boolean) => {
    if (isSaving) return;

    // Leaving every-storage mode with no storage chosen by hand would stop the backups in one click,
    // so the owner chooses the storages in the form first.
    if (!shouldBackUpEveryStorage && settings.selectedStorageIds.length === 0) {
      onChooseStorages();
      return;
    }

    try {
      const saved = await updateSettingsMutation.mutateAsync({
        ...settings,
        shouldBackUpEveryStorage,
      });
      if (!isCurrent()) return;

      notify({ kind: 'success', title: i18n.t('instanceBackups.settings.saved') });
      await onSaved(saved);
    } catch (error: unknown) {
      if (isCurrent()) notify({ kind: 'error', title: translateApiError(error, i18n.t) });
    } finally {
      if (isCurrent()) updateSettingsMutation.reset();
    }
  };

  return (
    <div className="mt-6">
      <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
        <Switch
          size="sm"
          label={t('instanceBackups.destinations.everyStorage')}
          checked={settings.shouldBackUpEveryStorage}
          disabled={isSaving}
          aria-busy={isSaving}
          onChange={(event) => void changeMode(event.currentTarget.checked)}
        />
        <Button
          size="xs"
          variant="subtle"
          leftSection={<Pencil aria-hidden size={14} />}
          onClick={onEdit}
        >
          {t('common.actions.edit')}
        </Button>
      </div>

      {settings.shouldBackUpEveryStorage && !hasDestinations && (
        <p className="mt-1 text-muted">{t('instanceBackups.destinations.none')}</p>
      )}
    </div>
  );
}
