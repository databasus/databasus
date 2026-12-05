// @vitest-environment happy-dom
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { describe, expect, it, vi } from 'vitest';

import {
  DatabaseType,
  type FileScan,
  type FilesConnectionFailure,
  type FilesSettings,
  SshTunnelAuthType,
  createDefaultDatabaseSettings,
} from '@/entities/databases';
import {
  buildCreateDraft,
  buildEditDraft,
  renderEditableForm,
} from '@/features/database-connection/ui/connectionForm.fixture';
import { DatabaseConnectionForm } from '@/features/database-connection/ui/DatabaseConnectionForm';
import { API_BASE_PATH, type ApiComponents } from '@/shared/api';
import { en } from '@/shared/i18n/locales/en';
import { ru } from '@/shared/i18n/locales/ru';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { createPendingApiResponse } from '@/shared/lib/test/pendingApiResponse';
import { renderScreen } from '@/shared/lib/test/renderScreen';

const mockServer = setUpMockApi();

const filesText = en.databases.files;
const scanText = filesText.scan;
const BYTES_IN_GB = 1024 ** 3;

const typedFilesSettings: FilesSettings = {
  type: 'FILES',
  sshConnection: {
    host: 'app.example.com',
    port: 22,
    username: 'deploy',
    authType: SshTunnelAuthType.PASSWORD,
    password: 'typed-password',
  },
  paths: ['/srv/app'],
  exclusionPatterns: [],
};

const savedFilesSettings: FilesSettings = {
  ...typedFilesSettings,
  sshConnection: { ...typedFilesSettings.sshConnection, password: undefined },
};

const emptySums = { fileCount: 0, directoryCount: 0, sizeBytes: 0 };

const buildScan = (overrides: Partial<FileScan> = {}): FileScan => ({
  id: 'file-scan-id',
  status: 'RUNNING',
  included: emptySums,
  total: emptySums,
  excludedByPattern: [],
  unreadableCount: 0,
  unreadablePaths: [],
  skippedSocketCount: 0,
  skippedFifoCount: 0,
  skippedDeviceCount: 0,
  elapsedSeconds: 0,
  ...overrides,
});

type SettingsTarget = ApiComponents['schemas']['DatabaseSettingsTarget'];

const recordConnectionTests = () => {
  const sentTests: SettingsTarget[] = [];
  mockServer.use(
    http.post(`*${API_BASE_PATH}/database-tests`, async ({ request }) => {
      sentTests.push((await request.json()) as SettingsTarget);

      return HttpResponse.json({ isConnected: true });
    }),
    http.post(`*${API_BASE_PATH}/file-scans`, () =>
      HttpResponse.json(buildScan({ status: 'COMPLETED' }), { status: 202 }),
    ),
  );

  return sentTests;
};

// The scan starts running, then each read returns the next answer, and the last one repeats.
// A cancel answers with the counters of the last read, as the server keeps them.
const answerScan = (polledScans: FileScan[]) => {
  const canceledScanIds: string[] = [];
  let readCount = 0;

  mockServer.use(
    mockApi.post('/database-tests', 200, { isConnected: true }),
    http.post(`*${API_BASE_PATH}/file-scans`, () =>
      HttpResponse.json(buildScan(), { status: 202 }),
    ),
    http.get(`*${API_BASE_PATH}/file-scans/:fileScanId`, () => {
      const polledScan = polledScans[Math.min(readCount, polledScans.length - 1)];
      readCount++;

      return HttpResponse.json(polledScan);
    }),
    http.post(`*${API_BASE_PATH}/file-scans/:fileScanId/cancel`, ({ params }) => {
      canceledScanIds.push(String(params.fileScanId));

      const lastPolledScan =
        polledScans[Math.min(readCount, polledScans.length) - 1] ?? buildScan();

      return HttpResponse.json({ ...lastPolledScan, status: 'CANCELED' });
    }),
  );

  return canceledScanIds;
};

const answerTestWithFailure = (reason: FilesConnectionFailure, error: string) =>
  mockServer.use(mockApi.post('/database-tests', 200, { isConnected: false, reason, error }));

