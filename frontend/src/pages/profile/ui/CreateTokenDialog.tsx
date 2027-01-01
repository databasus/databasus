import { Alert, Button, Textarea, TextInput, ThemeIcon } from '@mantine/core';
import { Check, Copy, KeyRound, Plus } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { apiTokens } from '@/pages/profile/api/apiTokens';
import { ApiError } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { translateApiError } from '@/shared/i18n';
import { BrowserClipboard } from '@/shared/lib/BrowserClipboard';
import { useFeedback } from '@/shared/lib/feedback';
import { Dialog } from '@/shared/ui';

interface Props {
  onClose: () => void;
  onRefresh: () => void;
}

export function CreateTokenDialog({ onClose, onRefresh }: Props) {
  const { t, i18n } = useTranslation();
  const notify = useFeedback();
  const isCurrent = useSessionGuard();
  const [name, setName] = useState('');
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
      closeOnEscape={!isPending}
      closeOnClickOutside={!isPending}
    >
      {secret ? (
        <div className="text-sm">
          <div className="flex flex-col items-center text-center">
            <ThemeIcon variant="light" color="accent" size={48} radius="xl">
              <KeyRound aria-hidden size={24} />
            </ThemeIcon>
            <p className="mt-3 text-balance text-muted">{t('users.profile.apiTokens.save')}</p>
          </div>
          <Textarea
            readOnly
            autosize
            aria-label={t('users.profile.apiTokens.created')}
            className="mt-4"
            classNames={{
              // eslint-disable-next-line i18next/no-literal-string -- Tailwind classes for the read-only token field.
              input: '!rounded-md !border-0 !bg-code !px-3 !py-3 !text-center !font-mono !text-sm',
            }}
            value={secret}
            spellCheck={false}
            onFocus={(event) => event.currentTarget.select()}
          />
          <div className="mt-4 grid grid-cols-1 gap-2 sm:grid-cols-2">
            <Button onClick={onClose}>{t('common.actions.close')}</Button>
            <Button
              ref={copyButton}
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
          </div>
        </div>
      ) : (
        <form
          onSubmit={(event) => {
            event.preventDefault();
            void create();
          }}
        >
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
