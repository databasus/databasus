// @vitest-environment happy-dom
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import dayjs from 'dayjs';
import { HttpResponse, http } from 'msw';
import { describe, expect, it, vi } from 'vitest';

import type { InstanceSettings, User } from '@/entities/users';
import type { Workspace, WorkspaceInvitation, WorkspaceMember } from '@/entities/workspaces';
import { WorkspaceMembersComponent } from '@/pages/workspace-settings/ui/WorkspaceMembersComponent';
import { API_BASE_PATH, type ApiComponents } from '@/shared/api';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';
import { getUserShortTimeFormat } from '@/shared/time';

const mockServer = setUpMockApi();

const owner: User = {
  id: 'owner-id',
  email: 'owner@example.com',
  name: 'Owner',
  role: 'MEMBER',
  status: 'ACTIVE',
  isRootAdmin: false,
  createdAt: '2026-10-01T10:00:00Z',
  authenticatorAppConnectedAt: null,
  unusedRecoveryCodeCount: null,
};

const selectedWorkspace: Workspace = {
  id: 'workspace-id',
  name: 'Team',
  createdAt: '2026-10-01T10:00:00Z',
  currentUserRole: 'WORKSPACE_OWNER',
};

const buildMember = (email: string, role: WorkspaceMember['role']): WorkspaceMember => ({
  id: `${email}-member-id`,
  workspaceId: selectedWorkspace.id,
  userId: `${email}-user-id`,
  email,
  name: email.split('@')[0],
  role,
  createdAt: '2026-10-01T10:00:00Z',
});

const mockMemberList = (members: WorkspaceMember[]) =>
  mockServer.use(
    mockApi.get('/workspace-members', 200, { items: members }),
    mockApi.get('/workspace-invitations', 200, { items: [] }),
  );

// Records every addition the screen sends and answers it with the given response.
const mockAddition = (
  status: number,
  body: ApiComponents['schemas']['WorkspaceMember'] | ApiComponents['schemas']['Problem'],
) => {
  const sentAdditions: ApiComponents['schemas']['WorkspaceMemberAddition'][] = [];
  mockServer.use(
    http.post(`*${API_BASE_PATH}/workspace-members`, async ({ request }) => {
      sentAdditions.push(
        (await request.json()) as ApiComponents['schemas']['WorkspaceMemberAddition'],
      );

      return HttpResponse.json(body, { status });
    }),
  );

  return sentAdditions;
};

const openAddMemberDialog = async () => {
  await screen.findByText('owner@example.com');
  fireEvent.click(screen.getByRole('button', { name: 'Add' }));
};

const openInvitationForm = async () => {
  await openAddMemberDialog();
  const dialog = within(await screen.findByRole('dialog', { name: 'Add member' }));
  fireEvent.click(dialog.getByRole('radio', { name: 'Invite' }));

  return dialog;
};

const submitAddition = (email: string) => {
  fireEvent.change(screen.getByPlaceholderText('user@company.com'), {
    target: { value: email },
  });

  const addButtons = screen.getAllByRole('button', { name: /Add member/ });

  fireEvent.click(addButtons[addButtons.length - 1]);
};

