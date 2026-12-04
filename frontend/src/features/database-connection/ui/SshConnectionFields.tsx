import { Button, NumberInput, PasswordInput, TextInput, Textarea } from '@mantine/core';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import {
  DEFAULT_SSH_PORT,
  SSH_TUNNEL_AUTH_TYPE_LABEL_KEYS,
  SshTunnelAuthType,
  type SshConnectionSettings,
  setSshTunnelAuthTypeAndClearUnusedSecrets,
} from '@/entities/databases';
import { ConnectionFieldRow } from '@/features/database-connection/ui/ConnectionFieldRow';
import { ConnectionFieldTooltip } from '@/features/database-connection/ui/ConnectionFieldTooltip';
import { AddressChangedSecretNoticeComponent, WrappingSelect } from '@/shared/ui';

interface Props {
  controlId: string;
  sshConnection: SshConnectionSettings;
  // The secret saved for this address and way of signing in, which the API never returns.
  hasStoredSecrets: boolean;
  // A saved database moved to another SSH host or port, whose stored secret no longer applies.
  isMovedFromSavedAddress: boolean;
  hostPlaceholder: string;
  hostTooltip: string;
  onChange: (sshConnection: SshConnectionSettings) => void;
}

export const SshConnectionFields = ({
  controlId,
  sshConnection,
  hasStoredSecrets,
  isMovedFromSavedAddress,
  hostPlaceholder,
  hostTooltip,
  onChange,
}: Props) => {
  const { t } = useTranslation();
  const [isReplacingSecrets, setIsReplacingSecrets] = useState(false);

  const updateField = <Field extends keyof SshConnectionSettings>(
    field: Field,
    value: SshConnectionSettings[Field],
  ) => {
    onChange({ ...sshConnection, [field]: value });
  };

  const startReplacingSecrets = () => {
    setIsReplacingSecrets(true);
    onChange({ ...sshConnection, password: '', privateKey: '', privateKeyPassphrase: '' });
  };

  const changeAuthType = (authType: SshTunnelAuthType) => {
    onChange(setSshTunnelAuthTypeAndClearUnusedSecrets(sshConnection, authType));
  };

  const renderStoredSecrets = () => (
    <ConnectionFieldRow label={t('databases.sshTunnel.credentials')}>
      <div className="mb-2 flex items-center">
        <span className="mr-3">*************</span>
        <Button size="xs" onClick={startReplacingSecrets}>
          {t('databases.actions.replace')}
        </Button>
      </div>
    </ConnectionFieldRow>
  );

  const renderPassword = () => (
    <ConnectionFieldRow
      label={t('databases.sshTunnel.password')}
      controlId={`${controlId}-password`}
    >
      <div className="mb-2 w-full max-w-[200px]">
        <PasswordInput
          id={`${controlId}-password`}
          value={sshConnection.password}
          onChange={(e) => updateField('password', e.target.value)}
          size="xs"
          className="w-full"
          placeholder={t('databases.sshTunnel.passwordPlaceholder')}
          autoComplete="off"
          data-1p-ignore
          data-lpignore="true"
          data-form-type="other"
          description={
            isMovedFromSavedAddress &&
            !sshConnection.password && (
              <AddressChangedSecretNoticeComponent id={`${controlId}-password-notice`} />
            )
          }
        />
      </div>
    </ConnectionFieldRow>
  );

  const renderPrivateKey = () => (
    <>
      <ConnectionFieldRow
        label={t('databases.sshTunnel.privateKey')}
        controlId={`${controlId}-private-key`}
        isTopAligned
      >
        <div className="w-full max-w-[200px]">
          <Textarea
            autosize
            minRows={2}
            maxRows={5}
            id={`${controlId}-private-key`}
            value={sshConnection.privateKey}
            onChange={(e) => updateField('privateKey', e.target.value)}
            size="xs"
            className="w-full"
            // eslint-disable-next-line i18next/no-literal-string -- key format example, not copy
            placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
            description={
              isMovedFromSavedAddress &&
              !sshConnection.privateKey && (
                <AddressChangedSecretNoticeComponent id={`${controlId}-private-key-notice`} />
              )
            }
          />
        </div>
      </ConnectionFieldRow>

      <ConnectionFieldRow
        label={t('databases.sshTunnel.keyPassphrase')}
        controlId={`${controlId}-passphrase`}
      >
        <PasswordInput
          id={`${controlId}-passphrase`}
          value={sshConnection.privateKeyPassphrase}
          onChange={(e) => updateField('privateKeyPassphrase', e.target.value)}
          size="xs"
          className="mb-2 w-full max-w-[200px]"
          placeholder={t('databases.sshTunnel.keyPassphrasePlaceholder')}
          autoComplete="off"
          data-1p-ignore
          data-lpignore="true"
          data-form-type="other"
        />
      </ConnectionFieldRow>
    </>
  );

  // The fields can leave the screen with the advanced settings, so the typed value itself tells
  // that a replacement is under way when they come back.
  const hasTypedSecrets =
    !!sshConnection.password || !!sshConnection.privateKey || !!sshConnection.privateKeyPassphrase;

  const renderCredentials = () => {
    if (hasStoredSecrets && !isReplacingSecrets && !hasTypedSecrets) return renderStoredSecrets();

    return sshConnection.authType === SshTunnelAuthType.PRIVATE_KEY
      ? renderPrivateKey()
      : renderPassword();
  };

  return (
    <>
      <ConnectionFieldRow label={t('databases.sshTunnel.host')} controlId={`${controlId}-host`}>
        <div className="flex w-full items-center">
          <TextInput
            id={`${controlId}-host`}
            value={sshConnection.host}
            onChange={(e) => updateField('host', e.target.value)}
            size="xs"
            className="w-full max-w-[200px]"
            placeholder={hostPlaceholder}
          />

          <ConnectionFieldTooltip title={hostTooltip} />
        </div>
      </ConnectionFieldRow>

      <ConnectionFieldRow label={t('databases.sshTunnel.port')} controlId={`${controlId}-port`}>
        <NumberInput
          id={`${controlId}-port`}
          value={sshConnection.port}
          onChange={(value) =>
            updateField('port', typeof value === 'number' ? value : DEFAULT_SSH_PORT)
          }
          size="xs"
          className="w-full max-w-[200px]"
          min={1}
          max={65535}
          role="spinbutton"
          aria-valuenow={typeof sshConnection.port === 'number' ? sshConnection.port : undefined}
          aria-valuemin={1}
          aria-valuemax={65535}
        />
      </ConnectionFieldRow>

      <ConnectionFieldRow
        label={t('databases.sshTunnel.username')}
        controlId={`${controlId}-username`}
      >
        <TextInput
          id={`${controlId}-username`}
          value={sshConnection.username}
          onChange={(e) => updateField('username', e.target.value)}
          size="xs"
          className="w-full max-w-[200px]"
          placeholder={t('databases.sshTunnel.usernamePlaceholder')}
        />
      </ConnectionFieldRow>

      <ConnectionFieldRow
        label={t('databases.sshTunnel.authType')}
        controlId={`${controlId}-auth-type`}
      >
        <WrappingSelect
          id={`${controlId}-auth-type`}
          value={sshConnection.authType}
          onChange={changeAuthType}
          data={Object.values(SshTunnelAuthType).map((authType) => ({
            label: t(SSH_TUNNEL_AUTH_TYPE_LABEL_KEYS[authType]),
            value: authType,
          }))}
          size="xs"
          className="w-full max-w-[200px]"
        />
      </ConnectionFieldRow>

      {renderCredentials()}
    </>
  );
};
