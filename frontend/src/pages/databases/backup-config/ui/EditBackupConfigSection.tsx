import { Alert, Button, Loader, Switch } from '@mantine/core';
import { CircleAlert } from 'lucide-react';
import { type ReactNode, useEffect, useEffectEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';

import {
  type BackupConfig,
  type BackupConfigInput,
  type BackupConfigStorageInput,
  backupConfigApi,
} from '@/entities/backup-configs';
import type { Database } from '@/entities/databases';
import { storageApi } from '@/entities/storages';
import { getRemovedStorageIds } from '@/pages/databases/backup-config/model/getRemovedStorageIds';
import { readConcurrentRequests, useSessionMutation, useSessionQuery } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { translateApiError, useLocale } from '@/shared/i18n';
import { ConfirmationComponent, LoadFailure } from '@/shared/ui';

interface BackupConfigSectionDraft {
  isBackupsEnabled: boolean;
  storages: BackupConfigStorageInput[];
}

type SaveConfirmation<TDraft> =
  | { kind: 'storageRemoval'; draft: TDraft; backupsToDeleteCount: number }
  | { kind: 'storageSwitch'; draft: TDraft };

interface Props<TDraft extends BackupConfigSectionDraft> {
  database: Database;
  isPhysical: boolean;
  toDraft: (config: BackupConfig) => TDraft | undefined;
  toInput: (draft: TDraft) => BackupConfigInput;
  isChanged: (comparison: { acknowledged: TDraft; shown: TDraft }) => boolean;
  isComplete: (draft: TDraft) => boolean;
  renderFields: (draft: TDraft, onChange: (draft: TDraft) => void) => ReactNode;
  onCancel: () => void;
  onSaved: (config: BackupConfig) => void;
}

export const EditBackupConfigSection = <TDraft extends BackupConfigSectionDraft>({
  database,
  isPhysical,
  toDraft,
  toInput,
  isChanged,
  isComplete,
  renderFields,
  onCancel,
  onSaved,
}: Props<TDraft>) => {
  const updateBackupConfigMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof backupConfigApi.updateBackupConfig>) =>
      backupConfigApi.updateBackupConfig(...parameters),
  });

  const { t } = useTranslation();
  const { formatNumber } = useLocale();
  const isActive = useSessionGuard();

  const [acknowledgedDraft, setAcknowledgedDraft] = useState<TDraft>();
  const [draft, setDraft] = useState<TDraft>();
  const query = useSessionQuery({
    queryKey: ['backup-config-editor', database.workspaceId, database.id, isPhysical],
    queryFn: (signal) =>
      readConcurrentRequests(signal, async (signal) => {
        const [config, hasHistory] = await Promise.all([
          backupConfigApi.getBackupConfig(database.id, { signal }),
          isPhysical
            ? backupConfigApi
                .hasBackupHistory(database.id, isPhysical, { signal })
                .catch(() => undefined)
            : undefined,
        ]);

        return { config, hasHistory };
      }),
  });
  const hasHistory = query.data?.hasHistory;
  const completedBackupCount = query.data?.config.completedBackupCount ?? 0;
  const loadError = query.error ?? undefined;

  const isSaving = updateBackupConfigMutation.isPending;
  const [saveError, setSaveError] = useState<unknown>();
  const [isPreparingSave, setIsPreparingSave] = useState(false);
  const [confirmation, setConfirmation] = useState<SaveConfirmation<TDraft>>();

  const saveDraft = async (savedDraft: TDraft) => {
    setSaveError(undefined);

    try {
      const savedConfig = await updateBackupConfigMutation.mutateAsync([
        database.id,
        toInput(savedDraft),
      ]);
      if (!isActive()) return;

      onSaved(savedConfig);
    } catch (error) {
      if (!isActive()) return;

      setSaveError(error);
      updateBackupConfigMutation.reset();
    }
  };

  const prepareSave = async (prepare: () => Promise<void>) => {
    setSaveError(undefined);
    setIsPreparingSave(true);

    try {
      await prepare();
    } catch (error) {
      if (isActive()) setSaveError(error);
    } finally {
      if (isActive()) setIsPreparingSave(false);
    }
  };

  const confirmPhysicalStorageSwitchAndSave = (savedDraft: TDraft) => {
    const savedStorageId = acknowledgedDraft?.storages[0]?.storageId ?? null;
    const shownStorageId = savedDraft.storages[0]?.storageId;
    const isStorageSwitched = shownStorageId && shownStorageId !== savedStorageId;

    if (isStorageSwitched && (savedStorageId !== null || hasHistory !== false)) {
      setConfirmation({ kind: 'storageSwitch', draft: savedDraft });
      return;
    }

    void saveDraft(savedDraft);
  };

  // An empty list keeps every copy until storages are assigned again; that save then drops the
  // copies in every workspace storage outside the new list.
  const getDroppedStorageIds = async (savedDraft: TDraft): Promise<string[]> => {
    const keptStorageIds = savedDraft.storages.map((storage) => storage.storageId);
    const acknowledgedStorages = acknowledgedDraft?.storages ?? [];

    if (keptStorageIds.length === 0) return [];

    if (acknowledgedStorages.length > 0) {
      return getRemovedStorageIds({
        acknowledged: acknowledgedStorages,
        shown: savedDraft.storages,
      });
    }

    if (completedBackupCount === 0) return [];

    const workspaceStorages = await storageApi.listAllStorages(database.workspaceId);

    return workspaceStorages
      .map((storage) => storage.id)
      .filter((storageId) => !keptStorageIds.includes(storageId));
  };

  const confirmStorageRemovalAndSave = async (savedDraft: TDraft) => {
    const droppedStorageIds = await getDroppedStorageIds(savedDraft);
    if (!isActive()) return;

    if (droppedStorageIds.length === 0) {
      void saveDraft(savedDraft);
      return;
    }

    const backupsToDeleteCount =
      completedBackupCount > 0
        ? await backupConfigApi.getStorageRemovalImpact(database.id, droppedStorageIds)
        : 0;
    if (!isActive()) return;

    const isReassignedAfterClearing = acknowledgedDraft?.storages.length === 0;
    if (isReassignedAfterClearing && backupsToDeleteCount === 0) {
      void saveDraft(savedDraft);
      return;
    }

    setConfirmation({ kind: 'storageRemoval', draft: savedDraft, backupsToDeleteCount });
  };

  const confirmAndSaveDraft = (savedDraft: TDraft) => {
    if (isPhysical) {
      confirmPhysicalStorageSwitchAndSave(savedDraft);
      return;
    }

    void prepareSave(() => confirmStorageRemovalAndSave(savedDraft));
  };

  const buildLoadedDraft = useEffectEvent((loadedConfig: BackupConfig) => toDraft(loadedConfig));
  useEffect(() => {
    const loadedDraft = query.data ? buildLoadedDraft(query.data.config) : undefined;
    setAcknowledgedDraft(loadedDraft);
    setDraft(loadedDraft);
  }, [query.data]);

  if (loadError !== undefined) {
    return (
      <div>
        <LoadFailure error={loadError} onRetry={() => void query.refetch()} />

        <div className="mt-5 flex">
          <Button variant="outline" color="danger" onClick={onCancel}>
            {t('common.actions.cancel')}
          </Button>
        </div>
      </div>
    );
  }

  if (!draft || !acknowledgedDraft) {
    return (
      <div className="mb-5 flex items-center">
        <Loader role="status" />
      </div>
    );
  }

  const canSave = isChanged({ acknowledged: acknowledgedDraft, shown: draft }) && isComplete(draft);

  return (
    <div>
      <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
        <div className="mb-1 min-w-[150px] sm:mb-0 sm:pr-2">
          {t('backups.config.backupsEnabled')}
        </div>
        <Switch
          checked={draft.isBackupsEnabled}
          aria-label={t('backups.config.backupsEnabled')}
          onChange={(event) =>
            setDraft({ ...draft, isBackupsEnabled: event.currentTarget.checked })
          }
          size="xs"
        />
      </div>

      {renderFields(draft, setDraft)}

      {saveError !== undefined && (
        <Alert
          className="mt-5"
          color="danger"
          icon={
            <CircleAlert aria-hidden size={16} className="inline-block shrink-0 align-middle" />
          }
          title={translateApiError(saveError, t)}
        />
      )}

      <div className="mt-5 flex">
        <Button
          variant="outline"
          color="danger"
          className="mr-1"
          disabled={isSaving || isPreparingSave}
          onClick={onCancel}
        >
          {t('common.actions.cancel')}
        </Button>

        <Button
          variant="filled"
          className="mr-5 ml-1"
          onClick={() => confirmAndSaveDraft(draft)}
          loading={isSaving || isPreparingSave}
          disabled={!canSave}
          aria-busy={isSaving || isPreparingSave}
        >
          {t('common.actions.save')}
        </Button>
      </div>

      {confirmation?.kind === 'storageRemoval' && (
        <ConfirmationComponent
          onConfirm={() => {
            setConfirmation(undefined);
            void saveDraft(confirmation.draft);
          }}
          onDecline={() => setConfirmation(undefined)}
          description={
            confirmation.backupsToDeleteCount > 0
              ? t('backups.storageRemoval.backupsDeleted', {
                  count: formatNumber(confirmation.backupsToDeleteCount),
                })
              : t('backups.storageRemoval.copiesDeleted')
          }
          isDestructive
          actionText={t('backups.storageRemoval.confirm')}
          cancelText={t('common.actions.cancel')}
        />
      )}

      {confirmation?.kind === 'storageSwitch' && (
        <ConfirmationComponent
          onConfirm={() => {
            setConfirmation(undefined);
            void saveDraft(confirmation.draft);
          }}
          onDecline={() => setConfirmation(undefined)}
          description={t('backups.storageSwitch.warning')}
          isDestructive
          actionText={t('backups.storageSwitch.confirm')}
          cancelText={t('common.actions.cancel')}
        />
      )}
    </div>
  );
};
