import { Alert, Button } from '@mantine/core';
import { CircleAlert } from 'lucide-react';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import {
  ConnectionErrorCode,
  type DatabaseConnectionDraft,
  type DatabaseCreateDraft,
  type DatabaseEditDraft,
  type DatabaseSettings,
  type DatabaseSettingsTarget,
  DatabaseType,
  type ManagedPostgresqlProvider,
  type RestoreTargetDraft,
  isSlotWalLimitMissingError,
  isSshServerSettings,
  toDatabaseSettingsTarget,
} from '@/entities/databases';
import type { PostgresqlRestoreOptions } from '@/entities/restores';
import { getUnreadableExclusionPatterns } from '@/features/database-connection/lib/getUnreadableExclusionPatterns';
import { isConnectionAddressChanged } from '@/features/database-connection/lib/isConnectionAddressChanged';
import { isConnectionDraftFilled } from '@/features/database-connection/lib/isConnectionDraftFilled';
import {
  type DatabaseConnectionTestOutcome,
  useDatabaseConnectionTest,
} from '@/features/database-connection/model/useDatabaseConnectionTest';
import { useFileScan } from '@/features/database-connection/model/useFileScan';
import { ConnectionTestFeedback } from '@/features/database-connection/ui/ConnectionTestFeedback';
import { EditFilesConnectionComponent } from '@/features/database-connection/ui/EditFilesConnectionComponent';
import { EditMongodbConnectionComponent } from '@/features/database-connection/ui/EditMongodbConnectionComponent';
import { EditMySqlCompatibleConnectionComponent } from '@/features/database-connection/ui/EditMySqlCompatibleConnectionComponent';
import { EditPostgresqlLogicalConnectionComponent } from '@/features/database-connection/ui/EditPostgresqlLogicalConnectionComponent';
import { EditPostgresqlPhysicalConnectionComponent } from '@/features/database-connection/ui/EditPostgresqlPhysicalConnectionComponent';
import { EditSqliteConnectionComponent } from '@/features/database-connection/ui/EditSqliteConnectionComponent';
import { FileScanPanel } from '@/features/database-connection/ui/FileScanPanel';
import { MissingSlotWalLimitNotice } from '@/features/database-connection/ui/MissingSlotWalLimitNotice';
import { SlotWalLimitDialog } from '@/features/database-connection/ui/SlotWalLimitDialog';
import { useSessionGuard } from '@/shared/auth';
import { translateApiError } from '@/shared/i18n';
import { useFeedback } from '@/shared/lib/feedback';

interface CommonProps<Draft extends DatabaseConnectionDraft> {
  draft: Draft;
  onDraftChange: (draft: Draft) => void;
  onSubmit: (draft: Draft) => Promise<void> | void;
  submitLabel: string;
  secondaryActions?: ReactNode;
  onConnectionErrorChange?: (hasConnectionError: boolean) => void;
  managedPostgresqlProvider?: ManagedPostgresqlProvider;
}

interface RestoreOptionsProps {
  restoreOptions: PostgresqlRestoreOptions;
  onRestoreOptionsChange: (restoreOptions: PostgresqlRestoreOptions) => void;
}

type Props =
  | CommonProps<DatabaseCreateDraft>
  | CommonProps<DatabaseEditDraft>
  | (CommonProps<RestoreTargetDraft> & RestoreOptionsProps);

const getSavedClientCertificate = (savedSettings: DatabaseSettings | undefined) =>
  savedSettings?.type === DatabaseType.POSTGRES_LOGICAL ||
  savedSettings?.type === DatabaseType.POSTGRES_PHYSICAL
    ? savedSettings.sslClientCert
    : undefined;

const isSlotWalLimitTestFailure = (outcome: DatabaseConnectionTestOutcome) =>
  outcome.kind === 'failed' &&
  outcome.failure.kind === 'result' &&
  outcome.failure.result.reason === ConnectionErrorCode.NoSlotWalLimit;

// The user the PostgreSQL steps of a classified failure name in their commands.
const getConnectionUsername = (settings: DatabaseSettings): string =>
  isSshServerSettings(settings) ? settings.sshConnection.username : settings.username;

