import { Button, Loader, ThemeIcon } from '@mantine/core';
import { KeyRound, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { apiTokens } from '@/pages/profile/api/apiTokens';
import { CreateTokenDialog } from '@/pages/profile/ui/CreateTokenDialog';
import { useSessionMutation, useSessionQuery } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { translateApiError, useLocale } from '@/shared/i18n';
import { useFeedback } from '@/shared/lib/feedback';
import { AnchoredConfirmation, LoadFailure } from '@/shared/ui';

interface Props {
  onCloseAgentTokenDialog?: () => void;
}

export function ApiTokensSection({ onCloseAgentTokenDialog }: Props) {
  const { t, i18n } = useTranslation();
  const { formatDateTime } = useLocale();
  const notify = useFeedback();
  const isCurrent = useSessionGuard();
  const [isCreating, setIsCreating] = useState(false);
  const query = useSessionQuery({ queryKey: ['api-tokens'], queryFn: apiTokens.list });
  const deletion = useSessionMutation({ mutationFn: apiTokens.delete });

  const deleteToken = async (id: string) => {
    if (deletion.isPending) return;

    try {
      await deletion.mutateAsync(id);

      if (isCurrent()) await query.refetch();
    } catch (error) {
      if (isCurrent()) notify({ kind: 'error', title: translateApiError(error, i18n.t) });
    }
  };

  return (
    <section className="mb-10 max-w-md">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-lg font-semibold">{t('users.profile.apiTokens.title')}</h3>
        <Button leftSection={<Plus aria-hidden size={16} />} onClick={() => setIsCreating(true)}>
          {t('users.profile.apiTokens.create')}
        </Button>
      </div>
      <p className="mt-1 mb-3 text-sm text-pretty text-muted">
        {t('users.profile.apiTokens.description')}
      </p>
      {query.error ? (
        <LoadFailure error={query.error} onRetry={() => void query.refetch()} />
      ) : query.isPending ? (
        <Loader role="status" size="sm" />
      ) : !query.data?.length ? (
        <p className="text-sm text-muted">{t('users.profile.apiTokens.empty')}</p>
      ) : (
        <ul className="divide-y divide-border rounded-md border border-border">
          {query.data.map((token) => {
            const createdAt = (
              <time className="block text-xs text-balance text-muted" dateTime={token.createdAt}>
                {t('users.profile.apiTokens.createdAt', { date: formatDateTime(token.createdAt) })}
              </time>
            );

            return (
              <li
                key={token.id}
                className="flex flex-wrap items-center justify-between gap-1 px-2 py-3 text-sm sm:gap-2 sm:px-3"
              >
                <div className="flex min-w-0 flex-1 basis-44 items-center gap-2 sm:gap-3">
                  <ThemeIcon variant="light" color="accent" radius="xl" size={34}>
                    <KeyRound aria-hidden size={17} />
                  </ThemeIcon>
                  <div className="min-w-0 wrap-anywhere">
                    <div className="font-medium">{token.name}</div>
                    {createdAt}
                  </div>
                </div>
                <AnchoredConfirmation
                  title={t('users.profile.apiTokens.deleteTitle', { name: token.name })}
                  description={
                    <>
                      {createdAt}
                      <div>{t('users.profile.apiTokens.consequence')}</div>
                    </>
                  }
                  confirmLabel={t('users.profile.apiTokens.delete')}
                  isConfirming={deletion.isPending && deletion.variables === token.id}
                  onConfirm={() => deleteToken(token.id)}
                >
                  <Button
                    className="ml-auto max-sm:!px-2"
                    size="xs"
                    color="danger"
                    variant="subtle"
                    disabled={deletion.isPending}
                  >
                    <Trash2 aria-hidden size={15} className="shrink-0 sm:mr-1.5" />
                    <span className="max-sm:sr-only">{t('common.actions.delete')}</span>
                  </Button>
                </AnchoredConfirmation>
              </li>
            );
          })}
        </ul>
      )}
      {(isCreating || onCloseAgentTokenDialog) && query.isSessionActive && (
        <CreateTokenDialog
          isForAgent={!!onCloseAgentTokenDialog}
          onClose={onCloseAgentTokenDialog ?? (() => setIsCreating(false))}
          onRefresh={() => void query.refetch()}
        />
      )}
    </section>
  );
}
