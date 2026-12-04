import { TextInput } from '@mantine/core';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';

import {
  type SqliteSettings,
  type SshConnectionSettings,
  hasStoredSshTunnelSecretsForAuthType,
  toEnabledSshTunnel,
} from '@/entities/databases';
import type { ConnectionEditorProps } from '@/features/database-connection/lib/ConnectionEditorProps';
import { ConnectionFieldRow } from '@/features/database-connection/ui/ConnectionFieldRow';
import { ConnectionFieldTooltip } from '@/features/database-connection/ui/ConnectionFieldTooltip';
import { SshConnectionFields } from '@/features/database-connection/ui/SshConnectionFields';

interface Props extends ConnectionEditorProps<SqliteSettings> {
  savedSshConnection?: SshConnectionSettings;
}

// SSH is how a SQLite database is reached, so its fields are the main part of the form rather than
// an optional tunnel among the advanced settings.
export const EditSqliteConnectionComponent = ({
  settings,
  savedSshConnection,
  isAddressChanged,
  onConnectionChange,
}: Props) => {
  const { t } = useTranslation();
  const controlId = useId();

  return (
    <>
      <SshConnectionFields
        controlId={controlId}
        sshConnection={settings.sshConnection}
        hasStoredSecrets={
          !!savedSshConnection &&
          !isAddressChanged &&
          hasStoredSshTunnelSecretsForAuthType(
            toEnabledSshTunnel(savedSshConnection),
            settings.sshConnection.authType,
          )
        }
        isMovedFromSavedAddress={!!savedSshConnection && isAddressChanged}
        // eslint-disable-next-line i18next/no-literal-string -- example hostname
        hostPlaceholder="server.example.com"
        hostTooltip={t('databases.sqlite.hostTooltip')}
        onChange={(sshConnection) => onConnectionChange({ ...settings, sshConnection })}
      />

      <ConnectionFieldRow
        label={t('databases.sqlite.filePath')}
        controlId={`${controlId}-file-path`}
      >
        <div className="flex w-full items-center">
          <TextInput
            id={`${controlId}-file-path`}
            value={settings.filePath}
            onChange={(e) => onConnectionChange({ ...settings, filePath: e.target.value })}
            size="xs"
            className="w-full max-w-[200px]"
            // eslint-disable-next-line i18next/no-literal-string -- example file path
            placeholder="/srv/app/data.db"
          />

          <ConnectionFieldTooltip title={t('databases.sqlite.filePathTooltip')} />
        </div>
      </ConnectionFieldRow>
    </>
  );
};
