import { Alert, Button, Divider, Textarea, TextInput } from '@mantine/core';
import { Check, Copy, KeyRound, Plus } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { apiTokens } from '@/pages/profile/api/apiTokens';
import { ApiError } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { translateApiError } from '@/shared/i18n';
import { BrowserClipboard } from '@/shared/lib/BrowserClipboard';
import { useFeedback } from '@/shared/lib/feedback';
import { CopyableCommand, Dialog } from '@/shared/ui';

interface Props {
  isForAgent: boolean;
  onClose: () => void;
  onRefresh: () => void;
}

export function CreateTokenDialog({ isForAgent, onClose, onRefresh }: Props) {
  const { t, i18n } = useTranslation();
  const notify = useFeedback();
  const isCurrent = useSessionGuard();
  // eslint-disable-next-line i18next/no-literal-string -- Fixed token name for the English agent prompt.
  const [name, setName] = useState(isForAgent ? 'AI agent' : '');
  const [secret, setSecret] = useState('');
  const copyButton = useRef<HTMLButtonElement>(null);
  const [isCopied, setIsCopied] = useState(false);
  const [isPending, setIsPending] = useState(false);
  const [failure, setFailure] = useState<ApiError | 'unknown'>();

  useEffect(() => {
    if (secret) copyButton.current?.focus();
  }, [secret]);

  // Keep the secret out of the query and mutation caches.
  const create = async () => {
    if (isPending || !name.trim() || !isCurrent()) return;

    setIsPending(true);
    setFailure(undefined);

    try {
      const token = await apiTokens.create(name.trim());

      if (!isCurrent()) return;

      setSecret(token);
      onRefresh();
    } catch (error) {
      if (!isCurrent()) return;

      if (error instanceof ApiError && error.status && error.status >= 400 && error.status < 500) {
        setFailure(error);
      } else {
        setFailure('unknown');
        onRefresh();
      }
    } finally {
      if (isCurrent()) setIsPending(false);
    }
  };

  const copy = async () => {
    if (!isCurrent()) return;

    try {
      await BrowserClipboard.copyToClipboard(secret);

      if (isCurrent()) setIsCopied(true);
    } catch {
      if (!isCurrent()) return;

      setIsCopied(false);
      notify({ kind: 'error', title: i18n.t('users.profile.apiTokens.copyFailed') });
    }
  };

  return (
    <Dialog
      opened
      title={
        secret ? t('users.profile.apiTokens.created') : t('users.profile.apiTokens.createTitle')
      }
      onClose={() => {
        if (!isPending) onClose();
      }}
      withCloseButton={!isPending}
      closeOnEscape={!isPending && !secret}
      closeOnClickOutside={!isPending && !secret}
    >
      {secret ? (
        <div className="@container text-sm">
          <div className="mb-3 flex flex-wrap items-center justify-center gap-x-3 gap-y-2 text-center text-balance text-muted @max-xs:flex-col">
            <span>{t('users.profile.apiTokens.askYourAgent')}</span>
            <span className="flex items-center gap-2.5 opacity-75 dark:invert [&_img]:size-5">
              <img src="/icons/agents/claude.svg" alt="" />
              <img src="/icons/agents/chatgpt.svg" alt="" />
              <img src="/icons/agents/grok.svg" alt="" />
              <img src="/icons/agents/cursor.svg" alt="" />
            </span>
          </div>
          <CopyableCommand
            // eslint-disable-next-line i18next/no-literal-string -- Fixed English prompt for the agent.
            text={`Read ${window.location.origin}/SKILL.MD and follow the instructions to save the API token below for future requests to this Databasus server.\n\nToken: ${secret}`}
            onCopied={() => setIsCopied(false)}
          />
          <Divider my="sm" label={t('users.profile.apiTokens.orCopy')} />
          <Textarea
            readOnly
            autosize
            aria-label={t('users.profile.apiTokens.created')}
            classNames={{
              // eslint-disable-next-line i18next/no-literal-string -- Tailwind classes for the read-only token field.
              input: '!rounded-md !border-0 !bg-code !px-3 !py-3 !text-center !font-mono !text-sm',
            }}
            value={secret}
            spellCheck={false}
            onFocus={(event) => event.currentTarget.select()}
          />
          <Button
            ref={copyButton}
            className="mt-3 !h-auto min-h-8 !whitespace-normal"
            fullWidth
            variant="filled"
            leftSection={
              isCopied ? <Check aria-hidden size={16} /> : <Copy aria-hidden size={16} />
            }
            onClick={copy}
          >
            <span aria-live="polite">
              {isCopied ? t('users.profile.apiTokens.copied') : t('users.profile.apiTokens.copy')}
            </span>
          </Button>
          <p className="mt-2 text-center text-balance text-muted">
            {t('users.profile.apiTokens.save')}
          </p>
        </div>
      ) : (
        <form
          onSubmit={(event) => {
            event.preventDefault();
            void create();
          }}
        >
          {isForAgent && (
            <p className="mb-3 text-sm text-muted">{t('users.profile.apiTokens.description')}</p>
          )}
          <TextInput
            data-autofocus
            leftSection={<KeyRound aria-hidden size={16} />}
            label={t('users.fields.name')}
            placeholder={t('users.profile.apiTokens.namePlaceholder')}
            autoComplete="off"
            disabled={isPending}
            value={name}
            onChange={(event) => setName(event.currentTarget.value)}
          />
          {failure && (
            <Alert color="danger" className="mt-3">
              {failure === 'unknown'
                ? t('users.profile.apiTokens.unknown')
                : translateApiError(failure, t)}
            </Alert>
          )}
          <div className="mt-4 flex flex-wrap justify-end gap-2">
            <Button disabled={isPending} onClick={onClose}>
              {t('common.actions.cancel')}
            </Button>
            <Button
              type="submit"
              variant="filled"
              leftSection={<Plus aria-hidden size={16} />}
              disabled={isPending || !name.trim()}
              loading={isPending}
              aria-busy={isPending}
            >
              {t('users.profile.apiTokens.create')}
            </Button>
          </div>
        </form>
      )}
    </Dialog>
  );
}
