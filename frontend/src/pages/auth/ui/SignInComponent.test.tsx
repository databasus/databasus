import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterAll, describe, expect, it, vi } from 'vitest';

import { userApi } from '@/entities/users';
import { SignInComponent } from '@/pages/auth/ui/SignInComponent';
// @vitest-environment happy-dom
import { getSessionSnapshot } from '@/shared/auth';
import { DICTIONARIES, useLocale } from '@/shared/i18n';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { releaseAndSettle } from '@/shared/lib/test/releaseAndSettle';
import { renderScreen } from '@/shared/lib/test/renderScreen';

vi.hoisted(() => {
  vi.stubEnv('VITE_IS_EMAIL_CONFIGURED', 'true');
  vi.stubEnv('VITE_GOOGLE_CLIENT_ID', 'google-client');
  vi.stubEnv('VITE_GITHUB_CLIENT_ID', 'github-client');
});
afterAll(() => vi.unstubAllEnvs());

const mockServer = setUpMockApi();

const submitPasswordSignIn = async () => {
  const user = userEvent.setup();
  await user.type(screen.getByRole('textbox', { name: 'Your email' }), 'owner@example.com');
  await user.type(screen.getByLabelText('Password', { selector: 'input' }), 'correct-password');
  await user.click(screen.getByRole('button', { name: 'Sign in' }));
};

const findFeedback = (message: string) => {
  const text = message.replace(/<\/?docsLink>/g, '');
  return screen.findByText(
    (_, element) =>
      element?.textContent === text &&
      !Array.from(element.children).some((child) => child.textContent === text),
  );
};

const getRefusalMessage = (locale: 'en' | 'ru', code: string) =>
  code === 'email_not_found'
    ? DICTIONARIES[locale].users.signIn.emailNotFound
    : DICTIONARIES[locale].errors[
        code === 'password_incorrect' ? 'passwordIncorrect' : 'passwordNotSet'
      ];

function LocaleSwitch() {
  const { setLocale } = useLocale();
  return <button onClick={() => setLocale('ru')}>Switch language</button>;
}

