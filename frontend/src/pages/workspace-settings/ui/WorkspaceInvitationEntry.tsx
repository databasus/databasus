import { ActionIcon, Badge, Tooltip } from '@mantine/core';
import dayjs from 'dayjs';
import { Link2, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { WORKSPACE_ROLE_LABEL_KEYS, type WorkspaceInvitation } from '@/entities/workspaces';
import { useLocale } from '@/shared/i18n';
import { getUserShortTimeFormat } from '@/shared/time';
import { AnchoredConfirmation } from '@/shared/ui';

interface Props {
  invitation: WorkspaceInvitation;
  layout: 'row' | 'card';
  isRevocable: boolean;
  isRevoking: boolean;
  onRevoke: () => void;
}

export function WorkspaceInvitationEntry({
  invitation,
  layout,
  isRevocable,
  isRevoking,
  onRevoke,
}: Props) {
  const { t } = useTranslation();
  const { formatRelativeTime } = useLocale();
  const expiresAt = dayjs(invitation.expiresAt);

  const name = (
    <div className="flex min-w-0 items-center">
      <Link2 className="mr-2 inline-block shrink-0 align-middle text-muted" size="1em" />
      <div className="min-w-0 [overflow-wrap:anywhere]">
        <div className="font-medium">{invitation.temporaryName}</div>
        <div className="text-xs text-muted">{t('workspaces.members.invitations.mark')}</div>
      </div>
    </div>
  );
  const role = (
    <Badge
      variant="default"
      radius="sm"
      size="sm"
      styles={{ label: { textTransform: 'none', fontWeight: 400 } }}
    >
      {t(WORKSPACE_ROLE_LABEL_KEYS[invitation.role])}
    </Badge>
  );
  const expiry = (
    <div className="text-sm text-muted">
      <div>{expiresAt.format(getUserShortTimeFormat().format)}</div>
      <div className="text-xs text-muted">
        {t('workspaces.members.invitations.expires', { time: formatRelativeTime(expiresAt) })}
      </div>
    </div>
  );
  const revokeAction = isRevocable && (
    <AnchoredConfirmation
      title={t('workspaces.members.invitations.revoke.title')}
      description={t('workspaces.members.invitations.revoke.question', {
        name: invitation.temporaryName,
      })}
      onConfirm={onRevoke}
      confirmLabel={t('workspaces.members.invitations.revoke.confirm')}
      isConfirming={isRevoking}
    >
      <Tooltip label={t('workspaces.members.invitations.revoke.tooltip')}>
        <ActionIcon
          variant="subtle"
          size="xs"
          aria-label={t('workspaces.members.invitations.revoke.tooltip')}
          color="danger"
          loading={isRevoking}
          disabled={isRevoking}
          aria-busy={isRevoking}
        >
          <Trash2 size="1em" className="inline-block shrink-0 align-middle" />
        </ActionIcon>
      </Tooltip>
    </AnchoredConfirmation>
  );

  if (layout === 'card') {
    return (
      <div className="mb-3 rounded-lg border border-dashed border-border bg-surface p-3 shadow-sm">
        <div className="flex items-start justify-between gap-2">
          {name}
          {revokeAction}
        </div>
        <div className="mt-3 flex items-center justify-between gap-2">
          <div className="shrink-0">
            <div className="text-xs text-muted">{t('workspaces.members.fields.role')}</div>
            {role}
          </div>
          <div className="min-w-0 text-right">{expiry}</div>
        </div>
      </div>
    );
  }

  return (
    <tr>
      <td>{name}</td>
      <td>{role}</td>
      <td>{expiry}</td>
      <td>{revokeAction}</td>
    </tr>
  );
}
