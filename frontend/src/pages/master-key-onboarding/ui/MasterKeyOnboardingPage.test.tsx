// @vitest-environment happy-dom
import { act, screen, waitFor, within } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  buildRecovery,
  type InstanceBackupStatus,
  buildStatus as buildBackupStatus,
} from '@/entities/instance-backups';
import { MasterKeyOnboardingPage } from '@/pages/master-key-onboarding/ui/MasterKeyOnboardingPage';
import { API_BASE_PATH } from '@/shared/api';
import { activateSession } from '@/shared/auth';
import { DICTIONARIES, SUPPORTED_LOCALES } from '@/shared/i18n';
import { BrowserClipboard } from '@/shared/lib/BrowserClipboard';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { mockSignedInAccount } from '@/shared/lib/test/mockSignedInAccount';
import { releaseAndSettle } from '@/shared/lib/test/releaseAndSettle';
import { renderScreen } from '@/shared/lib/test/renderScreen';

const server = setUpMockApi();
const text = DICTIONARIES.en.masterKey;
const installedKey = 'k3Jd-installed-master-key-9fQa\n';
const keyPreview = 'k3Jd••••••••••••9fQa';

const buildStatus = (status: Partial<InstanceBackupStatus> = {}): InstanceBackupStatus =>
  buildBackupStatus({ pendingOnboardingSteps: ['MASTER_KEY'], ...status });

const renderPage = (
  status: InstanceBackupStatus = buildStatus(),
  onCompleted: () => Promise<unknown> = async () => {},
  isAuthenticatorAppConnected = false,
) => {
  activateSession({ userId: 'root' });
  server.use(
    mockSignedInAccount({ isAuthenticatorAppConnected }),
    http.get('https://api.github.com/repos/databasus/databasus', () =>
      HttpResponse.json({ stargazers_count: 1 }),
    ),
  );

  return renderScreen(<MasterKeyOnboardingPage status={status} onCompleted={onCompleted} />);
};

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'Date'] });
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

const waitOutConfirmationDelay = () => act(() => vi.advanceTimersByTime(15_000));

const useKeyExport = () => {
  const exportRequests: unknown[] = [];
  server.use(
    http.post(`*${API_BASE_PATH}/master-key-exports`, async ({ request }) => {
      exportRequests.push(await request.json());
      return HttpResponse.json(
        {
          token: 'key-token',
          fileName: 'databasus-master-key.txt',
          expiresAt: '2999-01-01T00:00:00Z',
        },
        { status: 201 },
      );
    }),
    http.get(`*${API_BASE_PATH}/master-key-downloads`, ({ request }) =>
      new URL(request.url).searchParams.get('token') === 'key-token'
        ? HttpResponse.text(installedKey)
        : HttpResponse.json(buildProblem('unauthenticated', 401), { status: 401 }),
    ),
  );

  return exportRequests;
};

const useStepCompletions = () => {
  const completions: { step: string; body: unknown }[] = [];
  server.use(
    http.put(`*${API_BASE_PATH}/onboarding-steps/:onboardingStep`, async ({ params, request }) => {
      completions.push({ step: String(params.onboardingStep), body: await request.json() });
      return HttpResponse.json({ isCompleted: true });
    }),
  );

  return completions;
};

const recordSavedFiles = () => {
  const savedFiles: { fileName: string; blob: Blob }[] = [];
  const blobs = new Map<string, Blob>();
  vi.spyOn(URL, 'createObjectURL').mockImplementation((blob) => {
    const url = `blob:saved-${blobs.size}`;
    blobs.set(url, blob as Blob);
    return url;
  });
  vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
    this: HTMLAnchorElement,
  ) {
    const blob = blobs.get(this.href);
    if (blob) savedFiles.push({ fileName: this.download, blob });
  });

  return savedFiles;
};

const getCloseButton = () =>
  screen.getByRole('button', { name: (name) => name.startsWith(text.onboarding.close) });

const getActionButton = () =>
  screen.getByRole('button', {
    name: (name) => name.startsWith(text.onboarding.next) || name.startsWith(text.onboarding.open),
  });

const withSeconds = (label: string, seconds: number) =>
  label.replace('{{seconds}}', String(seconds));

const getStepIndicator = (step: number, total: number) =>
  text.onboarding.stepOf.replace('{{step}}', String(step)).replace('{{total}}', String(total));

const findTitle = () => screen.findByRole('heading', { name: text.onboarding.title, level: 1 });

