import { Divider } from '@mantine/core';
import { useTranslation } from 'react-i18next';

import { CopyableCommand } from '@/shared/ui';

function Command({ name, text }: { name?: string; text: string }) {
  return (
    <div className="space-y-1">
      <strong>{name ?? 'AI'}</strong>
      <CopyableCommand name={name} text={text} />
    </div>
  );
}

export function ServerUpdate({ version, isHelm }: { version: string; isHelm: boolean }) {
  const { t } = useTranslation();
  const separator = <Divider label={t('common.command.or')} />;

  return (
    <>
      {isHelm ? (
        <Command
          name="Helm"
          // eslint-disable-next-line i18next/no-literal-string -- Shell command
          text={`helm upgrade databasus \\
  oci://ghcr.io/databasus/charts/databasus \\
  -n databasus --version ${version} --reuse-values \\
  --set-string image.tag=v${version}`}
        />
      ) : (
        <>
          {/* eslint-disable-next-line i18next/no-literal-string -- Shell command */}
          <Command name="Docker" text="docker pull databasus/databasus:latest" />
          {separator}
          <Command
            name="Docker Compose"
            // eslint-disable-next-line i18next/no-literal-string -- Shell command
            text="docker compose up -d --pull always databasus"
          />
        </>
      )}
      {separator}
      {/* eslint-disable-next-line i18next/no-literal-string -- Fixed English prompt */}
      <Command text="AI, please upgrade my Databasus to the latest version." />
    </>
  );
}
