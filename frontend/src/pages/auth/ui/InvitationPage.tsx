import { Alert, Button, Loader } from '@mantine/core';
import { CircleAlert } from 'lucide-react';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router';

import { workspaceInvitationApi } from '@/entities/workspaces';
import { SignUpComponent } from '@/pages/auth/ui/SignUpComponent';
import { ApiError, useSessionQuery } from '@/shared/api';
import { useScreenHeight } from '@/shared/hooks';
import { BrandNavbar, LoadFailure } from '@/shared/ui';

const readInvitationToken = (): string => window.location.hash.replace(/^#/, '');

// The token travels in the fragment, so the browser never sends it to a server. The page removes it
// from the address bar at once, so it stays out of the browser history.
export function InvitationPage() {
  const [invitationToken] = useState(readInvitationToken);
  const navigate = useNavigate();
  const screenHeight = useScreenHeight();
  const { t } = useTranslation();

  useEffect(() => {
    window.history.replaceState(window.history.state, '', window.location.pathname);
  }, []);

  const check = useSessionQuery({
    queryKey: ['workspace-invitation-check', invitationToken],
    queryFn: (signal) => workspaceInvitationApi.checkInvitation(invitationToken, { signal }),
    enabled: invitationToken !== '',
  });
  const [isSignUpRefused, setIsSignUpRefused] = useState(false);
  const isInvitationMissing =
    isSignUpRefused ||
    invitationToken === '' ||
    (check.error instanceof ApiError && check.error.code === 'invitation_not_found');

  return (
    <div
      className="flex min-h-0 min-w-0 flex-col overflow-y-auto bg-page text-content"
      style={{ height: screenHeight }}
    >
      <BrandNavbar />

      <div className="mt-8 flex justify-center px-4 pb-8 sm:mt-[6vh]">
        {isInvitationMissing ? (
          <div className="w-full max-w-md">
            <Alert
              color="warning"
              icon={
                <CircleAlert aria-hidden size={16} className="inline-block shrink-0 align-middle" />
              }
              title={t('users.invitation.notFound')}
            >
              {t('users.invitation.askForNewLink')}
            </Alert>
            <Button className="mt-4" onClick={() => void navigate('/', { replace: true })}>
              {t('users.invitation.toSignIn')}
            </Button>
          </div>
        ) : check.error ? (
          <LoadFailure error={check.error} onRetry={() => void check.refetch()} />
        ) : check.data ? (
          <SignUpComponent
            invitation={{
              token: invitationToken,
              workspaceName: check.data.workspaceName,
              temporaryName: check.data.temporaryName,
            }}
            onSignedUp={() => void navigate('/', { replace: true })}
            onInvitationMissing={() => setIsSignUpRefused(true)}
          />
        ) : (
          <Loader size="md" role="status" />
        )}
      </div>
    </div>
  );
}