const getResultRows = (scanPanel: HTMLElement) =>
  [...scanPanel.querySelectorAll('dt')].map((rowLabel) => [
    rowLabel.textContent,
    rowLabel.nextElementSibling?.textContent,
  ]);

const getTestButton = () =>
  screen.getByRole('button', { name: /Test connection$/ }) as HTMLButtonElement;

const getPathRow = (rowNumber: number) =>
  screen.getByLabelText(`Path ${rowNumber}`) as HTMLInputElement;

const getPatternInput = () => screen.getByLabelText(filesText.patterns.label) as HTMLInputElement;

const getChipValues = () =>
  Array.from(document.querySelectorAll('.mantine-Pill-label')).map((chip) => chip.textContent);

const findScanPanel = () => screen.findByRole('region', { name: scanText.title });

describe('EditFilesConnectionComponent', () => {
  it('asks for the SSH sign-in and one path of a new database', () => {
    renderEditableForm(buildCreateDraft(createDefaultDatabaseSettings(DatabaseType.FILES)));

    expect((screen.getByLabelText('SSH host') as HTMLInputElement).value).toBe('');
    expect(getPathRow(1).value).toBe('');
    expect(screen.queryByLabelText('Path 2')).toBeNull();
    expect(getPatternInput()).toBeTruthy();
    expect(screen.queryByRole('checkbox', { name: 'SSH tunnel' })).toBeNull();
    expect(screen.queryByText('Advanced settings')).toBeNull();
    expect(getTestButton().disabled).toBe(true);
  });

  it('makes one row per pasted line and sends the paths and patterns in order', async () => {
    const sentTests = recordConnectionTests();
    const { user } = renderEditableForm(buildCreateDraft({ ...typedFilesSettings, paths: [''] }));

    await user.click(getPathRow(1));
    await user.paste('/srv/app\n\n/etc/nginx');
    await user.type(getPatternInput(), '*.log{Enter}');
    fireEvent.click(getTestButton());

    await screen.findByRole('button', { name: 'Submit draft' });
    expect(getPathRow(1).value).toBe('/srv/app');
    expect(getPathRow(2).value).toBe('/etc/nginx');
    expect(sentTests[0].settings).toMatchObject({
      paths: ['/srv/app', '/etc/nginx'],
      exclusionPatterns: ['*.log'],
    });
  });

  it('sends a path with its trailing space when the user typed one', async () => {
    const sentTests = recordConnectionTests();
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.change(getPathRow(1), { target: { value: '/srv/old ' } });
    fireEvent.click(getTestButton());

    await screen.findByRole('button', { name: 'Submit draft' });
    expect(sentTests[0].settings).toMatchObject({ paths: ['/srv/old '] });
  });

  it('adds one row and removes a row with the row controls', async () => {
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    await user.click(screen.getByRole('button', { name: filesText.paths.add }));
    fireEvent.change(getPathRow(2), { target: { value: '/etc/nginx' } });
    await user.click(screen.getByRole('button', { name: 'Remove path 1' }));

    expect(getPathRow(1).value).toBe('/etc/nginx');
    expect(screen.queryByLabelText('Path 2')).toBeNull();
  });

  it('marks a relative path and offers no test while it stays', () => {
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.change(getPathRow(1), { target: { value: 'srv/app' } });

    expect(screen.getByText(filesText.paths.mustBeAbsolute)).toBeTruthy();
    expect(getTestButton().disabled).toBe(true);
  });

  it('makes one chip per line when a list of patterns is pasted', async () => {
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    await user.click(getPatternInput());
    await user.paste('node_modules\n*.log');

    expect(getChipValues()).toEqual(['node_modules', '*.log']);
  });

  it('adds a common pattern from the dropdown and stops offering it', async () => {
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    await user.click(getPatternInput());
    await user.click(await screen.findByRole('option', { name: /node_modules/ }));

    expect(getChipValues()).toEqual(['node_modules']);
    await user.click(getPatternInput());
    expect(await screen.findByRole('option', { name: /__pycache__/ })).toBeTruthy();
    expect(screen.queryByRole('option', { name: /node_modules/ })).toBeNull();
  });

  it('explains name, whole-path and ** patterns with an example of each', async () => {
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    await user.click(screen.getByRole('button', { name: filesText.patterns.help.open }));

    expect(await screen.findByText(filesText.patterns.help.name)).toBeTruthy();
    expect(screen.getByText(filesText.patterns.help.wholePath)).toBeTruthy();
    expect(screen.getByText(filesText.patterns.help.anySegments)).toBeTruthy();
  });

  it('marks a relative pattern with a slash, suggests both forms and offers no test', async () => {
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    await user.type(getPatternInput(), 'app/cache{Enter}');

    expect(screen.getByRole('listitem').textContent).toBe(
      'app/cache: A pattern with a slash must start with /. Write cache to match the name anywhere, or a whole path such as /srv/app/cache',
    );
    expect(document.querySelector('.mantine-Pill-root[data-invalid]')?.textContent).toContain(
      'app/cache',
    );
    expect(getTestButton().disabled).toBe(true);
  });

  it('shows the SSH step, the server text and the IP hint when the server cannot be reached', async () => {
    const serverError = 'dial tcp 10.0.0.5:22: connect: connection refused';
    answerTestWithFailure('CONNECTION_FAILED', serverError);
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());

    expect(
      await screen.findByText(en.databases.filesConnectionErrors.connectionFailed.step),
    ).toBeTruthy();
    expect(screen.getByText(serverError)).toBeTruthy();
    expect(screen.getByText(en.databases.edit.ipWhitelistHint)).toBeTruthy();
  });

  it('shows the SFTP step and the server text without the IP hint when SFTP is off', async () => {
    const serverError = 'ssh: subsystem request failed';
    answerTestWithFailure('SFTP_UNAVAILABLE', serverError);
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());

    expect(
      await screen.findByText(en.databases.filesConnectionErrors.sftpUnavailable.step),
    ).toBeTruthy();
    expect(screen.getByText(serverError)).toBeTruthy();
    expect(screen.queryByText(en.databases.edit.ipWhitelistHint)).toBeNull();
    expect(getPathRow(1).value).toBe('/srv/app');
  });

  it('shows the translated step and the server text when a path is missing', async () => {
    const serverError = 'stat /srv/gone: file does not exist';
    answerTestWithFailure('FILE_NOT_FOUND', serverError);
    renderScreen(
      <DatabaseConnectionForm
        draft={buildCreateDraft(typedFilesSettings)}
        onDraftChange={() => {}}
        onSubmit={() => {}}
        submitLabel="Submit draft"
      />,
      { locale: 'ru' },
    );

    fireEvent.click(screen.getByRole('button', { name: ru.databases.actions.testConnection }));

    expect(
      await screen.findByText(ru.databases.filesConnectionErrors.fileNotFound.step),
    ).toBeTruthy();
    expect(screen.getByText(serverError)).toBeTruthy();
    expect(screen.queryByText(ru.databases.edit.ipWhitelistHint)).toBeNull();
  });

  it('drops the failure when a path changes', async () => {
    answerTestWithFailure('FILE_NOT_READABLE', 'open /srv/app: permission denied');
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await screen.findByText(en.databases.filesConnectionErrors.fileNotReadable.step);
    fireEvent.change(getPathRow(1), { target: { value: '/srv/public' } });

    await waitFor(() => expect(screen.queryByText('open /srv/app: permission denied')).toBeNull());
    expect(screen.queryByText(en.databases.filesConnectionErrors.fileNotReadable.step)).toBeNull();
  });

  it('drops the failure when an SSH setting changes', async () => {
    answerTestWithFailure('BAD_CREDENTIALS', 'ssh: unable to authenticate');
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await screen.findByText(en.databases.filesConnectionErrors.badCredentials.step);
    fireEvent.change(screen.getByLabelText('SSH username'), { target: { value: 'backup' } });

    await waitFor(() => expect(screen.queryByText('ssh: unable to authenticate')).toBeNull());
    expect(screen.queryByText(en.databases.filesConnectionErrors.badCredentials.step)).toBeNull();
  });

  it('offers no test while every path row is blank', () => {
    renderEditableForm(buildCreateDraft({ ...typedFilesSettings, paths: ['  '] }));

    expect(getTestButton().disabled).toBe(true);
  });

  it('asks for the password again when the SSH host of a saved database changes', () => {
    renderEditableForm(buildEditDraft(savedFilesSettings));

    fireEvent.change(screen.getByLabelText('SSH host'), { target: { value: 'moved.example.com' } });

    expect(screen.queryByRole('button', { name: 'Replace' })).toBeNull();
    expect(screen.getByText(en.common.messages.addressChangedEnterSecretAgain)).toBeTruthy();
    expect(getTestButton().disabled).toBe(true);
  });

  it('shows the translated refusal and keeps every value when the server refuses a path the form accepted', async () => {
    mockServer.use(
      mockApi.post('/database-tests', 400, {
        ...buildProblem('invalid_request', 400),
        errors: [{ field: 'settings.paths', detail: 'must not contain . or .. segments' }],
      }),
    );
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.change(getPathRow(1), { target: { value: '/srv/app/../etc' } });
    fireEvent.click(getTestButton());

    expect(await screen.findByText(en.errors.invalidRequest)).toBeTruthy();
    expect(getPathRow(1).value).toBe('/srv/app/../etc');
    expect((screen.getByLabelText('SSH host') as HTMLInputElement).value).toBe('app.example.com');
    expect((screen.getByLabelText('SSH password') as HTMLInputElement).value).toBe(
      'typed-password',
    );
  });

  it('offers neither saving nor a test when an invalid chip is added after a successful test', async () => {
    answerScan([buildScan({ status: 'COMPLETED' })]);
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await screen.findByRole('button', { name: 'Submit draft' });
    await user.type(getPatternInput(), 'app/cache{Enter}');

    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
    expect(getTestButton().disabled).toBe(true);
  });

  it('asks for a new test when a path changes after a successful test', async () => {
    answerScan([buildScan({ status: 'COMPLETED' })]);
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await screen.findByRole('button', { name: 'Submit draft' });
    fireEvent.change(getPathRow(1), { target: { value: '/srv/other' } });

    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
    expect(getTestButton()).toBeTruthy();
  });

  it('asks for a new test when a pattern changes after a successful test', async () => {
    answerScan([buildScan({ status: 'COMPLETED' })]);
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await screen.findByRole('button', { name: 'Submit draft' });
    await user.type(getPatternInput(), 'node_modules{Enter}');

    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
    expect(getTestButton()).toBeTruthy();
  });

  it('keeps the stored secret when only the paths of a saved database change', () => {
    renderEditableForm(buildEditDraft(savedFilesSettings));

    fireEvent.change(getPathRow(1), { target: { value: '/srv/other' } });

    expect(screen.getByRole('button', { name: 'Replace' })).toBeTruthy();
    expect(getTestButton().disabled).toBe(false);
  });
});

