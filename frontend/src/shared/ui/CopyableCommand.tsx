import { ActionIcon } from '@mantine/core';
import { Copy } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { useSessionGuard } from '@/shared/auth';
import { BrowserClipboard } from '@/shared/lib/BrowserClipboard';
import { useFeedback } from '@/shared/lib/feedback';

interface Props {
  name?: string;
  text: string;
  onCopied?: () => void;
}

export function CopyableCommand({ name, text, onCopied }: Props) {
  const { t, i18n } = useTranslation();
  const notify = useFeedback();
  const isCurrent = useSessionGuard();

  async function copy() {
    if (!isCurrent()) return;

    try {
      await BrowserClipboard.copyToClipboard(text);
    } catch {
      if (isCurrent()) notify({ kind: 'error', title: i18n.t('common.command.failed') });
      return;
    }

    if (!isCurrent()) return;

    onCopied?.();
    notify({ kind: 'success', title: i18n.t('common.command.copied') });
  }

  return (
    <div className="relative rounded-md bg-page p-3 pr-10">
      <pre className="text-xs [overflow-wrap:anywhere] whitespace-pre-wrap">{text}</pre>
      <ActionIcon
        className="!absolute top-2 right-2"
        color="var(--app-content)"
        variant="subtle"
        aria-label={name ? t('common.command.copy', { name }) : t('common.command.prompt')}
        onClick={copy}
      >
        <Copy size={16} aria-hidden />
      </ActionIcon>
    </div>
  );
}
