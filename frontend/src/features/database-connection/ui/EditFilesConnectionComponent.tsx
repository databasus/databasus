import { useId } from 'react';
import { useTranslation } from 'react-i18next';

import {
  type FilesSettings,
  type SshConnectionSettings,
  hasStoredSshTunnelSecretsForAuthType,
  toEnabledSshTunnel,
} from '@/entities/databases';
import type { ConnectionEditorProps } from '@/features/database-connection/lib/ConnectionEditorProps';
import { ConnectionFieldRow } from '@/features/database-connection/ui/ConnectionFieldRow';
import { ConnectionFieldTooltip } from '@/features/database-connection/ui/ConnectionFieldTooltip';
import { ExclusionPatternsField } from '@/features/database-connection/ui/ExclusionPatternsField';
import { FilesPathRows } from '@/features/database-connection/ui/FilesPathRows';
import { SshConnectionFields } from '@/features/database-connection/ui/SshConnectionFields';

interface Props extends ConnectionEditorProps<FilesSettings> {
  savedSshConnection?: SshConnectionSettings;
}

export const EditFilesConnectionComponent = ({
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
        hostTooltip={t('databases.files.hostTooltip')}
        onChange={(sshConnection) => onConnectionChange({ ...settings, sshConnection })}
      />

      <ConnectionFieldRow
        label={t('databases.files.paths.label')}
        controlId={`${controlId}-paths`}
        isTopAligned
      >
        <div className="flex w-full items-start">
          <FilesPathRows
            controlId={`${controlId}-paths`}
            paths={settings.paths}
            onChange={(paths) => onConnectionChange({ ...settings, paths })}
          />

          <ConnectionFieldTooltip title={t('databases.files.paths.tooltip')} />
        </div>
      </ConnectionFieldRow>

      <ConnectionFieldRow
        label={t('databases.files.patterns.label')}
        controlId={`${controlId}-patterns`}
        isTopAligned
      >
        <ExclusionPatternsField
          controlId={`${controlId}-patterns`}
          patterns={settings.exclusionPatterns}
          onChange={(exclusionPatterns) => onConnectionChange({ ...settings, exclusionPatterns })}
        />
      </ConnectionFieldRow>
    </>
  );
};
