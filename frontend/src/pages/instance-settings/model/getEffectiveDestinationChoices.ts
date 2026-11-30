import type {
  InstanceBackupDestinationChoice,
  InstanceBackupSettings,
} from '@/entities/instance-backups';

export const getEffectiveDestinationChoices = (
  settings: InstanceBackupSettings,
  choices: InstanceBackupDestinationChoice[],
): InstanceBackupDestinationChoice[] =>
  choices.filter((choice) =>
    settings.shouldBackUpEveryStorage
      ? !settings.excludedStorageIds.includes(choice.storageId)
      : settings.selectedStorageIds.includes(choice.storageId),
  );