describe('WorkspaceMembersComponent', () => {
  it('retains the acknowledged member when the refresh fails', async () => {
    const member = buildMember('newcomer@example.com', 'WORKSPACE_MEMBER');
    mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
    const additions = mockAddition(201, member);
    renderScreen(<WorkspaceMembersComponent selectedWorkspace={selectedWorkspace} user={owner} />);
    await openAddMemberDialog();

    mockServer.use(mockApi.get('/workspace-members', 500, buildProblem('internal', 500)));

    submitAddition(member.email);
    await screen.findByText('An internal server error occurred. Please try again later.');

    const table = within(screen.getByRole('table', { hidden: true }));
    expect(table.getByText(member.email)).toBeTruthy();
    expect(table.getByText(owner.email)).toBeTruthy();
    expect(additions).toHaveLength(1);
    expect(screen.queryByRole('dialog', { name: 'Add member' })).toBeNull();
  });

  it.each([320, 1280])(
    'submits member removal once when its response is pending at width %i',
    async (width) => {
      const previousWidth = window.innerWidth;
      Object.defineProperty(window, 'innerWidth', { configurable: true, value: width });
      const colleague = buildMember('colleague@example.com', 'WORKSPACE_MEMBER');
      const removal = mockApi.pending('delete', '/workspace-members/{memberId}');
      mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER'), colleague]);
      mockServer.use(removal.handler);
      const { user: interaction } = renderScreen(
        <WorkspaceMembersComponent selectedWorkspace={selectedWorkspace} user={owner} />,
      );

      try {
        await screen.findByText(colleague.email);
        await interaction.click(screen.getByRole('button', { name: 'Remove member' }));
        const confirm = await screen.findByRole('button', { name: 'Remove' });
        await interaction.click(confirm);
        await waitFor(() =>
          expect(
            mockServer.getRequests().filter((request) => request.method === 'DELETE'),
          ).toHaveLength(1),
        );

        expect((confirm as HTMLButtonElement).disabled).toBe(true);
        await interaction.click(confirm);
        fireEvent.click(confirm);

        expect(
          mockServer.getRequests().filter((request) => request.method === 'DELETE'),
        ).toHaveLength(1);

        removal.respond(new HttpResponse(null, { status: 204 }));
        await waitFor(() => expect(screen.queryByText(colleague.email)).toBeNull());

        expect(
          mockServer.getRequests().filter((request) => request.method === 'DELETE'),
        ).toHaveLength(1);
      } finally {
        removal.cancel();
        Object.defineProperty(window, 'innerWidth', { configurable: true, value: previousWidth });
      }
    },
  );

  it.each(['ADMIN', 'MEMBER'] as const)(
    'associates the visible email label with the control when the user role is %s',
    async (role) => {
      mockMemberList([buildMember('owner@example.com', 'WORKSPACE_OWNER')]);
      renderScreen(
        <WorkspaceMembersComponent
          selectedWorkspace={selectedWorkspace}
          user={{ ...owner, role }}
        />,
      );
      await openAddMemberDialog();
      const dialog = within(screen.getByRole('dialog', { name: 'Add member' }));

      const emailControl = dialog.getByRole(role === 'ADMIN' ? 'combobox' : 'textbox', {
        name: 'User',
      });
      const userLabel = dialog.getByText('User', { selector: 'label' });

      expect(emailControl.id).toBeTruthy();
      expect(userLabel.getAttribute('for')).toBe(emailControl.id);
      expect(dialog.getByLabelText('User', { exact: true })).toBe(emailControl);
      expect(document.querySelectorAll(`[id="${emailControl.id}"]`)).toHaveLength(1);
    },
  );

  it('adds an existing user with the selected role when the address has an account', async () => {
    mockMemberList([buildMember('owner@example.com', 'WORKSPACE_OWNER')]);
    const sentAdditions = mockAddition(
      201,
      buildMember('colleague@example.com', 'WORKSPACE_MEMBER'),
    );
    renderScreen(<WorkspaceMembersComponent selectedWorkspace={selectedWorkspace} user={owner} />);
    await openAddMemberDialog();

    submitAddition('colleague@example.com');

    expect(await screen.findByText('Member added successfully')).toBeTruthy();
    expect(sentAdditions).toEqual([
      { workspaceId: 'workspace-id', email: 'colleague@example.com', role: 'WORKSPACE_MEMBER' },
    ]);
  });

  it('keeps the dialog open and names the address field when the address has no account', async () => {
    mockMemberList([buildMember('owner@example.com', 'WORKSPACE_OWNER')]);
    mockAddition(404, buildProblem('user_not_found', 404));
    renderScreen(<WorkspaceMembersComponent selectedWorkspace={selectedWorkspace} user={owner} />);
    await openAddMemberDialog();

    submitAddition('newcomer@example.com');

    const feedback = await screen.findByText('No account has this email address.');
    const dialog = within(screen.getByRole('dialog', { name: 'Add member' }));
    const emailControl = dialog.getByRole('textbox', { name: 'User' });
    expect(emailControl.getAttribute('aria-invalid')).toBe('true');
    expect(emailControl.getAttribute('aria-describedby')?.split(' ')).toContain(feedback.id);
  });

  it('shows the translated refusal when the user is already a member', async () => {
    mockMemberList([buildMember('owner@example.com', 'WORKSPACE_OWNER')]);
    mockAddition(409, buildProblem('already_member', 409));
    renderScreen(<WorkspaceMembersComponent selectedWorkspace={selectedWorkspace} user={owner} />);
    await openAddMemberDialog();

    submitAddition('owner@example.com');

    expect(await screen.findByText('This user is already a member of the workspace.')).toBeTruthy();
  });

  it('offers no owner role when a role is selected for a new member', async () => {
    mockMemberList([buildMember('owner@example.com', 'WORKSPACE_OWNER')]);
    renderScreen(<WorkspaceMembersComponent selectedWorkspace={selectedWorkspace} user={owner} />);
    await openAddMemberDialog();

    fireEvent.click(screen.getByRole('combobox', { name: 'Role' }));

    await waitFor(() =>
      expect(getOfferedRoleLabels()).toEqual(expect.arrayContaining(['Viewer', 'Member', 'Admin'])),
    );
    expect(getOfferedRoleLabels()).not.toContain('Owner');
  });

  const getOfferedRoleLabels = () =>
    screen.getAllByRole('option').map((option) => option.textContent);

  it.each([false, true])(
    'shows the acknowledged member role when a role change is refused=%s',
    async (isRefused) => {
      const colleague = buildMember('colleague@example.com', 'WORKSPACE_MEMBER');
      mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER'), colleague]);
      mockServer.use(
        isRefused
          ? mockApi.put(
              '/workspace-members/{memberId}',
              403,
              buildProblem('permission_denied', 403),
            )
          : mockApi.put('/workspace-members/{memberId}', 200, {
              ...colleague,
              role: 'WORKSPACE_VIEWER',
            }),
      );
      const { user: interaction } = renderScreen(
        <WorkspaceMembersComponent selectedWorkspace={selectedWorkspace} user={owner} />,
      );
      const row = (await screen.findByText(colleague.email)).closest('tr')!;

      await interaction.click(within(row).getByRole('combobox', { name: 'Role' }));
      await interaction.click(await screen.findByRole('option', { name: 'Viewer' }));

      await screen.findByText(
        isRefused ? 'You do not have permission to do this.' : 'Member role updated successfully',
      );
      const request = mockServer.getRequests().find((request) => request.method === 'PUT')!;

      expect(decodeURIComponent(new URL(request.url).pathname)).toBe(
        `/api/v1/workspace-members/${colleague.id}`,
      );
      expect(await request.json()).toEqual({ role: 'WORKSPACE_VIEWER' });
      expect(within(row).getByRole('combobox', { name: 'Role' }).textContent).toBe(
        isRefused ? 'Member' : 'Viewer',
      );
      expect(screen.getByText(owner.email)).toBeTruthy();
    },
  );

  it.each([false, true])(
    'removes only the acknowledged member when removal is refused=%s',
    async (isRefused) => {
      const colleague = buildMember('colleague@example.com', 'WORKSPACE_MEMBER');
      mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER'), colleague]);
      mockServer.use(
        isRefused
          ? mockApi.delete(
              '/workspace-members/{memberId}',
              403,
              buildProblem('permission_denied', 403),
            )
          : mockApi.delete('/workspace-members/{memberId}', 204, undefined),
      );
      const { user: interaction } = renderScreen(
        <WorkspaceMembersComponent selectedWorkspace={selectedWorkspace} user={owner} />,
      );
      const row = (await screen.findByText(colleague.email)).closest('tr')!;

      await interaction.click(within(row).getByRole('button', { name: 'Remove member' }));
      await interaction.click(await screen.findByRole('button', { name: 'Remove' }));

      await screen.findByText(
        isRefused
          ? 'You do not have permission to do this.'
          : 'Member "colleague@example.com" removed successfully',
      );
      const request = mockServer.getRequests().find((request) => request.method === 'DELETE')!;

      expect(decodeURIComponent(new URL(request.url).pathname)).toBe(
        `/api/v1/workspace-members/${colleague.id}`,
      );
      expect(screen.queryByText(colleague.email) !== null).toBe(isRefused);
      expect(screen.getByText(owner.email)).toBeTruthy();
    },
  );

  it.each(['WORKSPACE_OWNER', 'WORKSPACE_ADMIN'] as const)(
    'limits member controls when the current workspace role is %s',
    async (role) => {
      const workspaceOwner = {
        ...buildMember('workspace-owner@example.com', 'WORKSPACE_OWNER'),
        userId: 'workspace-owner',
      };
      const currentMember = { ...buildMember(owner.email, role), userId: owner.id };
      const administrator = buildMember('administrator@example.com', 'WORKSPACE_ADMIN');
      const colleague = buildMember('colleague@example.com', 'WORKSPACE_MEMBER');
      mockMemberList([workspaceOwner, currentMember, administrator, colleague]);

      const { user: interaction } = renderScreen(
        <WorkspaceMembersComponent
          selectedWorkspace={{ ...selectedWorkspace, currentUserRole: role }}
          user={owner}
        />,
      );
      await screen.findByText(colleague.email);
      const controlsFor = (email: string) => within(screen.getByText(email).closest('tr')!);

      for (const email of [workspaceOwner.email, currentMember.email]) {
        expect(controlsFor(email).queryByRole('combobox')).toBeNull();
        expect(controlsFor(email).queryByRole('button', { name: 'Remove member' })).toBeNull();
      }

      if (role === 'WORKSPACE_ADMIN') {
        expect(controlsFor(administrator.email).queryByRole('combobox')).toBeNull();
        expect(
          controlsFor(administrator.email).queryByRole('button', { name: 'Remove member' }),
        ).toBeNull();
      } else expect(controlsFor(administrator.email).getByRole('combobox')).toBeTruthy();

      await interaction.click(controlsFor(colleague.email).getByRole('combobox', { name: 'Role' }));
      await screen.findByRole('option', { name: 'Viewer' });
      const offered = getOfferedRoleLabels();

      expect(offered).not.toContain('Owner');
      expect(offered.includes('Admin')).toBe(role === 'WORKSPACE_OWNER');
    },
  );

  it.each([320, 1280])(
    'distinguishes failed membership loading from an accepted empty list when width is %s',
    async (width) => {
      vi.spyOn(window, 'innerWidth', 'get').mockReturnValue(width);
      mockServer.use(
        mockApi.get('/workspace-members', 500, buildProblem('internal', 500)),
        mockApi.get('/workspace-invitations', 200, { items: [] }),
      );
      const view = renderScreen(
        <WorkspaceMembersComponent selectedWorkspace={selectedWorkspace} user={owner} />,
      );
      const retry = await screen.findByRole('button', { name: 'Retry' });

      expect(screen.queryAllByText('No members found')).toHaveLength(0);
      expect(screen.queryByRole('table')).toBeNull();

      mockMemberList([]);

      await view.user.click(retry);

      await screen.findAllByText('No members found');

      expect(screen.queryByRole('button', { name: 'Retry' })).toBeNull();
    },
  );
});

