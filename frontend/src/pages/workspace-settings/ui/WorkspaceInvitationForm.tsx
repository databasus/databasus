import { Alert, Button, Checkbox, TextInput } from '@mantine/core';
import { Copy } from 'lucide-react';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';

import {
  type AssignableWorkspaceRole,
  type CreatedWorkspaceInvitation,
  WORKSPACE_ROLE_LABEL_KEYS,
  workspaceInvitationApi,
} from '@/entities/workspaces';
import { useSessionMutation } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { translateApiError } from '@/shared/i18n';
import { BrowserClipboard } from '@/shared/lib/BrowserClipboard';
import { useFeedback } from '@/shared/lib/feedback';
import { FormValidator } from '@/shared/lib/FormValidator';
import { WrappingSelect } from '@/shared/ui';

interface Props {
  workspaceId: string;
  assignableRoles: AssignableWorkspaceRole[];
  // Email delivery needs both a mail server and DATABASUS_URL, which the emailed link points to.
  isEmailOffered: boolean;
  initialEmail?: string;
  initialRole: AssignableWorkspaceRole;
  onCreated: () => void;
  onClose: () => void;
}

const buildInvitationLink = (token: string) => `${window.location.origin}/invite#${token}`;

export function WorkspaceInvitationForm({
  workspaceId,
  assignableRoles,
  isEmailOffered,
  initialEmail,
  initialRole,
  onCreated,
  onClose,
}: Props) {
  const createInvitationMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof workspaceInvitationApi.createInvitation>) =>
      workspaceInvitationApi.createInvitation(...parameters),
  });

  const { t } = useTranslation();
  const notify = useFeedback();
  const isCurrent = useSessionGuard();
  const controlId = useId();

  const [temporaryName, setTemporaryName] = useState('');
  const [role, setRole] = useState(initialRole);
  const [isEmailSent, setIsEmailSent] = useState(isEmailOffered && !!initialEmail);
  const [email, setEmail] = useState(initialEmail ?? '');
  const [isNameError, setIsNameError] = useState(false);
  const [isEmailError, setIsEmailError] = useState(false);
  const [createdInvitation, setCreatedInvitation] = useState<CreatedWorkspaceInvitation>();
  const [sentEmail, setSentEmail] = useState<string>();

  const isCreating = createInvitationMutation.isPending;

  const handleCreate = async () => {
    const isNameMissing = temporaryName.trim() === '';
    const isEmailInvalid = isEmailSent && !FormValidator.isValidEmail(email);
    setIsNameError(isNameMissing);
    setIsEmailError(isEmailInvalid);
    if (isNameMissing || isEmailInvalid) return;

    try {
      const invitation = await createInvitationMutation.mutateAsync([
        {
          workspaceId,
          role,
          temporaryName: temporaryName.trim(),
          email: isEmailSent ? email : undefined,
        },
      ]);
      if (!isCurrent()) return;

      setCreatedInvitation(invitation);
      setSentEmail(isEmailSent ? email : undefined);
      onCreated();
    } catch (error: unknown) {
      if (!isCurrent()) return;

      notify({ kind: 'error', title: translateApiError(error, t) });
    }
  };

  const handleCopy = async (link: string) => {
    try {
      await BrowserClipboard.copyToClipboard(link);
      notify({ kind: 'success', title: t('common.messages.copiedToClipboard') });
    } catch {
      notify({ kind: 'error', title: t('workspaces.members.invitations.created.copyFailed') });
    }
  };

  return (
    <>
      {createdInvitation ? (
        <div className="py-2">
          <div className="mb-3 text-sm text-muted">
            {t('workspaces.members.invitations.created.shownOnce')}
          </div>

          <div className="mb-3 flex gap-2">
            <TextInput
              className="min-w-0 flex-1"
              readOnly
              aria-label={t('workspaces.members.invitations.created.link')}
              value={buildInvitationLink(createdInvitation.token)}
              onFocus={(event) => event.currentTarget.select()}
            />
            <Button
              leftSection={<Copy size="1em" className="inline-block shrink-0 align-middle" />}
              onClick={() => void handleCopy(buildInvitationLink(createdInvitation.token))}
            >
              {t('common.actions.copy')}
            </Button>
          </div>

          {createdInvitation.emailDelivery === 'SENT' && sentEmail && (
            <Alert color="success">
              {t('workspaces.members.invitations.created.emailSent', { email: sentEmail })}
            </Alert>
          )}
          {createdInvitation.emailDelivery === 'FAILED' && (
            <Alert color="warning">{t('workspaces.members.invitations.created.emailFailed')}</Alert>
          )}

          <div className="mt-5 flex justify-end">
            <Button variant="filled" onClick={onClose}>
              {t('common.actions.close')}
            </Button>
          </div>
        </div>
      ) : (
        <>
          <div className="py-2">
            <div className="mb-3 text-sm text-muted">
              {t('workspaces.members.invitations.dialog.hint')}
            </div>

            <div className="mb-3">
              <label htmlFor={controlId + 'name'} className="mb-1 block text-content">
                {t('workspaces.members.invitations.dialog.name')}
              </label>
              <TextInput
                id={controlId + 'name'}
                value={temporaryName}
                placeholder={t('workspaces.members.invitations.dialog.namePlaceholder')}
                onChange={(event) => {
                  setIsNameError(false);
                  setTemporaryName(event.currentTarget.value);
                }}
                error={
                  isNameError ? t('workspaces.members.invitations.dialog.nameRequired') : undefined
                }
              />
              <div className="mt-1 text-xs text-muted">
                {t('workspaces.members.invitations.dialog.nameHint')}
              </div>
            </div>

            <div>
              <div className="mb-1 text-content">{t('workspaces.members.fields.role')}</div>
              <WrappingSelect<AssignableWorkspaceRole>
                aria-label={t('workspaces.members.fields.role')}
                value={role}
                onChange={setRole}
                style={{ width: '100%' }}
                data={assignableRoles.map((assignableRole) => ({
                  label: t(WORKSPACE_ROLE_LABEL_KEYS[assignableRole]),
                  value: assignableRole,
                }))}
              />
            </div>

            {isEmailOffered && (
              <div className="mt-3">
                <Checkbox
                  label={t('workspaces.members.invitations.dialog.sendEmail')}
                  checked={isEmailSent}
                  onChange={(event) => {
                    setIsEmailError(false);
                    setIsEmailSent(event.currentTarget.checked);
                  }}
                />
                {isEmailSent && (
                  <div className="mt-3">
                    <label htmlFor={controlId + 'email'} className="mb-1 block text-content">
                      {t('workspaces.members.invitations.dialog.recipient')}
                    </label>
                    <TextInput
                      autoComplete="off"
                      data-1p-ignore
                      data-lpignore="true"
                      data-bwignore
                      data-form-type="other"
                      id={controlId + 'email'}
                      inputMode="email"
                      value={email}
                      placeholder={t('workspaces.members.fields.userPlaceholder')}
                      onChange={(event) => {
                        setIsEmailError(false);
                        setEmail(event.currentTarget.value.trim().toLowerCase());
                      }}
                      error={isEmailError ? t('users.validation.emailInvalid') : undefined}
                    />
                    <div className="mt-1 text-xs text-muted">
                      {t('workspaces.members.invitations.dialog.emailHint')}
                    </div>
                  </div>
                )}
              </div>
            )}
          </div>
          <div className="mt-5 flex flex-wrap justify-end gap-2">
            <Button onClick={onClose}>{t('common.actions.cancel')}</Button>
            <Button
              variant="filled"
              onClick={() => void handleCreate()}
              loading={isCreating}
              aria-busy={isCreating}
            >
              {t('workspaces.members.invitations.dialog.submit')}
            </Button>
          </div>
        </>
      )}
    </>
  );
}