export const DatabaseConnectionForm = (props: Props) => {
  const { draft, submitLabel, secondaryActions, onConnectionErrorChange } = props;

  const { t } = useTranslation();
  const notify = useFeedback({ scope: 'screen' });
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [submitFailure, setSubmitFailure] = useState<unknown>();
  const [isSlotWalLimitDialogOpen, setIsSlotWalLimitDialogOpen] = useState(false);

  // The props pair each draft type with callbacks of the same type, and the editors keep the type
  // of the settings they receive, so a changed draft always matches the callback.
  const reportDraft = (changedDraft: DatabaseConnectionDraft) =>
    (props.onDraftChange as (changedDraft: DatabaseConnectionDraft) => void)(changedDraft);

  const fileScan = useFileScan();

  const connectionTest = useDatabaseConnectionTest<DatabaseConnectionDraft>({
    onChange: reportDraft,
    onTestSucceeded: (target: DatabaseSettingsTarget) => {
      setSubmitFailure(undefined);
      if (target.settings.type === DatabaseType.FILES) void fileScan.start(target);

      notify({
        kind: 'success',
        title: t('databases.edit.connectionTestPassed.title'),
        description: t('databases.edit.connectionTestPassed.description'),
        lifetimeMs: 4 * 1000,
        position: 'bottom-right',
      });
    },
  });

  const applySettings = (
    settings: DatabaseSettings,
    hasUserChosenSslMode = draft.hasUserChosenSslMode,
  ) => ({ ...draft, settings, hasUserChosenSslMode }) as DatabaseConnectionDraft;

  const changeConnection = (settings: DatabaseSettings, hasUserChosenSslMode?: boolean) => {
    setSubmitFailure(undefined);
    fileScan.discard();
    connectionTest.changeConnection(applySettings(settings, hasUserChosenSslMode));
  };

  const testConnection = async () => {
    if (draft.scenario === 'restore') return;

    const outcome = await connectionTest.testConnection(toDatabaseSettingsTarget(draft));
    if (outcome.kind === 'superseded' || !isActive()) return;

    // The test result replaces an earlier save refusal, so the form shows one message about the source.
    setSubmitFailure(undefined);
    setIsSlotWalLimitDialogOpen(isSlotWalLimitTestFailure(outcome));
  };

  const changeNonConnection = (settings: DatabaseSettings) => {
    connectionTest.changeNonConnection(applySettings(settings));
  };

  const getUnreadableExclusionPatternsToAdd = (): string[] => {
    const shownScan = fileScan.scanState?.scan;
    const { settings } = draft;
    if (!shownScan || settings.type !== DatabaseType.FILES) return [];

    return getUnreadableExclusionPatterns(shownScan.unreadablePaths, settings.paths).filter(
      (excludablePath) => !settings.exclusionPatterns.includes(excludablePath),
    );
  };

  const unreadableExclusionPatterns = getUnreadableExclusionPatternsToAdd();

  // The patterns are part of what the scan read, so adding them asks for a new test and scan.
  const excludeUnreadable = () => {
    const { settings } = draft;
    if (settings.type !== DatabaseType.FILES || unreadableExclusionPatterns.length === 0) return;

    changeConnection({
      ...settings,
      exclusionPatterns: [...settings.exclusionPatterns, ...unreadableExclusionPatterns],
    });
  };

  const submit = async () => {
    if (isSubmitPending.current) return;

    isSubmitPending.current = true;
    setIsSubmitting(true);
    setSubmitFailure(undefined);
    void fileScan.endForSave();

    try {
      await (props.onSubmit as (draft: DatabaseConnectionDraft) => Promise<void> | void)(
        structuredClone(draft),
      );
    } catch (e) {
      if (isActive()) {
        setSubmitFailure(e);
        setIsSlotWalLimitDialogOpen(isSlotWalLimitMissingError(e));
      }
    } finally {
      isSubmitPending.current = false;
      if (isActive()) setIsSubmitting(false);
    }
  };

  const renderEditor = () => {
    const savedSettings = draft.scenario === 'edit' ? draft.savedSettings : undefined;
    const editorProps = {
      scenario: draft.scenario,
      savedSshTunnel:
        !savedSettings || isSshServerSettings(savedSettings) ? undefined : savedSettings.sshTunnel,
      isAddressChanged: isConnectionAddressChanged(draft),
      onConnectionChange: changeConnection,
      onNonConnectionChange: changeNonConnection,
    };
    const { settings } = draft;

    switch (settings.type) {
      case DatabaseType.POSTGRES_LOGICAL:
        return (
          <EditPostgresqlLogicalConnectionComponent
            {...editorProps}
            settings={settings}
            hasUserChosenSslMode={draft.hasUserChosenSslMode}
            managedProvider={props.managedPostgresqlProvider}
            savedClientCertificate={getSavedClientCertificate(savedSettings)}
            restoreOptions={'restoreOptions' in props ? props.restoreOptions : undefined}
            onRestoreOptionsChange={
              'onRestoreOptionsChange' in props ? props.onRestoreOptionsChange : undefined
            }
          />
        );
      case DatabaseType.POSTGRES_PHYSICAL:
        return (
          <EditPostgresqlPhysicalConnectionComponent
            {...editorProps}
            settings={settings}
            hasUserChosenSslMode={draft.hasUserChosenSslMode}
            savedClientCertificate={getSavedClientCertificate(savedSettings)}
          />
        );
      case DatabaseType.MYSQL:
      case DatabaseType.MARIADB:
        return <EditMySqlCompatibleConnectionComponent {...editorProps} settings={settings} />;
      case DatabaseType.MONGODB:
        return <EditMongodbConnectionComponent {...editorProps} settings={settings} />;
      case DatabaseType.SQLITE:
        return (
          <EditSqliteConnectionComponent
            {...editorProps}
            settings={settings}
            savedSshConnection={
              savedSettings?.type === DatabaseType.SQLITE ? savedSettings.sshConnection : undefined
            }
          />
        );
      case DatabaseType.FILES:
        return (
          <EditFilesConnectionComponent
            {...editorProps}
            settings={settings}
            savedSshConnection={
              savedSettings?.type === DatabaseType.FILES ? savedSettings.sshConnection : undefined
            }
          />
        );
    }
  };

  const isActive = useSessionGuard();
  const isSubmitPending = useRef(false);

  const hasClassifiedFailure =
    connectionTest.failure?.kind === 'result' && !!connectionTest.failure.result.reason;

  useEffect(() => {
    onConnectionErrorChange?.(hasClassifiedFailure);

    return () => onConnectionErrorChange?.(false);
  }, [hasClassifiedFailure, onConnectionErrorChange]);

  const isFilled = isConnectionDraftFilled(draft);
  const isSaveRefusedForSlotWalLimit = isSlotWalLimitMissingError(submitFailure);
  const isTestOffered =
    draft.scenario !== 'restore' && (!connectionTest.isTested || isSaveRefusedForSlotWalLimit);

  return (
    <fieldset disabled={isSubmitting} aria-busy={isSubmitting} className="min-w-0 border-0 p-0">
      {renderEditor()}

      {connectionTest.failure && (
        <ConnectionTestFeedback
          failure={connectionTest.failure}
          databaseType={draft.settings.type}
          username={getConnectionUsername(draft.settings)}
          onOpenSlotWalLimitDialog={() => setIsSlotWalLimitDialogOpen(true)}
        />
      )}

      {draft.scenario !== 'restore' && draft.settings.type === DatabaseType.FILES && (
        <FileScanPanel
          scanState={fileScan.scanState}
          startFailure={fileScan.startFailure}
          isStarting={fileScan.isStarting}
          onStop={() => void fileScan.stop()}
          onScanAgain={() => void fileScan.start(toDatabaseSettingsTarget(draft))}
          excludableUnreadableCount={unreadableExclusionPatterns.length}
          onExcludeUnreadable={excludeUnreadable}
        />
      )}

      {isSaveRefusedForSlotWalLimit && (
        <MissingSlotWalLimitNotice onOpenDialog={() => setIsSlotWalLimitDialogOpen(true)} />
      )}

      {submitFailure !== undefined && !isSaveRefusedForSlotWalLimit && (
        <Alert
          color="danger"
          icon={<CircleAlert aria-hidden size={16} />}
          className="mt-3"
          title={translateApiError(submitFailure, t)}
        />
      )}

      <div className="mt-5 flex flex-wrap gap-2">
        {secondaryActions}

        {isTestOffered && (
          <Button
            className="!h-auto min-h-8 max-w-full !whitespace-normal"
            variant="filled"
            onClick={() => void testConnection()}
            loading={connectionTest.isTesting}
            disabled={!isFilled}
            aria-busy={connectionTest.isTesting}
          >
            {t('databases.actions.testConnection')}
          </Button>
        )}

        {!isTestOffered && (draft.scenario === 'restore' || connectionTest.isTested) && (
          <Button
            className="!h-auto min-h-8 max-w-full !whitespace-normal"
            variant="filled"
            onClick={submit}
            loading={isSubmitting}
            disabled={!isFilled}
            aria-busy={isSubmitting}
          >
            {submitLabel}
          </Button>
        )}
      </div>

      {isSlotWalLimitDialogOpen && draft.scenario !== 'restore' && (
        <SlotWalLimitDialog
          target={toDatabaseSettingsTarget(draft)}
          onCheckAgain={testConnection}
          onClose={() => setIsSlotWalLimitDialogOpen(false)}
        />
      )}
    </fieldset>
  );
};