describe('the file scan after a Files connection test', () => {
  it('shows growing counters and the directory being read while the scan runs', async () => {
    answerScan([
      buildScan({
        included: { fileCount: 1200, directoryCount: 40, sizeBytes: 3 * BYTES_IN_GB },
        currentDirectory: '/srv/app/uploads',
        elapsedSeconds: 1,
      }),
      buildScan({
        included: { fileCount: 5400, directoryCount: 90, sizeBytes: 7 * BYTES_IN_GB },
        currentDirectory: '/srv/app/media',
        elapsedSeconds: 2,
      }),
    ]);
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());

    const scanPanel = await findScanPanel();
    expect(await within(scanPanel).findByText('/srv/app/uploads')).toBeTruthy();
    expect(within(scanPanel).getByText('3 GB')).toBeTruthy();
    expect(await within(scanPanel).findByText('/srv/app/media')).toBeTruthy();
    expect(within(scanPanel).getByText('5,400')).toBeTruthy();
    expect(within(scanPanel).getByText('7 GB')).toBeTruthy();
  });

  it('keeps the last counters and says they are incomplete when the user stops the scan', async () => {
    const canceledScanIds = answerScan([
      buildScan({ included: { fileCount: 1200, directoryCount: 40, sizeBytes: 3 * BYTES_IN_GB } }),
    ]);
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    const scanPanel = await findScanPanel();
    await within(scanPanel).findByText('1,200');
    await user.click(within(scanPanel).getByRole('button', { name: scanText.stop }));

    expect(await screen.findByText(scanText.stopped)).toBeTruthy();
    expect(screen.getByText('1,200')).toBeTruthy();
    expect(screen.getByText('3 GB')).toBeTruthy();
    expect(canceledScanIds).toEqual(['file-scan-id']);
  });

  it('cancels a running scan when the user saves the database', async () => {
    const canceledScanIds = answerScan([buildScan()]);
    const submitDraft = vi.fn();
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings), submitDraft);

    fireEvent.click(getTestButton());
    await findScanPanel();
    await user.click(screen.getByRole('button', { name: 'Submit draft' }));

    await waitFor(() => expect(canceledScanIds).toEqual(['file-scan-id']));
    expect(submitDraft).toHaveBeenCalledWith(
      expect.objectContaining({ settings: expect.objectContaining({ paths: ['/srv/app'] }) }),
    );
  });

  it('cancels a running scan when the container closes the form', async () => {
    const canceledScanIds = answerScan([buildScan()]);
    const { unmount } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await findScanPanel();
    unmount();

    await waitFor(() => expect(canceledScanIds).toEqual(['file-scan-id']));
  });

  it('cancels the scan and removes its counters when a path changes', async () => {
    const canceledScanIds = answerScan([buildScan({ elapsedSeconds: 1 })]);
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await findScanPanel();
    fireEvent.change(getPathRow(1), { target: { value: '/srv/other' } });

    expect(screen.queryByRole('region', { name: scanText.title })).toBeNull();
    await waitFor(() => expect(canceledScanIds).toEqual(['file-scan-id']));
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
    expect(getTestButton()).toBeTruthy();
  });

  it('keeps an old scan answer out of the panel after a path change and a new scan', async () => {
    const heldOldPoll = createPendingApiResponse();
    let startCount = 0;
    let oldPollCount = 0;
    mockServer.use(
      mockApi.post('/database-tests', 200, { isConnected: true }),
      http.post(`*${API_BASE_PATH}/file-scans`, () => {
        startCount++;

        return HttpResponse.json(
          buildScan({ id: startCount === 1 ? 'old-scan-id' : 'new-scan-id' }),
          {
            status: 202,
          },
        );
      }),
      http.get(`*${API_BASE_PATH}/file-scans/:fileScanId`, ({ params }) => {
        if (params.fileScanId !== 'old-scan-id') {
          return HttpResponse.json(
            buildScan({
              id: 'new-scan-id',
              status: 'COMPLETED',
              included: { fileCount: 222, directoryCount: 2, sizeBytes: 2 * BYTES_IN_GB },
              total: { fileCount: 222, directoryCount: 2, sizeBytes: 2 * BYTES_IN_GB },
            }),
          );
        }

        oldPollCount++;
        return heldOldPoll.response;
      }),
      http.post(`*${API_BASE_PATH}/file-scans/:fileScanId/cancel`, ({ params }) =>
        HttpResponse.json(buildScan({ id: String(params.fileScanId), status: 'CANCELED' })),
      ),
    );
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await findScanPanel();
    await waitFor(() => expect(oldPollCount).toBeGreaterThan(0));
    fireEvent.change(getPathRow(1), { target: { value: '/srv/other' } });
    heldOldPoll.respond(
      HttpResponse.json(
        buildScan({
          id: 'old-scan-id',
          included: { fileCount: 1111, directoryCount: 11, sizeBytes: 11 * BYTES_IN_GB },
          currentDirectory: '/srv/app/old',
        }),
      ),
    );
    fireEvent.click(getTestButton());

    const scanPanel = await findScanPanel();
    expect(await within(scanPanel).findByText('222')).toBeTruthy();
    expect(within(scanPanel).queryByText('1,111')).toBeNull();
    expect(within(scanPanel).queryByText('/srv/app/old')).toBeNull();
  });

  it('starts no scan from a test that answers after a pattern was added', async () => {
    const delayedTest = mockApi.delayed({
      method: 'post',
      path: '/database-tests',
      status: 200,
      body: { isConnected: true },
    });
    const scannedPatterns: string[][] = [];
    mockServer.use(
      delayedTest.handler,
      http.post(`*${API_BASE_PATH}/file-scans`, async ({ request }) => {
        const startRequest = (await request.json()) as { settings: FilesSettings };
        scannedPatterns.push(startRequest.settings.exclusionPatterns);

        return HttpResponse.json(buildScan({ status: 'COMPLETED' }), { status: 202 });
      }),
    );
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await user.type(getPatternInput(), '*.log{Enter}');
    delayedTest.release();
    mockServer.use(mockApi.post('/database-tests', 200, { isConnected: true }));
    await user.click(getTestButton());

    await findScanPanel();
    expect(scannedPatterns).toEqual([['*.log']]);
  });

  it('shows the backup size, what was excluded and the patterns that matched nothing when the scan finishes', async () => {
    answerScan([
      buildScan({
        status: 'COMPLETED',
        included: { fileCount: 80000, directoryCount: 900, sizeBytes: 48.6 * BYTES_IN_GB },
        total: { fileCount: 310000, directoryCount: 5000, sizeBytes: 104.2 * BYTES_IN_GB },
        excludedByPattern: [
          {
            pattern: 'node_modules',
            excluded: { fileCount: 230000, directoryCount: 4100, sizeBytes: 13.9 * BYTES_IN_GB },
          },
          { pattern: '.svn', excluded: emptySums },
        ],
        skippedSocketCount: 2,
        skippedFifoCount: 3,
      }),
    ]);
    renderEditableForm(
      buildCreateDraft({ ...typedFilesSettings, exclusionPatterns: ['node_modules', '.svn'] }),
    );

    fireEvent.click(getTestButton());

    const scanPanel = await findScanPanel();
    expect(await within(scanPanel).findByText(scanText.result.toBackUp)).toBeTruthy();
    expect(getResultRows(scanPanel)).toEqual([
      [scanText.result.toBackUp, '48.6 GB'],
      [scanText.result.files, '80,000'],
      [scanText.result.excluded, '55.6 GB'],
      [scanText.result.excludedFiles, '230,000'],
      [scanText.result.excludedFolders, '4,100'],
    ]);
    expect(within(scanPanel).getByText(scanText.result.unmatchedPatterns)).toBeTruthy();
    expect(within(scanPanel).getByText('.svn')).toBeTruthy();
    expect(within(scanPanel).queryByText('node_modules')).toBeNull();
    expect(within(scanPanel).queryByText(/104\.2 GB|310,000/)).toBeNull();
    expect(within(scanPanel).queryByText(/sockets|pipes|devices/i)).toBeNull();
    expect(screen.getByRole('button', { name: 'Submit draft' })).toBeTruthy();
  });

  it('shows no excluded sums when nothing is excluded', async () => {
    const sums = { fileCount: 10435, directoryCount: 40, sizeBytes: 2 * BYTES_IN_GB };
    answerScan([buildScan({ status: 'COMPLETED', included: sums, total: sums })]);
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());

    const scanPanel = await findScanPanel();
    await within(scanPanel).findByText(scanText.result.toBackUp);
    expect(getResultRows(scanPanel)).toEqual([
      [scanText.result.toBackUp, '2 GB'],
      [scanText.result.files, '10,435'],
    ]);
  });

  it('shows the reason and scans again when the scan fails', async () => {
    answerScan([
      buildScan({ status: 'FAILED', failureReason: 'the scan reached its 30-minute limit' }),
    ]);
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());

    expect(await screen.findByText(scanText.failed)).toBeTruthy();
    expect(screen.getByText('the scan reached its 30-minute limit')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Submit draft' })).toBeTruthy();

    answerScan([buildScan({ status: 'COMPLETED' })]);
    await user.click(screen.getByRole('button', { name: scanText.scanAgain }));

    expect(await screen.findByText(scanText.result.toBackUp)).toBeTruthy();
  });

  it('adds whole-path chips for unreadable files and asks for a new test', async () => {
    answerScan([
      buildScan({
        status: 'COMPLETED',
        unreadableCount: 50,
        unreadablePaths: Array.from({ length: 20 }, (_, index) => `/srv/app/secret-${index}.key`),
      }),
    ]);
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    const scanPanel = await findScanPanel();
    expect(
      await within(scanPanel).findByText(
        scanText.result.unreadableTitle.replace('{{count}}', '50'),
      ),
    ).toBeTruthy();
    expect(within(scanPanel).getAllByRole('listitem')).toHaveLength(20);
    await user.click(
      within(scanPanel).getByRole('button', { name: scanText.result.excludeUnreadable }),
    );

    expect(getChipValues()).toHaveLength(20);
    expect(getChipValues()[0]).toBe('/srv/app/secret-0.key');
    expect(screen.queryByRole('region', { name: scanText.title })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
    expect(getTestButton()).toBeTruthy();
  });

  it('offers no exclusion when only a listed path or a path with a wildcard is unreadable', async () => {
    answerScan([
      buildScan({
        status: 'COMPLETED',
        unreadableCount: 2,
        unreadablePaths: ['/srv/app', '/srv/app/a*b.key'],
      }),
    ]);
    renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());

    const scanPanel = await findScanPanel();
    await within(scanPanel).findByText('/srv/app/a*b.key');
    expect(
      within(scanPanel)
        .getAllByRole('listitem')
        .map((listedEntry) => listedEntry.textContent),
    ).toEqual(['/srv/app', '/srv/app/a*b.key']);
    expect(screen.queryByRole('button', { name: scanText.result.excludeUnreadable })).toBeNull();
  });

  it('removes a finished result and asks for a new test when a pattern is added', async () => {
    answerScan([buildScan({ status: 'COMPLETED' })]);
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await screen.findByText(scanText.result.toBackUp);
    await user.type(getPatternInput(), '*.log{Enter}');

    expect(screen.queryByRole('region', { name: scanText.title })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
    expect(getTestButton()).toBeTruthy();
  });

  it('cancels a scan whose start answers after a pattern was added and shows nothing of it', async () => {
    const canceledScanIds: string[] = [];
    const delayedStart = mockApi.delayed({
      method: 'post',
      path: '/file-scans',
      status: 202,
      body: buildScan(),
    });
    mockServer.use(
      mockApi.post('/database-tests', 200, { isConnected: true }),
      delayedStart.handler,
      http.post(`*${API_BASE_PATH}/file-scans/:fileScanId/cancel`, ({ params }) => {
        canceledScanIds.push(String(params.fileScanId));

        return HttpResponse.json(buildScan({ status: 'CANCELED' }));
      }),
    );
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await screen.findByText(scanText.running);
    await user.type(getPatternInput(), '*.log{Enter}');
    delayedStart.release();

    await waitFor(() => expect(canceledScanIds).toEqual(['file-scan-id']));
    expect(screen.queryByRole('region', { name: scanText.title })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
    expect(getTestButton()).toBeTruthy();
  });

  it('cancels a running scan and removes its counters when a pattern is added', async () => {
    const canceledScanIds = answerScan([buildScan({ elapsedSeconds: 1 })]);
    const { user } = renderEditableForm(buildCreateDraft(typedFilesSettings));

    fireEvent.click(getTestButton());
    await findScanPanel();
    await user.type(getPatternInput(), '*.log{Enter}');

    expect(screen.queryByRole('region', { name: scanText.title })).toBeNull();
    await waitFor(() => expect(canceledScanIds).toEqual(['file-scan-id']));
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
    expect(getTestButton()).toBeTruthy();
  });
});