const instanceSettings: InstanceSettings = {
  isAllowExternalRegistrations: false,
  isAllowMemberInvitations: true,
  isMemberAllowedToCreateWorkspaces: true,
  twoFactorRequirement: 'OFF',
  isEmailConfigured: true,
  installationType: 'server-x64-docker',
  isPublicUrlConfigured: true,
};

const buildInvitation = (temporaryName: string, role: WorkspaceInvitation['role']) => ({
  id: `${temporaryName}-invitation-id`,
  workspaceId: selectedWorkspace.id,
  role,
  temporaryName,
  createdAt: '2026-12-05T10:00:00Z',
  expiresAt: '2026-12-08T10:00:00Z',
});

const renderMembers = (
  options: { user?: User; workspace?: Workspace; settings?: InstanceSettings } = {},
) =>
  renderScreen(
    <WorkspaceMembersComponent
      selectedWorkspace={options.workspace ?? selectedWorkspace}
      user={options.user ?? owner}
      instanceSettings={options.settings ?? instanceSettings}
    />,
  );

const getInvitationRequests = () =>
  mockServer
    .getRequests()
    .filter((request) => new URL(request.url).pathname.endsWith('/workspace-invitations'));

const createInvitationThroughDialog = async (
  response: ApiComponents['schemas']['CreatedWorkspaceInvitation'],
  email?: string,
) => {
  mockServer.use(mockApi.post('/workspace-invitations', 201, response));
  const dialog = await openInvitationForm();
  fireEvent.change(dialog.getByRole('textbox', { name: 'Temporary name' }), {
    target: { value: 'Guest' },
  });
  if (email !== undefined) {
    fireEvent.click(dialog.getByRole('checkbox', { name: 'Send the invitation by email' }));
    fireEvent.change(dialog.getByRole('textbox', { name: 'Recipient' }), {
      target: { value: email },
    });
  }
  fireEvent.click(dialog.getByRole('button', { name: 'Create link' }));

  return within(await screen.findByRole('dialog', { name: 'Invitation link' }));
};

