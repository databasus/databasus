import { Badge, Button, Loader } from '@mantine/core';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { SESSION_DEVICE_LABEL_KEYS, sessionApi } from '@/entities/users';
import { SignOutEverywhereDialog } from '@/pages/profile/ui/SignOutEverywhereDialog';
import { useSessionQuery } from '@/shared/api';
import { getSessionSnapshot, invalidateSession } from '@/shared/auth';
import { useLocale } from '@/shared/i18n';
import { LoadFailure } from '@/shared/ui';

export function DevicesSection() {
  const { t } = useTranslation();
  const { formatDate, formatRelativeTime } = useLocale();
  const [isSigningOut, setIsSigningOut] = useState(false);
  const [isSignOutEverywhereOpen, setIsSignOutEverywhereOpen] = useState(false);
  const query = useSessionQuery({
    queryKey: ['sessions'],
    queryFn: (signal) => sessionApi.listSessions({ signal }),
  });

  // Signing out on this device always ends the local session: an unreachable server or a session
  // that already ended must not keep the user inside.
  const handleSignOut = async () => {
    if (isSigningOut) return;

    setIsSigningOut(true);
    const session = getSessionSnapshot();

    try {
      await sessionApi.signOut();
    } catch {}

    invalidateSession(session);
  };

  return (
    <div className="mb-10 max-w-md">
      <h3 className="mb-4 text-lg font-semibold">{t('users.profile.devices.title')}</h3>

      {query.error ? (
        <LoadFailure error={query.error} onRetry={() => void query.refetch()} />
      ) : query.isPending ? (
        <Loader role="status" size="sm" />
      ) : (
        <ul className="flex flex-col gap-3">
          {(query.data ?? []).map((listedSession) => (
            <li key={listedSession.id} className="text-sm">
              <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                <span className="font-medium">
                  {t(SESSION_DEVICE_LABEL_KEYS[listedSession.device])}
                </span>
                {listedSession.isCurrent && (
                  <Badge
                    variant="default"
                    radius="sm"
                    size="sm"
                    styles={{ label: { textTransform: 'none', fontWeight: 400 } }}
                  >
                    {t('users.profile.devices.thisDevice')}
                  </Badge>
                )}
              </div>
              <div className="text-muted">
                {t('users.profile.devices.signedInAt', {
                  date: formatDate(listedSession.createdAt),
                })}
              </div>
              <div className="text-muted">
                {listedSession.isCurrent
                  ? t('users.profile.devices.activeNow')
                  : t('users.profile.devices.activeAgo', {
                      relativeTime: formatRelativeTime(listedSession.lastUsedAt),
                    })}
              </div>
            </li>
          ))}
        </ul>
      )}

      <div className="mt-4 flex flex-wrap gap-2">
        <Button
          className="!h-auto min-h-8 max-w-full !whitespace-normal"
          variant="outline"
          color="danger"
          onClick={handleSignOut}
          loading={isSigningOut}
          disabled={isSigningOut}
          aria-busy={isSigningOut}
        >
          {t('users.profile.signOut')}
        </Button>
        <Button
          className="!h-auto min-h-8 max-w-full !whitespace-normal"
          variant="outline"
          color="danger"
          onClick={() => setIsSignOutEverywhereOpen(true)}
        >
          {t('users.profile.devices.signOutEverywhere')}
        </Button>
      </div>

      {isSignOutEverywhereOpen && (
        <SignOutEverywhereDialog onClose={() => setIsSignOutEverywhereOpen(false)} />
      )}
    </div>
  );
}
