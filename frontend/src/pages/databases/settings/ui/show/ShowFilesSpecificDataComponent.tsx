import { useTranslation } from 'react-i18next';

import { SSH_TUNNEL_AUTH_TYPE_LABEL_KEYS, type FilesSettings } from '@/entities/databases';

interface Props {
  settings: FilesSettings;
}

export const ShowFilesSpecificDataComponent = ({ settings }: Props) => {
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

      <div className="mb-1 flex w-full items-start">
        <div className="min-w-[150px] pr-2">{t('databases.files.paths.label')}</div>
        <ul className="m-0 list-none p-0 font-mono break-all">
          {settings.paths.map((path, index) => (
            <li key={`${path}-${index}`}>{path}</li>
          ))}
        </ul>
      </div>

      {settings.exclusionPatterns.length > 0 && (
        <div className="mb-1 flex w-full items-start">
          <div className="min-w-[150px] pr-2">{t('databases.files.patterns.label')}</div>
          <ul className="m-0 list-none p-0 font-mono break-all">
            {settings.exclusionPatterns.map((pattern, index) => (
              <li key={`${pattern}-${index}`}>{pattern}</li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
};