describe('WorkspaceMembersComponent invitations', () => {
  it('lists live invitations after the members with the mark, temporary name, role and expiry', async () => {
    mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
    mockServer.use(
      mockApi.get('/workspace-invitations', 200, {
        items: [buildInvitation('Guest', 'WORKSPACE_VIEWER')],
      }),
    );

    renderMembers();

    const invitationRow = (await screen.findByText('Guest')).closest('tr');
    expect(invitationRow).not.toBeNull();
    const row = within(invitationRow as HTMLElement);
    expect(row.getByText('Invitation')).toBeTruthy();
    expect(row.getByText('Viewer')).toBeTruthy();
    const expiresAt = dayjs('2026-12-08T10:00:00Z');
    expect(row.getByText(expiresAt.format(getUserShortTimeFormat().format))).toBeTruthy();
    expect(row.getByText(/^Expires /).textContent).not.toContain(expiresAt.format('YYYY'));
  });

  it('revokes an invitation after confirmation and drops its row', async () => {
    const invitation = buildInvitation('Guest', 'WORKSPACE_MEMBER');
    mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
    mockServer.use(mockApi.get('/workspace-invitations', 200, { items: [invitation] }));
    mockServer.use(
      http.delete(`*${API_BASE_PATH}/workspace-invitations/:workspaceInvitationId`, () => {
        mockServer.use(mockApi.get('/workspace-invitations', 200, { items: [] }));

        return new HttpResponse(null, { status: 204 });
      }),
    );
    const { user: interaction } = renderMembers();

    await screen.findByText('Guest');
    await interaction.click(screen.getByRole('button', { name: 'Revoke invitation' }));
    await interaction.click(await screen.findByRole('button', { name: 'Revoke' }));

    await waitFor(() => expect(screen.queryByText('Guest')).toBeNull());
    expect(await screen.findByText('Invitation revoked')).toBeTruthy();
    expect(
      mockServer
        .getRequests()
        .some(
          (request) =>
            request.method === 'DELETE' &&
            new URL(request.url).pathname.endsWith(`/workspace-invitations/${invitation.id}`),
        ),
    ).toBe(true);
  });

  it('neither reads invitations nor offers an invitation to a viewer', async () => {
    mockMemberList([buildMember(owner.email, 'WORKSPACE_VIEWER')]);

    renderMembers({ workspace: { ...selectedWorkspace, currentUserRole: 'WORKSPACE_VIEWER' } });

    await screen.findByText('owner@example.com');
    expect(screen.queryByRole('button', { name: 'Add' })).toBeNull();
    expect(getInvitationRequests()).toHaveLength(0);
  });

  it('creates an invitation and shows its link once with a copy button', async () => {
    mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
    renderMembers();

    const createdDialog = await createInvitationThroughDialog({
      ...buildInvitation('Guest', 'WORKSPACE_MEMBER'),
      token: 'secret-token',
    });

    expect(
      createdDialog.getByRole<HTMLInputElement>('textbox', { name: 'Invitation link' }).value,
    ).toBe(`${window.location.origin}/invite#secret-token`);
    expect(createdDialog.getByRole('button', { name: 'Copy' })).toBeTruthy();

    const creation = getInvitationRequests().find((request) => request.method === 'POST');
    expect(await creation?.json()).toEqual({
      workspaceId: 'workspace-id',
      role: 'WORKSPACE_MEMBER',
      temporaryName: 'Guest',
    });
  });

  it('sends the email address and asks to forward the link when the email was not sent', async () => {
    mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
    renderMembers();

    const createdDialog = await createInvitationThroughDialog(
      {
        ...buildInvitation('Guest', 'WORKSPACE_MEMBER'),
        token: 'secret-token',
        emailDelivery: 'FAILED',
      },
      'guest@example.com',
    );

    expect(
      createdDialog.getByText('The email could not be sent. Send the link yourself.'),
    ).toBeTruthy();

    const creation = getInvitationRequests().find((request) => request.method === 'POST');
    expect(await creation?.json()).toMatchObject({ email: 'guest@example.com' });
  });

  it.each([
    { isEmailConfigured: true, isPublicUrlConfigured: true, isOffered: true },
    { isEmailConfigured: false, isPublicUrlConfigured: true, isOffered: false },
    { isEmailConfigured: true, isPublicUrlConfigured: false, isOffered: false },
  ])(
    'offers the email checkbox only with a mail server and DATABASUS_URL: %o',
    async ({ isEmailConfigured, isPublicUrlConfigured, isOffered }) => {
      mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
      renderMembers({
        settings: { ...instanceSettings, isEmailConfigured, isPublicUrlConfigured },
      });

      const dialog = await openInvitationForm();

      expect(
        dialog.queryByRole('checkbox', { name: 'Send the invitation by email' }) !== null,
      ).toBe(isOffered);
    },
  );

  it.each([
    { isAllowMemberInvitations: true, isOffered: true },
    { isAllowMemberInvitations: false, isOffered: false },
  ])(
    'suggests an invitation link for an unknown address only when the user may invite: %o',
    async ({ isAllowMemberInvitations, isOffered }) => {
      mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
      mockAddition(404, buildProblem('user_not_found', 404));
      renderMembers({ settings: { ...instanceSettings, isAllowMemberInvitations } });
      await openAddMemberDialog();

      submitAddition('newcomer@example.com');

      const dialog = within(screen.getByRole('dialog', { name: 'Add member' }));
      if (isOffered) {
        expect(await dialog.findByText(/^No user found\./)).toBeTruthy();
        expect(dialog.queryByText('No account has this email address.')).toBeNull();
      } else {
        expect(await dialog.findByText('No account has this email address.')).toBeTruthy();
      }
      expect(dialog.queryByRole('button', { name: 'Invite by link' }) !== null).toBe(isOffered);
      expect(dialog.getByRole<HTMLButtonElement>('button', { name: 'Add member' }).disabled).toBe(
        true,
      );
      expect(dialog.queryByRole('radio', { name: 'Invite' }) !== null).toBe(isOffered);
    },
  );

  it('fills in the address of the user an instance admin picks from the search', async () => {
    const colleague: User = {
      ...owner,
      id: 'colleague-id',
      name: 'Colleague',
      email: 'colleague@example.com',
    };
    mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
    mockServer.use(mockApi.get('/users', 200, { items: [colleague] }));
    const { user: interaction } = renderMembers({ user: { ...owner, role: 'ADMIN' } });
    await openAddMemberDialog();
    const dialog = within(await screen.findByRole('dialog', { name: 'Add member' }));

    await interaction.type(dialog.getByRole('combobox', { name: 'User' }), 'coll');
    await interaction.click(
      await screen.findByRole('option', { name: 'Colleague (colleague@example.com)' }),
    );

    expect(dialog.getByRole<HTMLInputElement>('combobox', { name: 'User' }).value).toBe(
      'colleague@example.com',
    );
    await waitFor(() =>
      expect(dialog.getByRole<HTMLButtonElement>('button', { name: 'Add member' }).disabled).toBe(
        false,
      ),
    );
    expect(dialog.queryByRole('button', { name: 'Invite by link' })).toBeNull();
  });

  it('enables adding again once the unknown address is edited', async () => {
    mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
    mockAddition(404, buildProblem('user_not_found', 404));
    renderMembers();
    await openAddMemberDialog();
    const dialog = within(await screen.findByRole('dialog', { name: 'Add member' }));

    submitAddition('newcomer@example.com');
    await dialog.findByRole('button', { name: 'Invite by link' });
    fireEvent.change(dialog.getByRole('textbox', { name: 'User' }), {
      target: { value: 'colleague@example.com' },
    });

    expect(dialog.getByRole<HTMLButtonElement>('button', { name: 'Add member' }).disabled).toBe(
      false,
    );
    expect(dialog.queryByText(/^No user found\./)).toBeNull();
  });

  it('suggests an invitation while an instance admin types an address no user matches', async () => {
    mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
    mockServer.use(mockApi.get('/users', 200, { items: [] }));
    const { user: interaction } = renderMembers({ user: { ...owner, role: 'ADMIN' } });
    await openAddMemberDialog();
    const dialog = within(await screen.findByRole('dialog', { name: 'Add member' }));

    await interaction.type(dialog.getByRole('combobox', { name: 'User' }), 'nobody');

    const suggestion = await dialog.findByRole('button', { name: 'Invite by link' });
    expect(dialog.getByRole<HTMLButtonElement>('button', { name: 'Add member' }).disabled).toBe(
      true,
    );
    await interaction.click(suggestion);
    expect(dialog.getByRole<HTMLInputElement>('radio', { name: 'Invite' }).checked).toBe(true);
  });

  it('switches to the invitation link with the unknown address and the chosen role', async () => {
    mockMemberList([buildMember(owner.email, 'WORKSPACE_OWNER')]);
    mockAddition(404, buildProblem('user_not_found', 404));
    const { user: interaction } = renderMembers({
      settings: { ...instanceSettings, isEmailConfigured: true, isPublicUrlConfigured: true },
    });
    await openAddMemberDialog();
    const dialog = within(await screen.findByRole('dialog', { name: 'Add member' }));
    await interaction.click(dialog.getByRole('combobox', { name: 'Role' }));
    await interaction.click(await screen.findByRole('option', { name: 'Viewer' }));

    submitAddition('newcomer@example.com');
    await interaction.click(await dialog.findByRole('button', { name: 'Invite by link' }));

    expect(dialog.getByRole<HTMLInputElement>('radio', { name: 'Invite' }).checked).toBe(true);
    expect(
      dialog.getByRole<HTMLInputElement>('checkbox', { name: 'Send the invitation by email' })
        .checked,
    ).toBe(true);
    expect(dialog.getByRole<HTMLInputElement>('textbox', { name: 'Recipient' }).value).toBe(
      'newcomer@example.com',
    );
    expect(dialog.getByRole('combobox', { name: 'Role' }).textContent).toBe('Viewer');
  });
});
