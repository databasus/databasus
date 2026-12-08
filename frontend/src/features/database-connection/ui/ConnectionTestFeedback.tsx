import { Alert } from '@mantine/core';
import { CircleAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import {
  ConnectionErrorCode,
  DatabaseType,
  filesConnectionFailureContent,
  isFilesConnectionFailure,
  isPostgresqlConnectionErrorCode,
  isSqliteConnectionFailure,
  postgresqlConnectionErrorContent,
  sqliteConnectionFailureContent,
} from '@/entities/databases';
import type { DatabaseConnectionTestFailure } from '@/features/database-connection/model/useDatabaseConnectionTest';
import { CopyableCommand } from '@/features/database-connection/ui/CopyableCommand';
import { MissingSlotWalLimitNotice } from '@/features/database-connection/ui/MissingSlotWalLimitNotice';
import { TransByKey, translateApiError, translateLocalizedText } from '@/shared/i18n';

interface Props {
  failure: DatabaseConnectionTestFailure;
  databaseType: DatabaseType;
  username: string;
  onOpenSlotWalLimitDialog: () => void;
}

type PostgresqlConnectionErrorCode = keyof typeof postgresqlConnectionErrorContent;

export const ConnectionTestFeedback = ({
  failure,
  databaseType,
  username,
  onOpenSlotWalLimitDialog,
}: Props) => {
  const { t } = useTranslation();
  const isPhysical = databaseType === DatabaseType.POSTGRES_PHYSICAL;
  const isSshServer = databaseType === DatabaseType.SQLITE || databaseType === DatabaseType.FILES;

  const renderClassifiedFailure = (reason: PostgresqlConnectionErrorCode, serverError?: string) => {
    const content = postgresqlConnectionErrorContent[reason];
    const commandContext = { username };
    const steps = content.buildSteps?.(commandContext) ?? [];
    const managedNote = content.buildManagedNote?.(commandContext);

    return (
      <Alert
        color="danger"
        className="mt-3"
        title={<span className="text-sm font-bold">{t(content.titleKey)}</span>}
      >
        <div>
          <div>{t(content.summaryKey)}</div>
          {steps.map((step, index) =>
            step.type === 'command' ? (
              <CopyableCommand key={index} command={step.command} />
            ) : (
              <p key={index} className="mt-2 text-sm">
                <TransByKey i18nKey={step.key} components={{ bold: <strong /> }} />
              </p>
            ),
          )}
          {managedNote && (
            <div className="mt-2 text-sm">{translateLocalizedText(managedNote, t)}</div>
          )}
          {content.shouldShowServerError && serverError && (
            <div className="mt-2 font-mono text-xs break-all">{serverError}</div>
          )}
        </div>
      </Alert>
    );
  };

  // A SQLite or Files check names the step that failed; the server's text says why, in its own
  // words.
  const getSshServerFailureContent = (reason: ConnectionErrorCode) => {
    if (databaseType === DatabaseType.SQLITE && isSqliteConnectionFailure(reason)) {
      return sqliteConnectionFailureContent[reason];
    }

    if (databaseType === DatabaseType.FILES && isFilesConnectionFailure(reason)) {
      return filesConnectionFailureContent[reason];
    }

    return undefined;
  };

  const renderSshServerFailure = (
    content: NonNullable<ReturnType<typeof getSshServerFailureContent>>,
    serverError?: string,
  ) => {
    return (
      <>
        <Alert
          color="danger"
          icon={<CircleAlert aria-hidden size={16} />}
          className="mt-3"
          title={<span className="text-sm font-bold">{t(content.stepKey)}</span>}
        >
          <div>{t(content.hintKey)}</div>
          {serverError && <div className="mt-2 font-mono text-xs break-all">{serverError}</div>}
        </Alert>

        {content.isIpAllowListHintShown && (
          <div className="mt-3 text-sm text-muted">{t('databases.edit.ipWhitelistHint')}</div>
        )}
      </>
    );
  };

  if (failure.kind === 'result' && failure.result.reason) {
    const { reason, error } = failure.result;

    if (isPhysical && reason === ConnectionErrorCode.NoSlotWalLimit) {
      return <MissingSlotWalLimitNotice onOpenDialog={onOpenSlotWalLimitDialog} />;
    }

    const sshServerContent = getSshServerFailureContent(reason);

    if (sshServerContent) return renderSshServerFailure(sshServerContent, error);
    if (!isSshServer && isPostgresqlConnectionErrorCode(reason)) {
      return renderClassifiedFailure(reason, error);
    }
  }

  const failureText =
    failure.kind === 'api'
      ? translateApiError(failure.error, t)
      : t('databases.edit.connectionTestFailed', { error: failure.result.error });

  return (
    <>
      <Alert
        color="danger"
        icon={<CircleAlert aria-hidden size={16} />}
        className="mt-3"
        title={failureText}
      />

      {!isPhysical && !isSshServer && (
        <div className="mt-3 text-sm text-muted">{t('databases.edit.ipWhitelistHint')}</div>
      )}
    </>
  );
};
