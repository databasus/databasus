import { Checkbox } from '@mantine/core';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';

import {
  DEFAULT_SSH_PORT,
  type SshConnectionSettings,
  SshTunnelAuthType,
  type SshTunnelSettings,
  createEmptySshTunnelSettings,
  hasStoredSshTunnelSecretsForAuthType,
} from '@/entities/databases';
import { isSshTunnelAddressChanged } from '@/features/database-connection/lib/isSshTunnelAddressChanged';
import { ConnectionFieldRow } from '@/features/database-connection/ui/ConnectionFieldRow';
import { ConnectionFieldTooltip } from '@/features/database-connection/ui/ConnectionFieldTooltip';
import { SshConnectionFields } from '@/features/database-connection/ui/SshConnectionFields';

interface Props {
  sshTunnel: SshTunnelSettings;
  savedSshTunnel?: SshTunnelSettings;
  onChange: (sshTunnel: SshTunnelSettings) => void;
}

export const EditSshTunnelComponent = ({ sshTunnel, savedSshTunnel, onChange }: Props) => {
  const { t } = useTranslation();
  const controlId = useId();

  // A saved database without a tunnel comes back as only the switch, so enabling it starts from
  // the defaults.
  const currentTunnel = { ...createEmptySshTunnelSettings(), ...sshTunnel };
  const sshConnection: SshConnectionSettings = {
    host: currentTunnel.host ?? '',
    port: currentTunnel.port ?? DEFAULT_SSH_PORT,
    username: currentTunnel.username ?? '',
    authType: currentTunnel.authType ?? SshTunnelAuthType.PASSWORD,
    password: currentTunnel.password,
    privateKey: currentTunnel.privateKey,
    privateKeyPassphrase: currentTunnel.privateKeyPassphrase,
  };
  const isAddressChanged = isSshTunnelAddressChanged(currentTunnel, savedSshTunnel);

  return (
    <>
      <ConnectionFieldRow label={t('databases.sshTunnel.title')} controlId={`${controlId}-enabled`}>
        <div className="flex items-center">
          <Checkbox
            id={`${controlId}-enabled`}
            checked={currentTunnel.isEnabled}
            onChange={(e) => onChange({ ...currentTunnel, isEnabled: e.target.checked })}
          />

          <ConnectionFieldTooltip title={t('databases.sshTunnel.tooltip')} />
        </div>
      </ConnectionFieldRow>

      {currentTunnel.isEnabled && (
        <SshConnectionFields
          controlId={controlId}
          sshConnection={sshConnection}
          hasStoredSecrets={
            !isAddressChanged &&
            hasStoredSshTunnelSecretsForAuthType(savedSshTunnel, sshConnection.authType)
          }
          isMovedFromSavedAddress={isAddressChanged && !!savedSshTunnel?.isEnabled}
          // eslint-disable-next-line i18next/no-literal-string -- example hostname
          hostPlaceholder="bastion.example.com"
          hostTooltip={t('databases.sshTunnel.hostTooltip')}
          onChange={(changedConnection) => onChange({ ...currentTunnel, ...changedConnection })}
        />
      )}
    </>
  );
};
