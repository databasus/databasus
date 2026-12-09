import { ActionIcon, Tooltip } from '@mantine/core';
import { Copy } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { BrowserClipboard } from '@/shared/lib/BrowserClipboard';
import { useFeedback } from '@/shared/lib/feedback';

interface Props {
  command: string;
}

export const CopyableCommand = ({ command }: Props) => {
  const { t } = useTranslation();
  const notify = useFeedback();

  const copyCommand = async () => {
    try {
      await BrowserClipboard.copyToClipboard(command);
      notify({ kind: 'success', title: t('common.messages.copiedToClipboard') });
    } catch {
      notify({ kind: 'error', title: t('databases.edit.copyFailed') });
    }
  };

  return (
    <div className="relative mt-2">
      <pre className="rounded-md bg-code p-3 pr-10 font-mono text-xs break-all whitespace-pre-wrap text-content">
        {command}
      </pre>
      <Tooltip label={t('common.actions.copy')}>
        <ActionIcon
          variant="subtle"
          className="!absolute top-2 right-2"
          aria-label={t('common.actions.copy')}
          onClick={() => void copyCommand()}
        >
          <Copy aria-hidden size={14} />
        </ActionIcon>
      </Tooltip>
    </div>
  );
};
