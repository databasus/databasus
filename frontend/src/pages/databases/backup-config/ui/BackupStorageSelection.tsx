import { ActionIcon } from '@mantine/core';
import { ArrowDown, ArrowUp, X } from 'lucide-react';
import { useEffect, useEffectEvent, useId, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { type Storage, getStorageLogoFromType, storageApi } from '@/entities/storages';
import { EditStorageComponent } from '@/features/edit-storage';
import { useSessionGuard } from '@/shared/auth';
import { useLatestRef, useResourceCollection } from '@/shared/hooks';
import { ResourcePicker, Dialog, LoadFailure } from '@/shared/ui';

interface Props {
  workspaceId: string;
  storageIds: string[];
  canListSeveral: boolean;
  canClear: boolean;
  onChange: (storageIds: string[]) => void;
}

const moveStorage = (storageIds: string[], from: number, to: number): string[] => {
  const reordered = [...storageIds];
  const [moved] = reordered.splice(from, 1);
  reordered.splice(to, 0, moved);

  return reordered;
};

export function BackupStorageSelection({
  workspaceId,
  storageIds,
  canListSeveral,
  canClear,
  onChange,
}: Props) {
  const collection = useResourceCollection<Storage>({
    queryKey: ['storages', workspaceId],
    read: async (signal) => {
      const choices = await storageApi.listAllStorages(workspaceId, { signal });
      const acknowledged = acknowledgedStorages.current;

      return [
        ...choices.filter((storage) => !acknowledged.some((item) => item.id === storage.id)),
        ...acknowledged,
      ];
    },
    onError: () => {},
  });
  const storages = collection.items;
  const isLoading = collection.isLoading;
  const error = collection.loadError;
  const load = collection.reload;
  const [isCreating, setIsCreating] = useState(false);
  const [isDropdownOpen, setIsDropdownOpen] = useState(false);

  const createStorage = () => {
    setIsDropdownOpen(false);
    storageSelectRef.current?.focus();
    setIsCreating(true);
  };

  const acceptStorage = (storage: Storage) => {
    if (!isCurrent() || currentWorkspace.current !== storage.workspaceId) return;

    acknowledgedStorages.current = [
      ...acknowledgedStorages.current.filter((item) => item.id !== storage.id),
      storage,
    ];
    collection.accept(storage);
    void load();
  };

  const { t } = useTranslation();
  const controlId = useId();
  const isCurrent = useSessionGuard();
  const acknowledgedStorages = useRef<Storage[]>([]);
  const storageSelectRef = useRef<HTMLButtonElement | HTMLInputElement>(null);
  const currentWorkspace = useLatestRef(workspaceId);

  useEffect(() => {
    acknowledgedStorages.current = [];
    setIsCreating(false);
    setIsDropdownOpen(false);
  }, [workspaceId]);

  const returnFocusToSelect = useEffectEvent(() => {
    storageSelectRef.current?.focus();
  });

  useEffect(() => {
    if (!isCreating) return;

    return () => {
      returnFocusToSelect();
    };
  }, [isCreating]);

  const chooseStorage = (storageId: string) => {
    if (!canListSeveral) {
      onChange([storageId]);
      return;
    }

    if (!storageIds.includes(storageId)) onChange([...storageIds, storageId]);
  };

  const getStorageName = (storageId: string) =>
    storages.find((storage) => storage.id === storageId)?.name ??
    (isLoading ? '' : t('backups.config.unknownStorage'));

  const selectedStorage = canListSeveral
    ? undefined
    : storages.find((storage) => storage.id === storageIds[0]);
  const canRemoveStorage = canClear || storageIds.length > 1;

  return (
    <div className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
      {error !== undefined && (
        <LoadFailure className="w-full" error={error} onRetry={() => void load()} />
      )}
      {canListSeveral && storageIds.length > 0 && (
        <ol aria-label={t('backups.config.storageList')} className="w-full space-y-1">
          {storageIds.map((storageId, index) => {
            const storage = storages.find((item) => item.id === storageId);
            const storageName = getStorageName(storageId);

            return (
              <li
                key={storageId}
                className="flex max-w-[360px] min-w-0 items-center gap-2 rounded-md border border-border px-2 py-1"
              >
                {storage && (
                  <img
                    src={getStorageLogoFromType(storage.settings.type)}
                    alt=""
                    className="h-4 w-4 shrink-0"
                  />
                )}
                <span className="min-w-0 flex-1 wrap-anywhere">{storageName}</span>
                {index === 0 && (
                  <span className="shrink-0 rounded bg-raised px-1.5 text-xs text-muted">
                    {t('backups.config.primaryStorage')}
                  </span>
                )}
                <ActionIcon
                  size="xs"
                  variant="subtle"
                  disabled={index === 0}
                  aria-label={t('backups.config.moveStorageUp', { storage: storageName })}
                  onClick={() => onChange(moveStorage(storageIds, index, index - 1))}
                >
                  <ArrowUp aria-hidden size={12} />
                </ActionIcon>
                <ActionIcon
                  size="xs"
                  variant="subtle"
                  disabled={index === storageIds.length - 1}
                  aria-label={t('backups.config.moveStorageDown', { storage: storageName })}
                  onClick={() => onChange(moveStorage(storageIds, index, index + 1))}
                >
                  <ArrowDown aria-hidden size={12} />
                </ActionIcon>
                {canRemoveStorage && (
                  <ActionIcon
                    size="xs"
                    variant="subtle"
                    aria-label={t('backups.config.removeStorage', { storage: storageName })}
                    onClick={() => onChange(storageIds.filter((item) => item !== storageId))}
                  >
                    <X aria-hidden size={12} />
                  </ActionIcon>
                )}
              </li>
            );
          })}
        </ol>
      )}
      <ResourcePicker
        targetRef={storageSelectRef}
        id={controlId}
        label={canListSeveral ? t('backups.config.addStorage') : t('backups.config.storage')}
        data={storages
          .filter((storage) => !canListSeveral || !storageIds.includes(storage.id))
          .map((storage) => ({ value: storage.id, label: storage.name }))}
        selectedValues={canListSeveral ? [] : storageIds.slice(0, 1)}
        onSelect={chooseStorage}
        isLoading={isLoading}
        className="max-w-[200px] flex-1"
        isOpen={isDropdownOpen}
        onOpenChange={setIsDropdownOpen}
        placeholder={
          canListSeveral ? t('backups.config.addStorage') : t('backups.config.selectStorage')
        }
        createLabel={t('backups.config.createNewStorage')}
        onCreate={createStorage}
      />
      {!canListSeveral && canClear && storageIds.length > 0 && (
        <ActionIcon size="xs" aria-label={t('common.actions.clear')} onClick={() => onChange([])}>
          <X aria-hidden size={12} />
        </ActionIcon>
      )}
      {selectedStorage && (
        <img
          src={getStorageLogoFromType(selectedStorage.settings.type)}
          alt=""
          className="h-4 w-4"
        />
      )}
      {isCreating && (
        <Dialog
          title={t('backups.config.addStorageTitle')}
          opened
          closeOnClickOutside={false}
          onClose={() => setIsCreating(false)}
        >
          <p className="my-3 text-muted">{t('backups.config.storageDescription')}</p>
          <EditStorageComponent
            key={workspaceId}
            workspaceId={workspaceId}
            isShowName
            isShowClose={false}
            onClose={() => setIsCreating(false)}
            onPersisted={acceptStorage}
            onChanged={(storage) => {
              if (!isCurrent() || currentWorkspace.current !== storage.workspaceId) return;

              chooseStorage(storage.id);
              setIsCreating(false);
            }}
          />
        </Dialog>
      )}
    </div>
  );
}
