// @vitest-environment happy-dom
import { fireEvent, screen, waitFor } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { Route, Routes } from 'react-router';
import { afterAll, beforeEach, describe, expect, it, vi } from 'vitest';

import { InvitationPage } from '@/pages/auth/ui/InvitationPage';
import { getSessionSnapshot } from '@/shared/auth';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';

vi.hoisted(() => {
  vi.stubEnv('VITE_GOOGLE_CLIENT_ID', 'google-client');
  vi.stubEnv('VITE_GITHUB_CLIENT_ID', 'github-client');
});
afterAll(() => vi.unstubAllEnvs());

const server = setUpMockApi();
const INVITATION_TOKEN = 'invitation-token';

const openInvitationLink = (token: string) => {
  window.history.replaceState(null, '', `/invite#${token}`);
  renderScreen(
    <Routes>
      <Route path="/invite" element={<InvitationPage />} />
      <Route path="/" element={<div>Application root</div>} />
    </Routes>,
    { route: '/invite' },
  );
};

const getApiRequests = () =>
  server.getRequests().filter((request) => new URL(request.url).pathname.startsWith('/api/'));

const fillRegistration = (email: string) => {
  fireEvent.change(screen.getByRole('textbox', { name: 'Your email' }), {
    target: { value: email },
  });
  fireEvent.change(screen.getByLabelText('Password', { selector: 'input' }), {
    target: { value: 'registration-password' },
  });
  fireEvent.change(screen.getByLabelText('Confirm password', { selector: 'input' }), {
    target: { value: 'registration-password' },
  });
  fireEvent.click(screen.getByRole('button', { name: 'Sign up' }));
};

describe('InvitationPage', () => {
  beforeEach(() => {
    server.use(
      http.get('https://api.github.com/repos/databasus/databasus', () =>
        HttpResponse.json({ stargazers_count: 1 }),
      ),
      mockApi.post('/workspace-invitation-checks', 200, {
        workspaceName: 'Billing',
        temporaryName: 'Guest',
      }),
    );
  });

  it('shows the sign-up form with the workspace and temporary name and no provider buttons', async () => {
    openInvitationLink(INVITATION_TOKEN);

    expect(await screen.findByText('Join the Billing workspace')).toBeTruthy();
    expect(screen.getByRole<HTMLInputElement>('textbox', { name: 'Your name' }).value).toBe(
      'Guest',
    );
    expect(screen.queryByRole('button', { name: /Google/ })).toBeNull();
    expect(screen.queryByRole('button', { name: /GitHub/ })).toBeNull();
    expect(await getApiRequests()[0].json()).toEqual({ token: INVITATION_TOKEN });
  });

  it('removes the token from the address bar', async () => {
    openInvitationLink(INVITATION_TOKEN);

    await screen.findByText('Join the Billing workspace');
    expect(window.location.hash).toBe('');
    expect(window.location.pathname).toBe('/invite');
  });

  it('warns that the invitation is not found or expired and shows no form for a dead link', async () => {
    server.use(
      mockApi.post('/workspace-invitation-checks', 404, buildProblem('invitation_not_found', 404)),
    );

    openInvitationLink(INVITATION_TOKEN);

    expect(await screen.findByText('Invitation not found or expired')).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Sign up' })).toBeNull();
  });

  it('warns without a request when the link has no token', async () => {
    openInvitationLink('');

    expect(await screen.findByText('Invitation not found or expired')).toBeTruthy();
    expect(getApiRequests()).toHaveLength(0);
  });

  it('signs up with the token and enters the application', async () => {
    server.use(
      mockApi.post('/users', 201, {
        token: 'new-session',
        userId: 'invited-user',
        email: 'invited@example.com',
      }),
    );
    openInvitationLink(INVITATION_TOKEN);
    await screen.findByText('Join the Billing workspace');

    fillRegistration('invited@example.com');

    expect(await screen.findByText('Application root')).toBeTruthy();
    expect(getSessionSnapshot().token).toBe('new-session');
    const signUpRequest = getApiRequests().find((request) =>
      new URL(request.url).pathname.endsWith('/users'),
    );
    expect(await signUpRequest?.json()).toMatchObject({
      email: 'invited@example.com',
      name: 'Guest',
      invitationToken: INVITATION_TOKEN,
    });
  });

  it('replaces the form with the warning when the link dies before the sign-up', async () => {
    server.use(mockApi.post('/users', 404, buildProblem('invitation_not_found', 404)));
    openInvitationLink(INVITATION_TOKEN);
    await screen.findByText('Join the Billing workspace');

    fillRegistration('late@example.com');

    expect(await screen.findByText('Invitation not found or expired')).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Sign up' })).toBeNull();
    expect(getSessionSnapshot().token).toBeUndefined();
  });

  it('keeps the form and marks the email field when the address is taken', async () => {
    server.use(mockApi.post('/users', 409, buildProblem('email_taken', 409)));
    openInvitationLink(INVITATION_TOKEN);
    await screen.findByText('Join the Billing workspace');

    fillRegistration('taken@example.com');

    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: 'Your email' }).getAttribute('aria-invalid')).toBe(
        'true',
      ),
    );
    expect(screen.getByText('This email address is already in use.')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Sign up' })).toBeTruthy();
    expect(getSessionSnapshot().token).toBeUndefined();
  });
});
