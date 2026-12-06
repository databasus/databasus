import { Alert, Button } from '@mantine/core';
import { CircleAlert } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { sessionApi } from '@/entities/users';
import { useSessionMutation } from '@/shared/api';
import { getSessionSnapshot, invalidateSession, useSessionGuard } from '@/shared/auth';
import { translateApiError } from '@/shared/i18n';
import { Dialog } from '@/shared/ui';

interface Props {
  onClose: () => void;
}

// The local session ends only after the server confirms, because a failure leaves the other
// devices signed in and the user must see that.
export function SignOutEverywhereDialog({ onClose }: Props) {
  const { t } = useTranslation();
  const isCurrent = useSessionGuard();
  const [failure, setFailure] = useState<unknown>();
  const signOutEverywhereMutation = useSessionMutation({
    mutationFn: () => sessionApi.signOutEverywhere(),
  });
  const isPending = signOutEverywhereMutation.isPending;

  const handleConfirm = async () => {
    if (isPending) return;

    setFailure(undefined);
    const session = getSessionSnapshot();

    try {
      await signOutEverywhereMutation.mutateAsync(undefined);
      invalidateSession(session);
    } catch (error: unknown) {
      if (isCurrent()) setFailure(error);
    }
  };

  return (
    <Dialog opened title={t('users.profile.devices.signOutEverywhereTitle')} onClose={onClose}>
      <p>{t('users.profile.devices.signOutEverywhereDescription')}</p>

      {failure !== undefined && (
        <Alert
          className="mt-3"
          color="danger"
          icon={
            <CircleAlert aria-hidden size={16} className="inline-block shrink-0 align-middle" />
          }
          title={translateApiError(failure, t)}
        />
      )}

      <div className="mt-5 flex flex-wrap justify-end gap-2">
        <Button className="h-auto min-h-8 max-w-full whitespace-normal" onClick={onClose}>
          {t('common.actions.cancel')}
        </Button>
        <Button
          className="h-auto min-h-8 max-w-full whitespace-normal"
          variant="filled"
          onClick={handleConfirm}
          loading={isPending}
          disabled={isPending}
          aria-busy={isPending}
        >
          {t('users.profile.devices.signOutEverywhere')}
        </Button>
      </div>
    </Dialog>
  );
}
