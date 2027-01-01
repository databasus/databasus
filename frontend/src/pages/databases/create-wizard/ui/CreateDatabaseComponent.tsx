import { Alert, Button, Divider } from '@mantine/core';
import { CircleAlert } from 'lucide-react';
import { type ReactNode, useEffect, useEffectEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { type LogicalBackupConfigInput, backupConfigApi } from '@/entities/backup-configs';
import {
  type Database,
  type DatabaseCreateDraft,
  DatabaseType,
  type ManagedPostgresqlProvider,
  type PhysicalDatabaseBackupType,
  applyLimitedUserCredentials,
  changeDatabaseCreateDraftType,
  createDefaultDatabaseSettings,
  databaseApi,
  isPostgresType,
} from '@/entities/databases';
import { useIsDesktop } from '@/entities/users';
import { DatabaseConnectionForm } from '@/features/database-connection';
import type { PhysicalBackupConfigDraft } from '@/pages/databases/backup-config/model/PhysicalBackupConfigDraft';
import { toPhysicalBackupConfigInputFromDraft } from '@/pages/databases/backup-config/model/toPhysicalBackupConfigInputFromDraft';
import { CreateLogicalBackupConfigStep } from '@/pages/databases/backup-config/ui/CreateLogicalBackupConfigStep';
import { CreatePhysicalBackupConfigStep } from '@/pages/databases/backup-config/ui/CreatePhysicalBackupConfigStep';
import { startFirstBackup } from '@/pages/databases/create-wizard/model/startFirstBackup';
import { ChoosePostgresBackupTypeComponent } from '@/pages/databases/create-wizard/ui/ChoosePostgresBackupTypeComponent';
import { CreateDatabaseNotifiersStep } from '@/pages/databases/create-wizard/ui/CreateDatabaseNotifiersStep';
import { hasSameNotifierIds } from '@/pages/databases/settings/model/hasSameNotifierIds';
import { CreateLimitedUserComponent } from '@/pages/databases/settings/ui/CreateLimitedUserComponent';
import { EditDatabaseBaseInfoComponent } from '@/pages/databases/settings/ui/EditDatabaseBaseInfoComponent';
import { useSessionMutation } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { translateApiError } from '@/shared/i18n';
import { useFeedback } from '@/shared/lib/feedback';
import { CopyableCommand } from '@/shared/ui';

interface Props {
  workspaceId: string;
  onCreated: (database: Database) => void;
  onClose: () => void;
  onConnectionErrorChange?: (hasConnectionError: boolean) => void;
  onWideStepChange?: (isWideStep: boolean) => void;
}

const createInitialDraft = (workspaceId: string): DatabaseCreateDraft => ({
  scenario: 'create',
  workspaceId,
  name: '',
  notifierIds: [],
  settings: createDefaultDatabaseSettings(DatabaseType.POSTGRES_LOGICAL),
  hasUserChosenSslMode: false,
});

const getPhysicalBackupType = (
  draft: DatabaseCreateDraft,
): PhysicalDatabaseBackupType | undefined =>
  draft.settings.type === DatabaseType.POSTGRES_PHYSICAL ? draft.settings.backupType : undefined;

const withStepSpacing = (content: ReactNode) => <div className="py-5">{content}</div>;

export const CreateDatabaseComponent = ({
  workspaceId,
  onCreated,
  onClose,
  onConnectionErrorChange,
  onWideStepChange,
}: Props) => {
  const firstBackupMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof startFirstBackup>) =>
      startFirstBackup(...parameters),
  });
  const createDatabaseMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof databaseApi.createDatabase>) =>
      databaseApi.createDatabase(...parameters),
  });
  const updateDatabaseMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof databaseApi.updateDatabase>) =>
      databaseApi.updateDatabase(...parameters),
  });
  const updateBackupConfigMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof backupConfigApi.updateBackupConfig>) =>
      backupConfigApi.updateBackupConfig(...parameters),
  });

  const { t } = useTranslation();
  const notify = useFeedback();
  const isDesktop = useIsDesktop();
  const [isCompleting, setIsCompleting] = useState(false);
  const [createdDatabase, setCreatedDatabase] = useState<Database>();
  const [isBackupConfigAcknowledged, setIsBackupConfigAcknowledged] = useState(false);
  const [completionError, setCompletionError] = useState<unknown>();
  const [backupConfig, setBackupConfig] = useState<LogicalBackupConfigInput | undefined>();
  const [physicalBackupDraft, setPhysicalBackupDraft] = useState<
    PhysicalBackupConfigDraft | undefined
  >();
  const [acceptedPhysicalBackupType, setAcceptedPhysicalBackupType] = useState<
    PhysicalDatabaseBackupType | undefined
  >();
  const [draft, setDraft] = useState(() => createInitialDraft(workspaceId));
  const [managedPostgresqlProvider, setManagedPostgresqlProvider] = useState<
    ManagedPostgresqlProvider | undefined
  >();

  const [step, setStep] = useState<
    | 'base-info'
    | 'postgres-backup-type'
    | 'db-settings'
    | 'create-limited-user'
    | 'backup-config'
    | 'notifiers'
  >('base-info');

  // Settings and a backup configuration belong to one database type, so only a type that differs
  // when the user continues starts them over.
  const acceptDatabaseType = (type: DatabaseType) => {
    if (type === draft.settings.type) return draft;

    setBackupConfig(undefined);
    setPhysicalBackupDraft(undefined);

    return changeDatabaseCreateDraftType(draft, type);
  };

  // A physical backup configuration holds schedules and retention of one backup type, so only a type
  // that differs when the user continues starts it over.
  const resetPhysicalBackupConfigIfTypeChanged = () => {
    if (getPhysicalBackupType(draft) !== acceptedPhysicalBackupType) {
      setPhysicalBackupDraft(undefined);
    }
  };

  const acceptPhysicalBackupDraft = (acceptedDraft: PhysicalBackupConfigDraft) => {
    setPhysicalBackupDraft(acceptedDraft);
    setAcceptedPhysicalBackupType(getPhysicalBackupType(draft));
  };

  // Every step records its result before the next one starts, so a retry repeats only unfinished
  // work. A closed wizard starts no later step and reports nothing.
  const completeWizard = async (completedDraft: DatabaseCreateDraft) => {
    const backupConfigToSave = isPhysical
      ? physicalBackupDraft && toPhysicalBackupConfigInputFromDraft(physicalBackupDraft)
      : backupConfig;
    if (!backupConfigToSave) return;

    setIsCompleting(true);
    setCompletionError(undefined);

    let database = createdDatabase;

    try {
      if (!database) {
        database = await createDatabaseMutation.mutateAsync([completedDraft]);
        if (!isCurrent()) return;

        setCreatedDatabase(database);
        onCreated(database);
      }

      if (
        !hasSameNotifierIds({
          acknowledgedIds: database.notifierIds,
          shownIds: completedDraft.notifierIds,
        })
      ) {
        database = await updateDatabaseMutation.mutateAsync([
          database.id,
          {
            ...database,
            notifierIds: completedDraft.notifierIds,
          },
        ]);
        if (!isCurrent()) return;

        setCreatedDatabase(database);
      }

      if (!isBackupConfigAcknowledged) {
        await updateBackupConfigMutation.mutateAsync([database.id, backupConfigToSave]);
        if (!isCurrent()) return;

        setIsBackupConfigAcknowledged(true);
      }

      await firstBackupMutation.mutateAsync([database.id, backupConfigToSave]);
      if (!isCurrent()) return;

      onClose();
    } catch (error) {
      if (!isCurrent()) return;

      if (database) setCompletionError(error);
      else notify({ kind: 'error', title: translateApiError(error, t) });
    }

    setIsCompleting(false);
  };

  const isCurrent = useSessionGuard();

  // The read-only user step explains its choice in long sentences and puts three buttons in one
  // row, which the narrow wizard width cannot hold.
  const reportWideStep = useEffectEvent((isWideStep: boolean) => {
    onWideStepChange?.(isWideStep);
  });

  useEffect(() => {
    reportWideStep(step === 'create-limited-user');
  }, [step]);

  const physicalBackupType = getPhysicalBackupType(draft);
  const isPhysical = physicalBackupType !== undefined;
  const canChooseBackupType = (type: DatabaseType, provider?: ManagedPostgresqlProvider) =>
    !isDesktop && !provider && isPostgresType(type);

  const completionAlert = completionError !== undefined && (
    <Alert
      className="mb-5"
      color="danger"
      icon={<CircleAlert aria-hidden size={16} className="inline-block shrink-0 align-middle" />}
      title={t('databases.create.createdButNotFinished', {
        reason: translateApiError(completionError, t),
      })}
    />
  );

  if (step === 'base-info') {
    const origin = window.location.origin;

    return (
      <div className="pt-2">
        <EditDatabaseBaseInfoComponent
          name={draft.name}
          type={draft.settings.type}
          managedProvider={managedPostgresqlProvider}
          continueButtonText={t('common.actions.continue')}
          onContinue={(name, type, managedProvider) => {
            setDraft({ ...acceptDatabaseType(type), name });
            setManagedPostgresqlProvider(managedProvider);
            setStep(
              canChooseBackupType(type, managedProvider) ? 'postgres-backup-type' : 'db-settings',
            );
          }}
        />
        <Divider
          mt="md"
          mb="sm"
          label={
            <span className="min-w-0 text-center text-sm text-balance whitespace-normal">
              {t('databases.create.orSetUpWithAi')}
            </span>
          }
        />
        <CopyableCommand
          // eslint-disable-next-line i18next/no-literal-string -- Fixed English prompt for the agent.
          text={`Please add my database to Databasus at ${origin}.\n\nRead /SKILL.MD first. Ask me for database credentials or access.`}
        />
      </div>
    );
  }

  if (step === 'postgres-backup-type') {
    return withStepSpacing(
      <ChoosePostgresBackupTypeComponent
        type={draft.settings.type}
        continueButtonText={t('common.actions.continue')}
        onBack={() => setStep('base-info')}
        onSelected={(type) => {
          setDraft(acceptDatabaseType(type));
          setStep('db-settings');
        }}
      />,
    );
  }

  if (step === 'db-settings') {
    return withStepSpacing(
      <DatabaseConnectionForm
        draft={draft}
        onDraftChange={setDraft}
        managedPostgresqlProvider={managedPostgresqlProvider}
        submitLabel={t('common.actions.continue')}
        secondaryActions={
          <Button
            className="mr-auto !h-auto min-h-8 max-w-full !whitespace-normal"
            variant="outline"
            onClick={() =>
              setStep(
                canChooseBackupType(draft.settings.type, managedPostgresqlProvider)
                  ? 'postgres-backup-type'
                  : 'base-info',
              )
            }
          >
            {t('common.actions.back')}
          </Button>
        }
        onConnectionErrorChange={onConnectionErrorChange}
        onSubmit={() => {
          resetPhysicalBackupConfigIfTypeChanged();
          setStep('create-limited-user');
        }}
      />,
    );
  }

  if (step === 'create-limited-user') {
    return withStepSpacing(
      <CreateLimitedUserComponent
        draft={draft}
        onLimitedUserCreated={(limitedUser) => {
          setDraft({
            ...draft,
            settings: applyLimitedUserCredentials(draft.settings, limitedUser),
          });
          setStep('backup-config');
        }}
        onGoBack={() => setStep('db-settings')}
        onSkipped={() => setStep('backup-config')}
        onLimitedUserNotSuggested={() => setStep('backup-config')}
      />,
    );
  }

  if (step === 'backup-config') {
    return withStepSpacing(
      <>
        {completionAlert}

        {physicalBackupType ? (
          <CreatePhysicalBackupConfigStep
            workspaceId={draft.workspaceId}
            backupType={physicalBackupType}
            initialDraft={physicalBackupDraft}
            onBack={
              createdDatabase
                ? undefined
                : (physicalDraft) => {
                    acceptPhysicalBackupDraft(physicalDraft);
                    setStep('db-settings');
                  }
            }
            onContinue={(physicalDraft) => {
              acceptPhysicalBackupDraft(physicalDraft);
              setStep('notifiers');
            }}
          />
        ) : (
          <CreateLogicalBackupConfigStep
            workspaceId={draft.workspaceId}
            initialConfig={backupConfig}
            onBack={
              createdDatabase
                ? undefined
                : (config) => {
                    setBackupConfig(config);
                    setStep('db-settings');
                  }
            }
            onContinue={(config) => {
              setBackupConfig(config);
              setStep('notifiers');
            }}
          />
        )}
      </>,
    );
  }

  if (step === 'notifiers') {
    if (isCompleting) {
      return withStepSpacing(
        <div>
          {t(createdDatabase ? 'databases.create.finishing' : 'databases.create.creating')}
        </div>,
      );
    }

    return withStepSpacing(
      <>
        {completionAlert}

        <CreateDatabaseNotifiersStep
          workspaceId={workspaceId}
          initialNotifierIds={draft.notifierIds}
          onBack={
            isBackupConfigAcknowledged
              ? undefined
              : (notifierIds) => {
                  setDraft({ ...draft, notifierIds });
                  setStep('backup-config');
                }
          }
          onContinue={(notifierIds) => {
            if (isCompleting) return;

            const completedDraft = { ...draft, notifierIds };
            setDraft(completedDraft);
            void completeWizard(completedDraft);
          }}
        />
      </>,
    );
  }
};