describe('Master key onboarding page', () => {
  it('returns to the pending choice without exporting the key after closing recovery', async () => {
    const exports = useKeyExport();
    const completed = useStepCompletions();
    const { user } = renderPage(
      buildStatus({ pendingOnboardingSteps: ['SETUP_CHOICE', 'MASTER_KEY'] }),
    );
    const choice = DICTIONARIES.en.setupChoice;

    expect(screen.getByText(choice.later)).toBeTruthy();

    await user.click(screen.getByRole('button', { name: choice.recover }));
    expect(screen.getByText(choice.fileHint)).toBeTruthy();
    expect(screen.getByRole('link', { name: choice.combine }).getAttribute('href')).toBe(
      'https://databasus.com/faq/#recover-databasus',
    );

    await user.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(completed).toHaveLength(0);
    expect(exports).toHaveLength(0);

    await user.click(screen.getByRole('button', { name: choice.continueSetup }));
    await findTitle();
    expect(completed.map((item) => item.step)).toEqual(['SETUP_CHOICE']);
  });

  it('requires an app code for recovery during setup when two-factor sign-in is enabled', async () => {
    const recovery = DICTIONARIES.en.instanceRecovery;
    server.use(mockApi.post('/instance-recoveries', 202, buildRecovery({ status: 'READY' })));
    const { user } = renderPage(
      buildStatus({ pendingOnboardingSteps: ['SETUP_CHOICE'], isConfirmationCodeRequired: true }),
      undefined,
      true,
    );

    await user.click(screen.getByRole('button', { name: DICTIONARIES.en.setupChoice.recover }));
    await user.upload(
      document.querySelector<HTMLInputElement>('input[type="file"]')!,
      new File(['archive'], 'test.dbbackup'),
    );
    await user.type(screen.getByLabelText(recovery.form.masterKey), 'source-key');
    await user.click(screen.getByRole('button', { name: recovery.form.upload }));

    expect(
      await screen.findByText(
        /Personal API tokens from the snapshot will work again, including those deleted since then\./,
      ),
    ).toBeTruthy();

    await user.click(
      await screen.findByRole('checkbox', { name: recovery.apply.confirmReplacement }),
    );

    const replace = screen.getByRole('button', { name: recovery.apply.submit });
    expect(replace.hasAttribute('disabled')).toBe(true);
    await user.type(
      await screen.findByLabelText(DICTIONARIES.en.authenticatorApp.code.appCode),
      '123456',
    );
    expect(replace.hasAttribute('disabled')).toBe(false);

    server.use(
      mockApi.post(
        '/instance-recoveries/{instanceRecoveryId}/apply',
        202,
        buildRecovery({ status: 'APPLYING' }),
      ),
      mockApi.get(
        '/instance-recoveries/{instanceRecoveryId}',
        200,
        buildRecovery({ status: 'FAILED', failure: 'QUIESCENCE_FAILED' }),
      ),
    );
    await user.click(replace);
    await screen.findByText(recovery.form.applying);
    act(() => vi.advanceTimersByTime(2_000));

    expect(await screen.findByText(recovery.failures.quiescenceFailed)).toBeTruthy();
    expect(screen.getByText(recovery.form.archiveMissing)).toBeTruthy();
    expect(screen.getByText(recovery.form.masterKeyMissing)).toBeTruthy();
    expect(screen.getByRole('link', { name: DICTIONARIES.en.setupChoice.combine })).toBeTruthy();
    expect(
      screen.getByRole('button', { name: recovery.form.upload }).hasAttribute('disabled'),
    ).toBe(true);
  });

  it('locks both actions during completion and restores them on refusal', async () => {
    const refusal = mockApi.delayed({
      method: 'put',
      path: '/onboarding-steps/{onboardingStep}',
      status: 500,
      body: buildProblem('internal', 500),
    });
    server.use(refusal.handler);
    const submissions = () =>
      server
        .getRequests()
        .filter((request) => request.url.endsWith('/onboarding-steps/SETUP_CHOICE'));

    const exports = useKeyExport();
    let finishRefresh = () => {};
    const refresh = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          finishRefresh = resolve;
        }),
    );

    const { user } = renderPage(buildStatus({ pendingOnboardingSteps: ['SETUP_CHOICE'] }), refresh);
    expect(screen.queryByText(getStepIndicator(1, 1))).toBeNull();
    const open = screen.getByRole('button', { name: text.onboarding.open });
    const recover = screen.getByRole('button', { name: DICTIONARIES.en.setupChoice.recover });

    await user.click(open);
    await waitFor(() => expect(submissions()).toHaveLength(1));
    expect(open.hasAttribute('disabled')).toBe(true);
    expect(recover.hasAttribute('disabled')).toBe(true);

    await user.click(open);
    await user.click(recover);
    expect(screen.queryByRole('dialog')).toBeNull();

    refusal.release();
    await screen.findByRole('alert');
    expect(submissions()).toHaveLength(1);
    expect(open.hasAttribute('disabled')).toBe(false);
    expect(recover.hasAttribute('disabled')).toBe(false);

    const completions = useStepCompletions();
    await user.click(open);
    await waitFor(() => expect(refresh).toHaveBeenCalledTimes(1));
    expect(open.hasAttribute('disabled')).toBe(true);
    expect(recover.hasAttribute('disabled')).toBe(true);

    await user.click(open);
    await user.click(recover);
    expect(completions).toHaveLength(1);
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(exports).toHaveLength(0);

    await releaseAndSettle(refresh, finishRefresh);
  });

  it('offers the browser languages first, switches the language at once and then shows the key step', async () => {
    vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['ru-RU', 'de', 'en-US']);
    useKeyExport();
    const completions = useStepCompletions();
    const { user } = renderPage(
      buildStatus({
        pendingOnboardingSteps: ['LANGUAGE', 'MASTER_KEY', 'SERVER_LOSS', 'CLOUD_LOSS'],
      }),
    );
    const russian = DICTIONARIES.ru.masterKey.onboarding;
    const languages = within(await screen.findByRole('group', { name: russian.language.label }));
    const tiles = languages.getAllByRole('button');

    expect(tiles.map((tile) => tile.textContent)).toEqual([
      'Русский',
      'English',
      ...SUPPORTED_LOCALES.filter((locale) => locale !== 'ru' && locale !== 'en').map(
        (locale) => DICTIONARIES[locale].language.nativeName,
      ),
    ]);
    expect(tiles[0].parentElement).toBe(tiles[1].parentElement);
    expect(tiles[2].parentElement).not.toBe(tiles[1].parentElement);
    expect(tiles[0].getAttribute('aria-pressed')).toBe('true');

    await user.click(tiles[1]);

    expect(
      await screen.findByRole('heading', { name: text.onboarding.language.title, level: 1 }),
    ).toBeTruthy();
    expect(tiles[1].getAttribute('aria-pressed')).toBe('true');
    expect(tiles[0].getAttribute('aria-pressed')).toBe('false');
    expect(tiles[0].textContent).toBe('Русский');
    expect(screen.getByText(getStepIndicator(1, 4))).toBeTruthy();

    await user.click(screen.getByRole('button', { name: text.onboarding.next }));

    expect(await findTitle()).toBeTruthy();
    expect(screen.getByText(getStepIndicator(2, 4))).toBeTruthy();
    expect(completions.map((completion) => completion.step)).toEqual(['LANGUAGE']);
  });

  it('lists every language in one group when the browser prefers none that is shipped', async () => {
    vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['de', 'ja']);
    renderPage(buildStatus({ pendingOnboardingSteps: ['LANGUAGE'] }));
    const languages = await screen.findByRole('group', {
      name: DICTIONARIES.en.masterKey.onboarding.language.label,
    });
    const tiles = within(languages).getAllByRole('button');

    expect(new Set(tiles.map((tile) => tile.parentElement)).size).toBe(1);
    expect(tiles.find((tile) => tile.getAttribute('aria-pressed') === 'true')?.textContent).toBe(
      'English',
    );
    expect(getActionButton().textContent).toBe(text.onboarding.open);
    expect(getActionButton().hasAttribute('disabled')).toBe(false);
  });

  it('reads the key without a code and keeps the confirmation disabled until it is saved', async () => {
    const exportRequests = useKeyExport();
    renderPage();

    await findTitle();
    expect(await screen.findByText(keyPreview)).toBeTruthy();
    expect(screen.getByText(text.description)).toBeTruthy();
    expect(screen.queryByText(installedKey.trim())).toBeNull();
    waitOutConfirmationDelay();
    expect(getCloseButton().textContent).toBe(text.onboarding.close);
    expect(getCloseButton().hasAttribute('disabled')).toBe(true);
    expect(exportRequests).toEqual([{}]);
    expect(screen.queryByRole('button', { name: /later/i })).toBeNull();
  });

  it('copies the whole key, then completes the key step and reports the end', async () => {
    const copiedTexts: string[] = [];
    vi.spyOn(BrowserClipboard, 'copyToClipboard').mockImplementation(async (copiedText) => {
      copiedTexts.push(copiedText);
    });
    useKeyExport();
    const completions = useStepCompletions();
    const onCompleted = vi.fn(async () => {});
    const { user } = renderPage(buildStatus(), onCompleted);
    await screen.findByText(keyPreview);

    await user.click(screen.getByRole('button', { name: text.copy }));

    expect(await screen.findByRole('button', { name: text.copied })).toBeTruthy();
    expect(copiedTexts).toEqual([installedKey]);
    expect(getCloseButton().hasAttribute('disabled')).toBe(true);

    waitOutConfirmationDelay();

    expect(getCloseButton().hasAttribute('disabled')).toBe(false);

    await user.click(getCloseButton());

    await waitFor(() => expect(onCompleted).toHaveBeenCalledTimes(1));
    expect(completions).toEqual([{ step: 'MASTER_KEY', body: { isCompleted: true } }]);
    expect(screen.queryByText(getStepIndicator(1, 1))).toBeNull();
  });

  it('downloads the key as a text file from the key already read and enables the confirmation', async () => {
    const savedFiles = recordSavedFiles();
    const exportRequests = useKeyExport();
    const { user } = renderPage();
    await screen.findByText(keyPreview);

    await user.click(screen.getByRole('button', { name: text.download }));

    expect(await screen.findByRole('button', { name: text.downloaded })).toBeTruthy();
    expect(savedFiles.map((savedFile) => savedFile.fileName)).toEqual(['databasus-master-key.txt']);
    expect(await savedFiles[0].blob.text()).toBe(installedKey);
    expect(exportRequests).toHaveLength(1);

    waitOutConfirmationDelay();

    expect(getCloseButton().hasAttribute('disabled')).toBe(false);
  });

  it('counts down the seconds before the confirmation can be pressed', async () => {
    vi.spyOn(BrowserClipboard, 'copyToClipboard').mockResolvedValue();
    useKeyExport();
    const { user } = renderPage();
    await screen.findByText(keyPreview);

    await user.click(screen.getByRole('button', { name: text.copy }));
    act(() => vi.advanceTimersByTime(5_000));

    expect(getCloseButton().textContent).toBe(text.onboarding.closeIn.replace('{{seconds}}', '10'));
    expect(getCloseButton().hasAttribute('disabled')).toBe(true);

    act(() => vi.advanceTimersByTime(10_000));

    expect(getCloseButton().textContent).toBe(text.onboarding.close);
    expect(getCloseButton().hasAttribute('disabled')).toBe(false);
  });

  it('reports a refused copy and keeps the confirmation disabled', async () => {
    vi.spyOn(BrowserClipboard, 'copyToClipboard').mockRejectedValue(new Error('refused'));
    useKeyExport();
    const { user } = renderPage();
    await screen.findByText(keyPreview);

    await user.click(screen.getByRole('button', { name: text.copy }));

    expect(await screen.findByText(text.copyFailed)).toBeTruthy();
    waitOutConfirmationDelay();
    expect(getCloseButton().hasAttribute('disabled')).toBe(true);
  });

  it('counts the wait from the moment the step appears, not from the copy', async () => {
    vi.spyOn(BrowserClipboard, 'copyToClipboard').mockResolvedValue();
    useKeyExport();
    const { user } = renderPage();
    await screen.findByText(keyPreview);
    act(() => vi.advanceTimersByTime(10_000));

    await user.click(screen.getByRole('button', { name: text.copy }));
    act(() => vi.advanceTimersByTime(5_000));

    expect(getCloseButton().textContent).toBe(text.onboarding.close);
    expect(getCloseButton().hasAttribute('disabled')).toBe(false);
  });

  it('shows the refusal and stays in place when the key step completion fails', async () => {
    vi.spyOn(BrowserClipboard, 'copyToClipboard').mockResolvedValue();
    useKeyExport();
    server.use(
      http.put(`*${API_BASE_PATH}/onboarding-steps/:onboardingStep`, () =>
        HttpResponse.json(buildProblem('permission_denied', 403), { status: 403 }),
      ),
    );
    const onCompleted = vi.fn(async () => {});
    const { user } = renderPage(buildStatus(), onCompleted);
    await screen.findByText(keyPreview);

    await user.click(screen.getByRole('button', { name: text.copy }));
    waitOutConfirmationDelay();
    await user.click(getCloseButton());

    expect(await screen.findByText(DICTIONARIES.en.errors.permissionDenied)).toBeTruthy();
    expect(onCompleted).not.toHaveBeenCalled();
    expect(await findTitle()).toBeTruthy();
  });

  it('unlocks the action at once when the clock jumps past the wait', async () => {
    vi.spyOn(BrowserClipboard, 'copyToClipboard').mockResolvedValue();
    useKeyExport();
    const { user } = renderPage();
    await screen.findByText(keyPreview);
    await user.click(screen.getByRole('button', { name: text.copy }));

    act(() => vi.setSystemTime(Date.now() + 20_000));
    act(() => vi.advanceTimersByTime(1_000));

    expect(getCloseButton().textContent).toBe(text.onboarding.close);
    expect(getCloseButton().hasAttribute('disabled')).toBe(false);
  });

  it('keeps counting from the appearance when ticks are skipped', async () => {
    useKeyExport();
    renderPage();
    await screen.findByText(keyPreview);

    act(() => vi.setSystemTime(Date.now() + 9_000));
    act(() => vi.advanceTimersByTime(1_000));

    expect(getCloseButton().textContent).toBe(text.onboarding.closeIn.replace('{{seconds}}', '5'));
  });

  it('completes the key step, then shows step 2 of 3 without the key', async () => {
    vi.spyOn(BrowserClipboard, 'copyToClipboard').mockResolvedValue();
    const exportRequests = useKeyExport();
    const completions = useStepCompletions();
    const onCompleted = vi.fn(async () => {});
    const { user } = renderPage(
      buildStatus({ pendingOnboardingSteps: ['MASTER_KEY', 'SERVER_LOSS', 'CLOUD_LOSS'] }),
      onCompleted,
    );
    await screen.findByText(keyPreview);
    expect(screen.getByText(getStepIndicator(1, 3))).toBeTruthy();

    await user.click(screen.getByRole('button', { name: text.copy }));
    waitOutConfirmationDelay();
    await user.click(getCloseButton());

    expect(
      await screen.findByRole('heading', { name: text.onboarding.serverLoss.title, level: 1 }),
    ).toBeTruthy();
    expect(screen.getByText(getStepIndicator(2, 3))).toBeTruthy();
    expect(completions.map((completion) => completion.step)).toEqual(['MASTER_KEY']);
    expect(screen.queryByText(keyPreview)).toBeNull();
    expect(screen.queryByRole('button', { name: text.copy })).toBeNull();
    expect(exportRequests).toHaveLength(1);
    expect(onCompleted).not.toHaveBeenCalled();
  });

  it('shows steps 1 to 3 without the key step after an upgrade with an acknowledged key', async () => {
    vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['en-US']);
    const exportRequests = useKeyExport();
    const completions = useStepCompletions();
    const { user } = renderPage(
      buildStatus({ pendingOnboardingSteps: ['LANGUAGE', 'SERVER_LOSS', 'CLOUD_LOSS'] }),
    );

    expect(
      await screen.findByRole('heading', { name: text.onboarding.language.title, level: 1 }),
    ).toBeTruthy();
    expect(screen.getByText(getStepIndicator(1, 3))).toBeTruthy();

    await user.click(screen.getByRole('button', { name: text.onboarding.next }));

    expect(
      await screen.findByRole('heading', { name: text.onboarding.serverLoss.title, level: 1 }),
    ).toBeTruthy();
    expect(screen.getByText(getStepIndicator(2, 3))).toBeTruthy();

    act(() => vi.advanceTimersByTime(30_000));
    await user.click(getActionButton());

    expect(
      await screen.findByRole('heading', { name: text.onboarding.cloudLoss.title, level: 1 }),
    ).toBeTruthy();
    expect(screen.getByText(getStepIndicator(3, 3))).toBeTruthy();
    expect(completions.map((completion) => completion.step)).toEqual(['LANGUAGE', 'SERVER_LOSS']);
    expect(screen.queryByRole('heading', { name: text.onboarding.title })).toBeNull();
    expect(exportRequests).toHaveLength(0);
  });

  it('locks each explanation step for 30 seconds and completes it with its own action', async () => {
    const completions = useStepCompletions();
    const onCompleted = vi.fn(async () => {});
    const { user } = renderPage(
      buildStatus({ pendingOnboardingSteps: ['SERVER_LOSS', 'CLOUD_LOSS'] }),
      onCompleted,
    );

    expect(
      await screen.findByRole('heading', { name: text.onboarding.serverLoss.title, level: 1 }),
    ).toBeTruthy();
    expect(screen.getByText(getStepIndicator(1, 2))).toBeTruthy();
    expect(screen.queryByRole('heading', { name: text.onboarding.title })).toBeNull();
    expect(getActionButton().textContent).toBe(withSeconds(text.onboarding.nextIn, 30));
    expect(getActionButton().hasAttribute('disabled')).toBe(true);

    act(() => vi.advanceTimersByTime(5_000));
    expect(getActionButton().textContent).toBe(withSeconds(text.onboarding.nextIn, 25));

    act(() => vi.advanceTimersByTime(25_000));
    expect(getActionButton().textContent).toBe(text.onboarding.next);
    await user.click(getActionButton());

    expect(
      await screen.findByRole('heading', { name: text.onboarding.cloudLoss.title, level: 1 }),
    ).toBeTruthy();
    expect(screen.getByText(getStepIndicator(2, 2))).toBeTruthy();
    expect(getActionButton().textContent).toBe(withSeconds(text.onboarding.openIn, 30));
    expect(getActionButton().hasAttribute('disabled')).toBe(true);
    expect(completions.map((completion) => completion.step)).toEqual(['SERVER_LOSS']);

    act(() => vi.advanceTimersByTime(30_000));
    expect(getActionButton().textContent).toBe(text.onboarding.open);
    await user.click(getActionButton());

    await waitFor(() => expect(onCompleted).toHaveBeenCalledTimes(1));
    expect(completions).toEqual([
      { step: 'SERVER_LOSS', body: { isCompleted: true } },
      { step: 'CLOUD_LOSS', body: { isCompleted: true } },
    ]);
  });

  it('shows a single pending explanation step without an indicator and finishes after it', async () => {
    const completions = useStepCompletions();
    const onCompleted = vi.fn(async () => {});
    const { user } = renderPage(
      buildStatus({ pendingOnboardingSteps: ['CLOUD_LOSS'] }),
      onCompleted,
    );
    await screen.findByRole('heading', { name: text.onboarding.cloudLoss.title, level: 1 });

    expect(screen.queryByText(getStepIndicator(1, 1))).toBeNull();

    act(() => vi.advanceTimersByTime(30_000));
    await user.click(getActionButton());

    await waitFor(() => expect(onCompleted).toHaveBeenCalledTimes(1));
    expect(completions.map((completion) => completion.step)).toEqual(['CLOUD_LOSS']);
  });

  it('stays on the step with the refusal when the server answers it is out of order', async () => {
    server.use(
      http.put(`*${API_BASE_PATH}/onboarding-steps/:onboardingStep`, () =>
        HttpResponse.json(buildProblem('onboarding_step_out_of_order', 409), { status: 409 }),
      ),
    );
    const onCompleted = vi.fn(async () => {});
    const { user } = renderPage(
      buildStatus({ pendingOnboardingSteps: ['SERVER_LOSS', 'CLOUD_LOSS'] }),
      onCompleted,
    );
    await screen.findByRole('heading', { name: text.onboarding.serverLoss.title, level: 1 });

    act(() => vi.advanceTimersByTime(30_000));
    await user.click(getActionButton());

    expect(await screen.findByText(DICTIONARIES.en.errors.onboardingStepOutOfOrder)).toBeTruthy();
    expect(
      screen.getByRole('heading', { name: text.onboarding.serverLoss.title, level: 1 }),
    ).toBeTruthy();
    expect(onCompleted).not.toHaveBeenCalled();
  });

  it('reads the key with an emailed code when two-factor sign-in is on', async () => {
    server.use(
      mockApi.post('/master-key-confirmations', 201, {
        method: 'EMAIL',
        expiresAt: '2999-01-01T00:00:00Z',
      }),
    );
    const exportRequests = useKeyExport();
    const { user } = renderPage(buildStatus({ isConfirmationCodeRequired: true }));
    await findTitle();

    expect(screen.getByText(text.codeRequired)).toBeTruthy();
    expect(exportRequests).toHaveLength(0);

    await user.click(screen.getByRole('button', { name: text.proof.sendCode }));
    await user.type(await screen.findByLabelText(text.proof.code), '123456');
    await user.click(screen.getByRole('button', { name: text.proof.confirm }));

    expect(await screen.findByText(keyPreview)).toBeTruthy();
    expect(exportRequests).toEqual([{ code: '123456' }]);
    expect(getCloseButton().hasAttribute('disabled')).toBe(true);
  });

  it('explains copying the key from the server when the code cannot be sent', async () => {
    server.use(
      mockApi.post(
        '/master-key-confirmations',
        409,
        buildProblem('identity_proof_unavailable', 409),
      ),
    );
    const { user } = renderPage(buildStatus({ isConfirmationCodeRequired: true }));
    await findTitle();

    await user.click(screen.getByRole('button', { name: text.proof.sendCode }));

    expect(await screen.findByText(DICTIONARIES.en.errors.identityProofUnavailable)).toBeTruthy();
    expect(screen.getByText(text.codeFailed)).toBeTruthy();
    expect(screen.getByText('databasus-data/secret.key')).toBeTruthy();
    expect(getCloseButton().hasAttribute('disabled')).toBe(true);
  });

  it('shows the refusal and no key when the code is wrong', async () => {
    server.use(
      mockApi.post('/master-key-confirmations', 201, {
        method: 'EMAIL',
        expiresAt: '2999-01-01T00:00:00Z',
      }),
      mockApi.post('/master-key-exports', 400, buildProblem('identity_proof_invalid', 400)),
    );
    const { user } = renderPage(buildStatus({ isConfirmationCodeRequired: true }));
    await findTitle();

    await user.click(screen.getByRole('button', { name: text.proof.sendCode }));
    await user.type(await screen.findByLabelText(text.proof.code), '000000');
    await user.click(screen.getByRole('button', { name: text.proof.confirm }));

    expect(await screen.findByText(DICTIONARIES.en.errors.identityProofInvalid)).toBeTruthy();
    expect(screen.queryByRole('button', { name: text.copy })).toBeNull();
  });

  it('reads the key with an app code and sends no mail when root admin has an app', async () => {
    const exportRequests = useKeyExport();
    const { user } = renderPage(
      buildStatus({ isConfirmationCodeRequired: true }),
      async () => {},
      true,
    );
    await findTitle();

    expect(await screen.findByText(text.appCodeRequired)).toBeTruthy();
    expect(screen.queryByRole('button', { name: text.proof.sendCode })).toBeNull();

    await user.type(screen.getByLabelText(DICTIONARIES.en.authenticatorApp.code.appCode), '123456');
    await user.click(screen.getByRole('button', { name: text.proof.confirm }));

    expect(await screen.findByText(keyPreview)).toBeTruthy();
    expect(exportRequests).toEqual([{ code: '123456' }]);
    expect(
      server
        .getRequests()
        .some((request) => new URL(request.url).pathname.endsWith('/master-key-confirmations')),
    ).toBe(false);
  });

  it('switches to the app code when the instance answers that it expects one', async () => {
    server.use(mockApi.post('/master-key-confirmations', 201, { method: 'AUTHENTICATOR_APP' }));
    const exportRequests = useKeyExport();
    const { user } = renderPage(buildStatus({ isConfirmationCodeRequired: true }));
    await findTitle();

    await user.click(await screen.findByRole('button', { name: text.proof.sendCode }));
    await user.click(
      await screen.findByRole('button', {
        name: DICTIONARIES.en.authenticatorApp.code.useRecoveryCode,
      }),
    );
    await user.type(
      screen.getByLabelText(DICTIONARIES.en.authenticatorApp.code.recoveryCode),
      'abcde-fghij',
    );
    await user.click(screen.getByRole('button', { name: text.proof.confirm }));

    expect(await screen.findByText(keyPreview)).toBeTruthy();
    expect(exportRequests).toEqual([{ code: 'abcde-fghij' }]);
  });

  it('translates the page through its language control', async () => {
    useKeyExport();
    const { user } = renderPage();
    await findTitle();

    await user.click(screen.getByRole('button', { name: /Language:/ }));
    await user.click(
      await screen.findByRole('menuitemradio', { name: DICTIONARIES.ru.language.nativeName }),
    );

    expect(
      await screen.findByRole('heading', { name: DICTIONARIES.ru.masterKey.onboarding.title }),
    ).toBeTruthy();
  });
});