describe('SignInComponent', () => {
  it.each([false, true])(
    'stores the session when password sign-in completes with root replay=%s',
    async (isStrictMode) => {
      mockServer.use(
        mockApi.post('/sessions', 200, {
          outcome: 'COMPLETED',
          userId: 'owner-id',
        }),
      );
      const onCodeRequired = vi.fn();
      renderScreen(<SignInComponent onCodeRequired={onCodeRequired} />, { isStrictMode });

      await submitPasswordSignIn();

      await waitFor(() => expect(getSessionSnapshot().userId).toBe('owner-id'));
      expect(onCodeRequired).not.toHaveBeenCalled();
    },
  );

  it('keeps no session credential in browser storage after sign-in completes', async () => {
    mockServer.use(mockApi.post('/sessions', 200, { outcome: 'COMPLETED', userId: 'owner-id' }));
    localStorage.setItem('databasus_user_token', 'old-bearer');
    renderScreen(<SignInComponent />);

    await submitPasswordSignIn();
    await waitFor(() => expect(getSessionSnapshot().userId).toBe('owner-id'));

    const storedEntries = [localStorage, sessionStorage].flatMap((storage) =>
      Array.from({ length: storage.length }, (_, index) => storage.key(index) ?? ''),
    );
    expect(storedEntries.filter((key) => /token/i.test(key))).toEqual([]);
    expect(localStorage.getItem('databasus_user_id')).toBe('owner-id');
    expect(document.cookie).toBe('');
  });

  it('asks for the emailed code when the instance requires a second factor', async () => {
    mockServer.use(
      mockApi.post('/sessions', 200, {
        outcome: 'CODE_REQUIRED',
        pendingSignInId: 'pending-sign-in-id',
        email: 'owner@example.com',
      }),
    );
    const onCodeRequired = vi.fn();
    renderScreen(<SignInComponent onCodeRequired={onCodeRequired} />);

    await submitPasswordSignIn();

    await waitFor(() =>
      expect(onCodeRequired).toHaveBeenCalledWith({
        pendingSignInId: 'pending-sign-in-id',
        email: 'owner@example.com',
      }),
    );
  });

  it('shows the incorrect password beside the password field when sign-in is refused', async () => {
    mockServer.use(mockApi.post('/sessions', 401, buildProblem('password_incorrect', 401)));
    renderScreen(<SignInComponent />);

    await submitPasswordSignIn();

    expect(await screen.findByText('The password is incorrect.')).toBeTruthy();
  });

  it('keeps the entered values and sends one request when the password is refused', async () => {
    mockServer.use(mockApi.post('/sessions', 401, buildProblem('password_incorrect', 401)));
    renderScreen(<SignInComponent />);

    await submitPasswordSignIn();

    await screen.findByText('The password is incorrect.');
    expect(screen.getByPlaceholderText<HTMLInputElement>('your@email.com').value).toBe(
      'owner@example.com',
    );
    expect(screen.getByPlaceholderText<HTMLInputElement>('********').value).toBe(
      'correct-password',
    );
    expect(mockServer.getRequests()).toHaveLength(1);
    expect(getSessionSnapshot().userId).toBeUndefined();
  });

  it.each([
    ['email_not_found', 'Your email'],
    ['password_incorrect', 'Password'],
  ] as const)('marks the affected field when the refusal is %s', async (code, label) => {
    mockServer.use(mockApi.post('/sessions', 401, buildProblem(code, 401)));
    renderScreen(<SignInComponent />);

    await submitPasswordSignIn();

    const feedback = await findFeedback(getRefusalMessage('en', code));
    const input = screen.getByLabelText(label, { selector: 'input' });
    expect(input.getAttribute('aria-invalid')).toBe('true');
    expect(input.getAttribute('aria-describedby')?.split(' ')).toContain(feedback.id);
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it.each([
    ['email_not_found', true],
    ['password_incorrect', false],
  ] as const)(
    'links to finding the account email only when the refusal is %s: %s',
    async (code, isOffered) => {
      mockServer.use(mockApi.post('/sessions', 401, buildProblem(code, 401)));
      renderScreen(<SignInComponent />);

      await submitPasswordSignIn();

      await findFeedback(getRefusalMessage('en', code));
      const link = screen.queryByRole('link', { name: 'find your account' });
      expect(link?.getAttribute('href') ?? null).toBe(
        isOffered ? 'https://databasus.com/password/#list-admins' : null,
      );
    },
  );

  it('opens the account email guidance in the interface language after a language change', async () => {
    mockServer.use(mockApi.post('/sessions', 401, buildProblem('email_not_found', 401)));
    const { user } = renderScreen(
      <>
        <SignInComponent />
        <LocaleSwitch />
      </>,
    );
    await submitPasswordSignIn();
    await screen.findByRole('link', { name: 'find your account' });

    await user.click(screen.getByRole('button', { name: 'Switch language' }));

    expect(
      (await screen.findByRole('link', { name: 'узнайте, как найти аккаунт' })).getAttribute(
        'href',
      ),
    ).toBe('https://databasus.com/ru/password/#list-admins');
  });

  it.each([
    ['password_not_set', 'passwordNotSet', 401],
    ['password_not_set_google', 'passwordNotSetGoogle', 401],
    ['password_not_set_github', 'passwordNotSetGithub', 401],
    ['password_not_set_google_github', 'passwordNotSetGoogleGithub', 401],
    ['user_deactivated', 'userDeactivated', 403],
  ] as const)('explains the next step when the refusal is %s', async (code, key, status) => {
    const navigate = vi.spyOn(window.location, 'assign').mockImplementation(() => {});
    mockServer.use(mockApi.post('/sessions', status, buildProblem(code, status)));
    renderScreen(<SignInComponent />);

    await submitPasswordSignIn();

    expect(await screen.findByText(DICTIONARIES.en.errors[key])).toBeTruthy();
    expect(screen.getByRole('alert').textContent).toContain(DICTIONARIES.en.errors[key]);
    expect(mockServer.getRequests()).toHaveLength(1);
    expect(navigate).not.toHaveBeenCalled();
    expect(getSessionSnapshot().userId).toBeUndefined();
  });

  it('offers no sign-up action when registration is not offered', () => {
    renderScreen(<SignInComponent />);

    expect(screen.queryByRole('button', { name: 'Sign up' })).toBeNull();
  });

  it('opens registration when the visitor follows the sign-up action', async () => {
    const onSwitchToSignUp = vi.fn();
    const { user } = renderScreen(<SignInComponent onSwitchToSignUp={onSwitchToSignUp} />);

    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    expect(onSwitchToSignUp).toHaveBeenCalledOnce();
  });

  it('offers the existing recovery action when no password or recommended provider is available', async () => {
    mockServer.use(mockApi.post('/sessions', 401, buildProblem('password_not_set', 401)));
    const onSwitchToResetPassword = vi.fn();
    const { user } = renderScreen(
      <SignInComponent onSwitchToResetPassword={onSwitchToResetPassword} />,
    );
    await submitPasswordSignIn();

    expect(await screen.findByText(DICTIONARIES.en.users.signIn.passwordRecoveryHint)).toBeTruthy();
    await user.click(screen.getByRole('button', { name: 'Set a password' }));

    expect(onSwitchToResetPassword).toHaveBeenCalledOnce();
    expect(mockServer.getRequests()).toHaveLength(1);
  });

  it.each(['Google', 'GitHub'] as const)(
    'starts the existing %s flow when the user follows a passwordless recommendation',
    async (provider) => {
      const code = provider === 'Google' ? 'password_not_set_google' : 'password_not_set_github';
      mockServer.use(mockApi.post('/sessions', 401, buildProblem(code, 401)));
      const navigate = vi.spyOn(window.location, 'assign').mockImplementation(() => {});
      const { user } = renderScreen(<SignInComponent />);
      await submitPasswordSignIn();
      await screen.findByRole('alert');

      await user.click(screen.getByRole('button', { name: `Continue with ${provider}` }));

      expect(navigate).toHaveBeenCalledOnce();
      expect(new URL(String(navigate.mock.calls[0][0])).hostname).toBe(
        provider === 'Google' ? 'accounts.google.com' : 'github.com',
      );
    },
  );

  it.each(['email_not_found', 'password_incorrect', 'password_not_set'] as const)(
    'retranslates visible feedback and preserves the draft when the language changes after %s',
    async (code) => {
      mockServer.use(mockApi.post('/sessions', 401, buildProblem(code, 401)));
      const { user } = renderScreen(
        <>
          <SignInComponent />
          <LocaleSwitch />
        </>,
      );
      await submitPasswordSignIn();
      await findFeedback(getRefusalMessage('en', code));

      await user.click(screen.getByRole('button', { name: 'Switch language' }));

      expect(await findFeedback(getRefusalMessage('ru', code))).toBeTruthy();
      expect(
        screen.getByRole<HTMLInputElement>('textbox', {
          name: DICTIONARIES.ru.users.fields.yourEmail,
        }).value,
      ).toBe('owner@example.com');
      expect(
        screen.getByLabelText<HTMLInputElement>(DICTIONARIES.ru.common.fields.password, {
          selector: 'input',
        }).value,
      ).toBe('correct-password');
      if (code === 'password_not_set') {
        expect(screen.getByText(DICTIONARIES.ru.users.signIn.passwordRecoveryHint)).toBeTruthy();
      }
    },
  );

  it.each(['Your email', 'Password'])(
    'clears the refusal and guidance when the user edits %s',
    async (label) => {
      mockServer.use(mockApi.post('/sessions', 401, buildProblem('password_not_set', 401)));
      const { user } = renderScreen(<SignInComponent />);
      await submitPasswordSignIn();
      await screen.findByRole('alert');

      await user.type(screen.getByLabelText(label, { selector: 'input' }), 'x');

      expect(screen.queryByRole('alert')).toBeNull();
      expect(screen.queryByRole('button', { name: 'Set a password' })).toBeNull();
      expect(mockServer.getRequests()).toHaveLength(1);
    },
  );

  it.each([
    ['email_not_found', 'emailNotFound'],
    ['password_incorrect', 'passwordIncorrect'],
    ['password_not_set', 'passwordNotSet'],
  ] as const)(
    'discards the delayed %s refusal when OAuth supersedes the mounted password form',
    async (code, key) => {
      const response = mockApi.delayed({
        method: 'post',
        path: '/sessions',
        status: 401,
        body: buildProblem(code, 401),
      });
      mockServer.use(response.handler);
      const signIn = vi.spyOn(userApi, 'signIn');
      const navigate = vi.spyOn(window.location, 'assign').mockImplementation(() => {});
      const { user } = renderScreen(<SignInComponent />);
      const email = screen.getByRole('textbox', { name: 'Your email' });
      const password = screen.getByLabelText('Password', { selector: 'input' });
      await submitPasswordSignIn();
      await waitFor(() => expect(mockServer.getRequests()).toHaveLength(1));

      await user.click(screen.getByRole('button', { name: 'Continue with Google' }));

      expect(navigate).toHaveBeenCalledOnce();
      expect(new URL(String(navigate.mock.calls[0][0])).hostname).toBe('accounts.google.com');

      await releaseAndSettle(signIn, response.release);

      expect(screen.getByRole('textbox', { name: 'Your email' })).toBe(email);
      expect(screen.getByLabelText('Password', { selector: 'input' })).toBe(password);
      expect(email.getAttribute('aria-invalid')).not.toBe('true');
      expect(password.getAttribute('aria-invalid')).not.toBe('true');
      expect(screen.queryByText(DICTIONARIES.en.errors[key])).toBeNull();
      expect(screen.queryByRole('alert')).toBeNull();
      expect(screen.queryByText(DICTIONARIES.en.users.signIn.passwordRecoveryHint)).toBeNull();
      expect(screen.queryByText(DICTIONARIES.en.users.signIn.contactAdministratorHint)).toBeNull();
      expect(screen.queryByRole('button', { name: 'Set a password' })).toBeNull();
      expect(mockServer.getRequests()).toHaveLength(1);
      expect(getSessionSnapshot().userId).toBeUndefined();
    },
  );
});

it('publishes neither a session nor a code transition after the sign-in page is left', async () => {
  const response = mockApi.delayed({
    method: 'post',
    path: '/sessions',
    status: 200,
    body: { outcome: 'CODE_REQUIRED', pendingSignInId: 'obsolete', email: 'owner@example.com' },
  });
  mockServer.use(response.handler);

  const onCodeRequired = vi.fn();
  const view = renderScreen(<SignInComponent onCodeRequired={onCodeRequired} />);
  await submitPasswordSignIn();
  await waitFor(() => expect(mockServer.getRequests()).toHaveLength(1));

  view.rerender(<div>Sign in closed</div>);
  const processed = new Promise<void>((resolve) =>
    mockServer.events.on('response:mocked', () => resolve()),
  );

  await act(async () => {
    response.release();
    await processed;
  });

  expect(onCodeRequired).not.toHaveBeenCalled();
  expect(getSessionSnapshot().userId).toBeUndefined();
});

it('preserves the bootstrap login when the existing administrator has no email address', async () => {
  mockServer.use(
    mockApi.post('/sessions', 200, {
      outcome: 'COMPLETED',
      userId: 'bootstrap-admin',
    }),
  );

  renderScreen(<SignInComponent />);
  fireEvent.change(screen.getByRole('textbox', { name: 'Your email' }), {
    target: { value: 'admin' },
  });
  fireEvent.change(screen.getByLabelText('Password', { selector: 'input' }), {
    target: { value: 'bootstrap-password' },
  });
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));

  await waitFor(() => expect(getSessionSnapshot().userId).toBe('bootstrap-admin'));
  expect(await mockServer.getRequests()[0].json()).toMatchObject({ email: 'admin' });
});
