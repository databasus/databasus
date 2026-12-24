import { ActionIcon, Divider } from '@mantine/core';
import { Copy } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { useSessionGuard } from '@/shared/auth';
import { BrowserClipboard } from '@/shared/lib/BrowserClipboard';
import { useFeedback } from '@/shared/lib/feedback';

function Command({ name, text }: { name?: string; text: string }) {
  const { t, i18n } = useTranslation();
  const notify = useFeedback();
  const isCurrent = useSessionGuard();

  async function copy() {
    try {
      await BrowserClipboard.copyToClipboard(text);

      if (isCurrent()) notify({ kind: 'success', title: i18n.t('app.update.copied') });
    } catch {
      if (isCurrent()) notify({ kind: 'error', title: i18n.t('app.update.failed') });
    }
  }

  return (
    <div className="space-y-1">
      <strong>{name ?? 'AI'}</strong>
      <div className="flex items-center gap-1 rounded bg-page p-2">
        <pre className="min-w-0 flex-1 text-xs [overflow-wrap:anywhere] whitespace-pre-wrap">
          {text}
        </pre>
        <ActionIcon
          className="shrink-0"
          color="var(--app-content)"
          variant="subtle"
          aria-label={name ? t('app.update.copy', { name }) : t('app.update.prompt')}
          onClick={copy}
        >
          <Copy size={16} aria-hidden />
        </ActionIcon>
      </div>
    </div>
  );
}

export function ServerUpdate({ version, isHelm }: { version: string; isHelm: boolean }) {
  const { t } = useTranslation();
  const separator = <Divider label={t('app.update.or')} />;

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
