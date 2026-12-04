import { useTranslation } from 'react-i18next';

import { SSH_TUNNEL_AUTH_TYPE_LABEL_KEYS, type SqliteSettings } from '@/entities/databases';

interface Props {
  settings: SqliteSettings;
}

export const ShowSqliteSpecificDataComponent = ({ settings }: Props) => {
  const { t } = useTranslation();
  const { sshConnection } = settings;

  return (
    <div>
      <div className="mb-1 flex w-full items-center">
        <div className="min-w-[150px] pr-2">{t('databases.sshTunnel.host')}</div>
        <div className="break-all">{sshConnection.host}</div>
      </div>

      <div className="mb-1 flex w-full items-center">
        <div className="min-w-[150px] pr-2">{t('databases.sshTunnel.port')}</div>
        <div>{sshConnection.port}</div>
      </div>

      <div className="mb-1 flex w-full items-center">
        <div className="min-w-[150px] pr-2">{t('databases.sshTunnel.username')}</div>
        <div>{sshConnection.username}</div>
      </div>

      <div className="mb-1 flex w-full items-center">
        <div className="min-w-[150px] pr-2">{t('databases.sshTunnel.authType')}</div>
        <div>{t(SSH_TUNNEL_AUTH_TYPE_LABEL_KEYS[sshConnection.authType])}</div>
      </div>

      <div className="mb-1 flex w-full items-center">
        <div className="min-w-[150px] pr-2">{t('databases.sshTunnel.credentials')}</div>
        <div>*************</div>
      </div>

      <div className="mb-1 flex w-full items-center">
        <div className="min-w-[150px] pr-2">{t('databases.sqlite.filePath')}</div>
        <div className="font-mono break-all">{settings.filePath}</div>
      </div>
    </div>
  );
};
