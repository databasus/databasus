// @vitest-environment happy-dom
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it, vi } from 'vitest';

import type { Storage, StorageSettings } from '@/entities/storages';
import { EditStorageComponent } from '@/features/edit-storage/ui/edit/EditStorageComponent';
import { API_BASE_PATH, type ApiComponents } from '@/shared/api';
import { activateSession } from '@/shared/auth';
import { useLocale } from '@/shared/i18n';
import { en } from '@/shared/i18n/locales/en';
import { ru } from '@/shared/i18n/locales/ru';
import { mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { watchNoticeTimer } from '@/shared/lib/test/noticeTimer';
import { createPendingApiResponse } from '@/shared/lib/test/pendingApiResponse';
import { renderScreen } from '@/shared/lib/test/renderScreen';
import { stubClipboard, stubClipboardUnavailable } from '@/shared/lib/test/stubClipboard';

const mockServer = setUpMockApi();

afterEach(() => {
  vi.restoreAllMocks();
});

const savedS3Storage = {
  id: 'storage-id',
  workspaceId: 'workspace-id',
  name: 'Offsite backups',
  settings: {
    type: 'S3',
    s3Bucket: 'databasus-backups',
    s3Region: 'eu-central-1',
    isVirtualHostedStyle: false,
    isSkipTlsVerify: false,
  },
} satisfies Storage;

const savedStorageEditor = (storage: Storage, workspaceId = 'workspace-id') => (
  <EditStorageComponent
    workspaceId={workspaceId}
    isShowClose={false}
    onClose={() => {}}
    isShowName
    editingStorage={storage}
    onChanged={() => {}}
  />
);

const renderSavedStorageForm = (storage: Storage) => renderScreen(savedStorageEditor(storage));

// Records every update the form sends and answers it with the storage the update describes.
const mockUpdate = () => {
  const sentUpdates: ApiComponents['schemas']['StorageUpdate'][] = [];
  mockServer.use(
    http.put(`*${API_BASE_PATH}/storages/:storageId`, async ({ request }) => {
      const sentUpdate = (await request.json()) as ApiComponents['schemas']['StorageUpdate'];
      sentUpdates.push(sentUpdate);

      return HttpResponse.json({
        ...savedS3Storage,
        name: sentUpdate.name,
        settings: sentUpdate.settings,
      });
    }),
  );

  return sentUpdates;
};

describe('EditStorageComponent', () => {
  it('shows the type of a saved storage as text instead of a type selector', () => {
    renderSavedStorageForm(savedS3Storage);
    expect(screen.getByText('S3')).toBeTruthy();
    expect(screen.queryByRole('combobox')).toBeNull();
  });

  it('leaves no notice timer running after the form unmounts', async () => {
    mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
    const noticeTimer = watchNoticeTimer(4_000);
    const view = renderSavedStorageForm(savedS3Storage);

    fireEvent.change(screen.getByDisplayValue('Offsite backups'), {
      target: { value: 'Renamed backups' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));
    await waitFor(() => expect(noticeTimer.getStartedCount()).toBeGreaterThan(0));
    view.unmount();

    expect(noticeTimer.getLeftRunningCount()).toBe(0);
  });

  it('sends no keys when a renamed S3 storage is saved', async () => {
    mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
    const sentUpdates = mockUpdate();
    renderSavedStorageForm(savedS3Storage);

    fireEvent.change(screen.getByDisplayValue('Offsite backups'), {
      target: { value: 'Renamed backups' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(sentUpdates).toHaveLength(1));
    expect(sentUpdates[0]).toEqual({
      name: 'Renamed backups',
      settings: {
        type: 'S3',
        s3Bucket: 'databasus-backups',
        s3Region: 'eu-central-1',
        isVirtualHostedStyle: false,
        isSkipTlsVerify: false,
      },
    });
  });

  it.each(['COLD', 'DEEP_ARCHIVE'])(
    'preserves %s when only the storage name changes',
    async (storageClass) => {
      mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
      const sentUpdates = mockUpdate();
      renderSavedStorageForm({
        ...savedS3Storage,
        settings: { ...savedS3Storage.settings, s3StorageClass: storageClass },
      });

      expect(screen.getByDisplayValue(storageClass)).toBeTruthy();

      fireEvent.change(screen.getByDisplayValue('Offsite backups'), {
        target: { value: 'Renamed backups' },
      });
      fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));
      fireEvent.click(await screen.findByRole('button', { name: 'Save' }));

      await waitFor(() => expect(sentUpdates).toHaveLength(1));
      expect(sentUpdates[0].settings).toMatchObject({ s3StorageClass: storageClass });
    },
  );

  it('saves a custom class when it is entered in the storage editor', async () => {
    mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
    const sentUpdates = mockUpdate();
    renderSavedStorageForm(savedS3Storage);

    fireEvent.click(screen.getByText('Advanced settings'));
    fireEvent.change(screen.getByRole('combobox', { name: 'Storage class' }), {
      target: { value: 'CUSTOM_ARCHIVE' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(sentUpdates).toHaveLength(1));
    expect(sentUpdates[0].settings).toMatchObject({ s3StorageClass: 'CUSTOM_ARCHIVE' });
  });

  it("shows the storage's error when the connection test fails", async () => {
    mockServer.use(
      mockApi.post('/storage-tests', 200, {
        isConnected: false,
        error: 'the bucket databasus-backups does not exist',
      }),
    );
    renderSavedStorageForm(savedS3Storage);

    fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));

    expect(
      await screen.findByText(
        'The storage could not be reached: the bucket databasus-backups does not exist',
      ),
    ).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
  });
});

it.each(
  ['settings', 'workspace', 'storage', 'session', 'unmount'].flatMap((changedContext) =>
    ['success', 'network failure'].map((outcome) => ({ changedContext, outcome })),
  ),
)(
  'ignores a connection test $outcome after the $changedContext changes',
  async ({ changedContext, outcome }) => {
    activateSession({ userId: 'owner-id' });
    const previousTest = createPendingApiResponse();
    const currentTest = createPendingApiResponse();
    const fetchObservation = vi.spyOn(globalThis, 'fetch');
    const alert = vi.spyOn(window, 'alert').mockImplementation(() => {});
    let testRequests = 0;

    mockServer.use(
      http.post(`*${API_BASE_PATH}/storage-tests`, () => {
        testRequests++;
        return testRequests === 1 ? previousTest.response : currentTest.response;
      }),
    );

    const screenView = renderSavedStorageForm(savedS3Storage);

    fireEvent.click(screen.getByRole('button', { name: /Test connection/ }));

    await waitFor(() => expect(testRequests).toBe(1));

    if (changedContext === 'settings')
      fireEvent.change(screen.getByDisplayValue('databasus-backups'), {
        target: { value: 'replacement-bucket' },
      });

    if (changedContext === 'workspace')
      screenView.rerender(savedStorageEditor(savedS3Storage, 'replacement-workspace'));

    if (changedContext === 'storage')
      screenView.rerender(savedStorageEditor({ ...savedS3Storage, id: 'replacement-storage' }));

    if (changedContext === 'session') act(() => activateSession({ userId: 'owner-id' }));

    if (changedContext === 'unmount') screenView.unmount();
    else {
      fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), {
        target: { value: 'Current draft' },
      });
      fireEvent.click(await screen.findByRole('button', { name: /Test connection/ }));

      await waitFor(() => expect(testRequests).toBe(2));
    }
    await act(async () => {
      previousTest.respond(
        outcome === 'success' ? HttpResponse.json({ isConnected: true }) : HttpResponse.error(),
      );
      await fetchObservation.mock.results[0].value.catch(() => undefined);
    });

    expect(alert).not.toHaveBeenCalled();

    const currentEditor = screen.queryByRole('region', { name: 'Storage settings' });

    expect(currentEditor && within(currentEditor).queryByRole('alert')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();

    if (changedContext !== 'unmount') {
      expect(
        (screen.getByRole('button', { name: /Test connection/ }) as HTMLButtonElement).disabled,
      ).toBe(true);

      currentTest.respond(HttpResponse.json({ isConnected: true }));

      expect(await screen.findByRole('button', { name: 'Save' })).toBeTruthy();
    }
  },
);

const savedSftpStorage = (authMethods: ('PASSWORD' | 'PRIVATE_KEY')[]): Storage => ({
  id: 'sftp-id',
  workspaceId: 'workspace-id',
  name: 'SFTP archive',
  settings: {
    type: 'SFTP',
    host: 'sftp.example.com',
    port: 22,
    username: 'backup',
    authMethods,
    isSkipHostKeyVerify: false,
  },
});

const selectSftpMethods = async (user: ReturnType<typeof renderScreen>['user'], label: string) => {
  await user.click(screen.getByRole('combobox', { name: 'Auth method' }));
  await user.click(await screen.findByRole('option', { name: label }));
};

describe('SFTP credentials', () => {
  it('requires another test when a completed overlapping test used the previous saved credentials', async () => {
    const storage = savedSftpStorage(['PASSWORD']);
    const pendingSave = mockApi.delayed({
      method: 'put',
      path: '/storages/{storageId}',
      status: 200,
      body: storage,
    });
    mockServer.use(pendingSave.handler, mockApi.post('/storage-tests', 200, { isConnected: true }));
    const { user } = renderSavedStorageForm(storage);
    const passwordInput = screen.getByLabelText('Password', { exact: true });

    fireEvent.change(passwordInput, { target: { value: 'replacement-password' } });
    await user.click(screen.getByRole('button', { name: 'Test connection' }));
    await user.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() =>
      expect(mockServer.getRequests().filter((request) => request.method === 'PUT')).toHaveLength(
        1,
      ),
    );

    fireEvent.change(passwordInput, { target: { value: '' } });
    fireEvent.change(screen.getByLabelText('Path'), { target: { value: '/new-path' } });
    await user.click(screen.getByRole('button', { name: 'Test connection' }));
    await screen.findByRole('button', { name: 'Save' });

    pendingSave.release();

    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Test connection' })).toBeTruthy(),
    );
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
    expect((passwordInput as HTMLInputElement).value).toBe('');
    expect(screen.getByDisplayValue('/new-path')).toBeTruthy();

    await user.click(screen.getByRole('button', { name: 'Test connection' }));

    expect(await screen.findByRole('button', { name: 'Save' })).toBeTruthy();
    expect(mockServer.getRequests().filter((request) => request.method === 'POST')).toHaveLength(3);
  });

  it.each([
    {
      outcome: 'success',
      scenario: 'allows retesting a newer draft after a save invalidates a pending successful test',
    },
    {
      outcome: 'network failure',
      scenario: 'allows retesting a newer draft after a save invalidates a pending failed test',
    },
  ])('$scenario', async ({ outcome }) => {
    const pendingSave = createPendingApiResponse();
    const pendingTest = createPendingApiResponse();
    const fetchObservation = vi.spyOn(globalThis, 'fetch');
    const alert = vi.spyOn(window, 'alert').mockImplementation(() => {});
    const sentUpdates: ApiComponents['schemas']['StorageUpdate'][] = [];
    let testRequests = 0;
    const storage = savedSftpStorage(['PASSWORD']);

    mockServer.use(
      http.post(`*${API_BASE_PATH}/storage-tests`, () => {
        testRequests++;
        return testRequests === 2 ? pendingTest.response : HttpResponse.json({ isConnected: true });
      }),
      http.put(`*${API_BASE_PATH}/storages/sftp-id`, async ({ request }) => {
        sentUpdates.push((await request.json()) as ApiComponents['schemas']['StorageUpdate']);
        return sentUpdates.length === 1 ? pendingSave.response : HttpResponse.json(storage);
      }),
    );

    const { user } = renderSavedStorageForm(storage);
    const passwordInput = screen.getByLabelText('Password', { exact: true });

    await user.type(passwordInput, 'submitted-password');
    await user.click(screen.getByRole('button', { name: 'Test connection' }));
    await user.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(sentUpdates).toHaveLength(1));

    const savingFetch =
      fetchObservation.mock.results[fetchObservation.mock.results.length - 1].value;

    await user.clear(passwordInput);
    await user.type(passwordInput, 'newer-password');
    await user.click(screen.getByRole('button', { name: 'Test connection' }));

    await waitFor(() => expect(testRequests).toBe(2));

    const testingFetch =
      fetchObservation.mock.results[fetchObservation.mock.results.length - 1].value;

    await act(async () => {
      pendingSave.respond(HttpResponse.json(storage));
      await savingFetch;
    });

    await waitFor(() =>
      expect(
        (screen.getByRole('button', { name: /Test connection/ }) as HTMLButtonElement).disabled,
      ).toBe(false),
    );
    expect((passwordInput as HTMLInputElement).value).toBe('newer-password');

    await act(async () => {
      pendingTest.respond(
        outcome === 'success' ? HttpResponse.json({ isConnected: true }) : HttpResponse.error(),
      );
      await testingFetch.catch(() => undefined);
    });

    expect(alert).not.toHaveBeenCalled();

    const currentEditor = screen.queryByRole('region', { name: 'Storage settings' });

    expect(currentEditor && within(currentEditor).queryByRole('alert')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();

    await user.click(screen.getByRole('button', { name: /Test connection/ }));
    await user.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(sentUpdates).toHaveLength(2));

    expect(sentUpdates[1].settings).toMatchObject({ password: 'newer-password' });
  });

  it.each([
    { methods: ['PASSWORD'] as ('PASSWORD' | 'PRIVATE_KEY')[], hasPassword: true, hasKey: false },
    {
      methods: ['PRIVATE_KEY'] as ('PASSWORD' | 'PRIVATE_KEY')[],
      hasPassword: false,
      hasKey: true,
    },
    {
      methods: ['PASSWORD', 'PRIVATE_KEY'] as ('PASSWORD' | 'PRIVATE_KEY')[],
      hasPassword: true,
      hasKey: true,
    },
  ])(
    'preserves selected saved credentials when renaming $methods',
    async ({ methods, hasPassword, hasKey }) => {
      const storage = savedSftpStorage(methods);
      const sentUpdates: ApiComponents['schemas']['StorageUpdate'][] = [];
      mockServer.use(
        mockApi.post('/storage-tests', 200, { isConnected: true }),
        http.put(`*${API_BASE_PATH}/storages/sftp-id`, async ({ request }) => {
          sentUpdates.push((await request.json()) as ApiComponents['schemas']['StorageUpdate']);
          return HttpResponse.json({ ...storage, name: 'Renamed archive' });
        }),
      );
      const { user } = renderSavedStorageForm(storage);

      expect(!!screen.queryByLabelText('Password', { exact: true })).toBe(hasPassword);
      expect(!!screen.queryByRole('textbox', { name: 'Private key' })).toBe(hasKey);

      if (hasPassword)
        expect(screen.getByText('A password is saved. Leave blank to keep it.')).toBeTruthy();

      if (hasKey)
        expect(screen.getByText('A private key is saved. Leave blank to keep it.')).toBeTruthy();

      await user.clear(screen.getByRole('textbox', { name: 'Name' }));
      await user.type(screen.getByRole('textbox', { name: 'Name' }), 'Renamed archive');
      await user.click(screen.getByRole('button', { name: 'Test connection' }));
      await user.click(await screen.findByRole('button', { name: 'Save' }));

      await waitFor(() => expect(sentUpdates).toHaveLength(1));

      expect(sentUpdates[0].settings).toEqual(storage.settings);
    },
  );

  it('requires a new credential and invalidates approval when methods change', async () => {
    mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
    const { user } = renderSavedStorageForm(savedSftpStorage(['PASSWORD']));

    fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), {
      target: { value: 'Renamed SFTP' },
    });

    await user.click(screen.getByRole('button', { name: 'Test connection' }));

    expect(await screen.findByRole('button', { name: 'Save' })).toBeTruthy();

    await selectSftpMethods(user, 'Private key');

    expect(screen.queryByLabelText('Password', { exact: true })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
    expect(screen.getByText('Enter a private key for this method.')).toBeTruthy();
    expect(
      (screen.getByRole('button', { name: 'Test connection' }) as HTMLButtonElement).disabled,
    ).toBe(true);

    await user.type(screen.getByRole('textbox', { name: 'Private key' }), 'replacement-key');

    expect(
      (screen.getByRole('button', { name: 'Test connection' }) as HTMLButtonElement).disabled,
    ).toBe(false);

    await selectSftpMethods(user, 'Password');
    await selectSftpMethods(user, 'Private key');

    expect(
      (screen.getByRole('textbox', { name: 'Private key' }) as HTMLTextAreaElement).value,
    ).toBe('');
    expect(
      (screen.getByRole('button', { name: 'Test connection' }) as HTMLButtonElement).disabled,
    ).toBe(true);
  });

  it('retains persisted credentials when an unsaved method change is undone', async () => {
    const { user } = renderSavedStorageForm(savedSftpStorage(['PASSWORD', 'PRIVATE_KEY']));

    await user.type(screen.getByLabelText('Password', { exact: true }), 'discarded-password');
    await selectSftpMethods(user, 'Private key');
    await selectSftpMethods(user, 'Password and private key');

    expect((screen.getByLabelText('Password', { exact: true }) as HTMLInputElement).value).toBe('');
    expect(
      (screen.getByRole('button', { name: 'Test connection' }) as HTMLButtonElement).disabled,
    ).toBe(false);
  });

  it.each([
    {
      hasNewerInput: false,
      scenario: 'clears submitted credentials when the input is unchanged during saving',
    },
    {
      hasNewerInput: true,
      scenario: 'preserves newer credentials when the input changes during saving',
    },
  ])('$scenario', async ({ hasNewerInput }) => {
    const pendingSave = createPendingApiResponse();
    const requests: ApiComponents['schemas']['StorageUpdate'][] = [];

    mockServer.use(
      mockApi.post('/storage-tests', 200, { isConnected: true }),
      http.put(`*${API_BASE_PATH}/storages/sftp-id`, async ({ request }) => {
        requests.push((await request.json()) as ApiComponents['schemas']['StorageUpdate']);
        return requests.length === 1
          ? pendingSave.response
          : HttpResponse.json(savedSftpStorage(['PASSWORD', 'PRIVATE_KEY']));
      }),
    );

    const { user } = renderSavedStorageForm(savedSftpStorage(['PASSWORD', 'PRIVATE_KEY']));

    await user.type(screen.getByLabelText('Password', { exact: true }), 'submitted-password');
    await user.click(screen.getByRole('button', { name: 'Test connection' }));
    await user.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(requests).toHaveLength(1));

    if (hasNewerInput) {
      await user.clear(screen.getByLabelText('Password', { exact: true }));
      await user.type(screen.getByLabelText('Password', { exact: true }), 'newer-password');
    }

    pendingSave.respond(HttpResponse.json(savedSftpStorage(['PASSWORD', 'PRIVATE_KEY'])));

    await waitFor(() =>
      expect((screen.getByLabelText('Password', { exact: true }) as HTMLInputElement).value).toBe(
        hasNewerInput ? 'newer-password' : '',
      ),
    );

    await user.type(screen.getByRole('textbox', { name: 'Path' }), 'other-path');
    await user.click(screen.getByRole('button', { name: 'Test connection' }));
    await user.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(requests).toHaveLength(2));
    expect(requests[0].settings).toMatchObject({
      password: 'submitted-password',
      authMethods: ['PASSWORD', 'PRIVATE_KEY'],
    });
    expect(requests[0].settings).not.toHaveProperty('privateKey');

    if (hasNewerInput) expect(requests[1].settings).toHaveProperty('password', 'newer-password');
    else expect(requests[1].settings).not.toHaveProperty('password');

    expect(requests[1].settings).not.toHaveProperty('privateKey');
  });
});

function LocaleControl() {
  const { setLocale } = useLocale();
  return <button onClick={() => setLocale('ru')}>Russian</button>;
}

it('translates guidance and validation while preserving the SFTP draft when the locale changes', async () => {
  const { user } = renderScreen(
    <>
      <LocaleControl />
      {savedStorageEditor(savedSftpStorage(['PASSWORD']))}
    </>,
  );

  await user.type(screen.getByRole('textbox', { name: 'Path' }), 'draft-path');
  await selectSftpMethods(user, en.storages.sftpAuthMethods.both);

  expect(screen.getByText(en.storages.edit.sftp.savedPassword)).toBeTruthy();
  expect(screen.getByText(en.storages.edit.sftp.requiredPrivateKey)).toBeTruthy();

  await user.click(screen.getByRole('button', { name: 'Russian' }));

  expect(screen.getByText(ru.storages.edit.sftp.savedPassword)).toBeTruthy();
  expect(screen.getByText(ru.storages.edit.sftp.requiredPrivateKey)).toBeTruthy();
  expect(
    (
      screen.getByRole('textbox', {
        name: ru.storages.fields.path,
      }) as HTMLInputElement
    ).value,
  ).toBe('draft-path');
  expect(
    (screen.getByRole('button', { name: ru.storages.actions.testConnection }) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
});

it.each(
  ['workspace', 'storage', 'session', 'unmount'].flatMap((changedContext) =>
    ['success', 'failure'].map((outcome) => ({ changedContext, outcome })),
  ),
)(
  'ignores a pending SFTP save $outcome after the $changedContext changes',
  async ({ changedContext, outcome }) => {
    activateSession({ userId: 'owner-id' });
    const pendingSave = createPendingApiResponse();
    const alert = vi.spyOn(window, 'alert').mockImplementation(() => {});
    const onChanged = vi.fn();
    const fetchObservation = vi.spyOn(globalThis, 'fetch');
    let saveRequests = 0;

    const editor = (storage: Storage, workspaceId = 'workspace-id') => (
      <EditStorageComponent
        workspaceId={workspaceId}
        editingStorage={storage}
        onChanged={onChanged}
        isShowName
        isShowClose={false}
        onClose={() => {}}
      />
    );

    mockServer.use(
      mockApi.post('/storage-tests', 200, { isConnected: true }),
      http.put(`*${API_BASE_PATH}/storages/sftp-id`, () => {
        saveRequests++;
        return pendingSave.response;
      }),
    );

    const storage = savedSftpStorage(['PRIVATE_KEY']);
    const view = renderScreen(editor(storage));

    await view.user.type(screen.getByRole('textbox', { name: 'Private key' }), 'submitted-key');
    await view.user.click(screen.getByRole('button', { name: 'Test connection' }));
    await view.user.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(saveRequests).toBe(1));

    const savingFetch =
      fetchObservation.mock.results[fetchObservation.mock.results.length - 1].value;

    if (changedContext === 'workspace') view.rerender(editor(storage, 'other-workspace'));

    if (changedContext === 'storage') view.rerender(editor({ ...storage, id: 'other-storage' }));

    if (changedContext === 'session') act(() => activateSession({ userId: 'owner-id' }));

    if (changedContext === 'unmount') view.unmount();
    await act(async () => {
      pendingSave.respond(
        outcome === 'success'
          ? HttpResponse.json(storage)
          : HttpResponse.json({ code: 'invalid_request' }, { status: 400 }),
      );
      await savingFetch;
    });

    expect(onChanged).not.toHaveBeenCalled();
    expect(alert).not.toHaveBeenCalled();

    const currentEditor = screen.queryByRole('region', { name: 'Storage settings' });

    expect(currentEditor && within(currentEditor).queryByRole('alert')).toBeNull();
  },
);

it('requires the removed key when it is selected again after a successful method switch', async () => {
  mockServer.use(
    mockApi.post('/storage-tests', 200, { isConnected: true }),
    mockApi.put('/storages/{storageId}', 200, savedSftpStorage(['PASSWORD'])),
  );
  const { user } = renderSavedStorageForm(savedSftpStorage(['PRIVATE_KEY']));

  await selectSftpMethods(user, 'Password');

  await user.type(screen.getByLabelText('Password'), 'new-password');
  await user.click(screen.getByRole('button', { name: 'Test connection' }));
  await user.click(await screen.findByRole('button', { name: 'Save' }));

  await waitFor(() =>
    expect((screen.getByLabelText('Password') as HTMLInputElement).value).toBe(''),
  );

  await selectSftpMethods(user, 'Private key');

  expect(screen.queryByText('A private key is saved. Leave blank to keep it.')).toBeNull();
  expect(screen.getByText('Enter a private key for this method.')).toBeTruthy();
  expect(
    (screen.getByRole('button', { name: 'Test connection' }) as HTMLButtonElement).disabled,
  ).toBe(true);
});

const providerStorages: {
  provider: string;
  typeLabel: string;
  authMethodLabel?: string;
  entered: Record<string, string>;
  secretLabels: Record<string, string>;
  sentOnCreate: StorageSettings;
  saved: StorageSettings;
}[] = [
  {
    provider: 'NAS',
    typeLabel: 'NAS',
    entered: {
      Host: 'nas.example.com',
      Share: 'backups',
      Username: 'backup',
      Password: 'nas-password',
    },
    secretLabels: { password: 'Password' },
    sentOnCreate: {
      type: 'NAS',
      host: 'nas.example.com',
      port: 445,
      share: 'backups',
      username: 'backup',
      password: 'nas-password',
      isSsl: false,
    },
    saved: {
      type: 'NAS',
      host: 'nas.example.com',
      port: 445,
      share: 'backups',
      username: 'backup',
      isSsl: false,
    },
  },
  {
    provider: 'Azure with an account key',
    typeLabel: 'Azure Blob Storage',
    entered: {
      'Account name': 'databasusaccount',
      'Account key': 'azure-account-key',
      'Container name': 'backups',
    },
    secretLabels: { accountKey: 'Account key' },
    sentOnCreate: {
      type: 'AZURE_BLOB',
      authMethod: 'ACCOUNT_KEY',
      accountName: 'databasusaccount',
      accountKey: 'azure-account-key',
      containerName: 'backups',
    },
    saved: {
      type: 'AZURE_BLOB',
      authMethod: 'ACCOUNT_KEY',
      accountName: 'databasusaccount',
      containerName: 'backups',
    },
  },
  {
    provider: 'Azure with a connection string',
    typeLabel: 'Azure Blob Storage',
    authMethodLabel: 'Connection string',
    entered: {
      Connection: 'DefaultEndpointsProtocol=https;AccountName=databasusaccount',
      'Container name': 'backups',
    },
    secretLabels: { connectionString: 'Connection' },
    sentOnCreate: {
      type: 'AZURE_BLOB',
      authMethod: 'CONNECTION_STRING',
      connectionString: 'DefaultEndpointsProtocol=https;AccountName=databasusaccount',
      containerName: 'backups',
    },
    saved: { type: 'AZURE_BLOB', authMethod: 'CONNECTION_STRING', containerName: 'backups' },
  },
  {
    provider: 'FTP',
    typeLabel: 'FTP',
    entered: { Host: 'ftp.example.com', Username: 'backup', Password: 'ftp-password' },
    secretLabels: { password: 'Password' },
    sentOnCreate: {
      type: 'FTP',
      host: 'ftp.example.com',
      port: 21,
      username: 'backup',
      password: 'ftp-password',
      isSsl: false,
      isSkipTlsVerify: false,
    },
    saved: {
      type: 'FTP',
      host: 'ftp.example.com',
      port: 21,
      username: 'backup',
      isSsl: false,
      isSkipTlsVerify: false,
    },
  },
];

// Their rename and secret rules belong to the provider tests above, so only creation is listed here.
const providerStoragesCreatedOnly: Pick<
  (typeof providerStorages)[number],
  'provider' | 'typeLabel' | 'authMethodLabel' | 'entered' | 'sentOnCreate'
>[] = [
  {
    provider: 'S3',
    typeLabel: 'S3',
    entered: {
      'S3 Bucket': 'databasus-backups',
      Region: 'eu-central-1',
      'Access key': 'entered-access-key',
      'Secret key': 'entered-secret-key',
      Endpoint: 'https://s3.example.com',
    },
    sentOnCreate: {
      type: 'S3',
      s3Bucket: 'databasus-backups',
      s3Region: 'eu-central-1',
      s3AccessKey: 'entered-access-key',
      s3SecretKey: 'entered-secret-key',
      s3Endpoint: 'https://s3.example.com',
      isVirtualHostedStyle: false,
      isSkipTlsVerify: false,
    },
  },
  {
    provider: 'SFTP with a password',
    typeLabel: 'SFTP',
    entered: {
      Host: 'sftp.example.com',
      Username: 'backup',
      Password: 'sftp-password',
      Path: '/backups',
    },
    sentOnCreate: {
      type: 'SFTP',
      host: 'sftp.example.com',
      port: 22,
      username: 'backup',
      authMethods: ['PASSWORD'],
      password: 'sftp-password',
      path: '/backups',
      isSkipHostKeyVerify: false,
    },
  },
];

const getProviderField = (label: string) =>
  screen.getByLabelText(label, { selector: 'input:not([type="radio"]),textarea' });

const invalidEndpoint = 'https://gateway/s3//';
const savedS3StorageAt = (s3Endpoint: string): Storage => ({
  ...savedS3Storage,
  settings: { ...savedS3Storage.settings, s3Endpoint },
});

const getTestButton = () =>
  screen.getByRole('button', { name: 'Test connection' }) as HTMLButtonElement;

const fillProviderFields = (fields: Record<string, string>) => {
  for (const [label, value] of Object.entries(fields))
    fireEvent.change(getProviderField(label), { target: { value } });
};

const s3Keys = { 'Access key': 'new-access-key', 'Secret key': 'new-secret-key' };

// Records every storage the form creates and answers it with the storage the request describes.
const mockCreation = () => {
  const sentStorages: ApiComponents['schemas']['StorageCreate'][] = [];
  mockServer.use(
    mockApi.post('/storage-tests', 200, { isConnected: true }),
    http.post(`*${API_BASE_PATH}/storages`, async ({ request }) => {
      const sentStorage = (await request.json()) as ApiComponents['schemas']['StorageCreate'];
      sentStorages.push(sentStorage);

      return HttpResponse.json(
        { ...sentStorage, id: 'created-storage', workspaceId: 'workspace-id' },
        { status: 201 },
      );
    }),
  );

  return sentStorages;
};

const renderNewStorageForm = async (typeLabel: string) => {
  const view = renderScreen(
    <EditStorageComponent
      workspaceId="workspace-id"
      isShowClose={false}
      onClose={() => {}}
      isShowName
      onChanged={() => {}}
    />,
  );

  fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), {
    target: { value: 'New storage' },
  });
  await view.user.click(screen.getByRole('combobox', { name: 'Type' }));
  fireEvent.click(await screen.findByRole('option', { name: typeLabel }));

  return view;
};

describe('EditStorageComponent providers', () => {
  it.each([...providerStorages, ...providerStoragesCreatedOnly])(
    'sends the entered settings when a $provider storage is created',
    async ({ typeLabel, authMethodLabel, entered, sentOnCreate }) => {
      const sentStorages = mockCreation();
      await renderNewStorageForm(typeLabel);

      if (authMethodLabel) fireEvent.click(screen.getByRole('radio', { name: authMethodLabel }));
      fillProviderFields(entered);
      fireEvent.click(screen.getByRole('button', { name: /Test connection/ }));
      fireEvent.click(await screen.findByRole('button', { name: 'Save' }));

      await waitFor(() => expect(sentStorages).toHaveLength(1));
      expect(sentStorages[0]).toMatchObject({ name: 'New storage', settings: sentOnCreate });
      expect(sentStorages[0].settings).toEqual(sentOnCreate);
    },
  );

  it.each(providerStorages)(
    'omits every secret when a saved $provider storage is renamed',
    async ({ saved }) => {
      mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
      const sentUpdates = mockUpdate();
      renderSavedStorageForm({ ...savedS3Storage, settings: saved });

      fireEvent.change(screen.getByDisplayValue('Offsite backups'), {
        target: { value: 'Renamed backups' },
      });
      fireEvent.click(screen.getByRole('button', { name: /Test connection/ }));
      fireEvent.click(await screen.findByRole('button', { name: 'Save' }));

      await waitFor(() => expect(sentUpdates).toHaveLength(1));
      expect(sentUpdates[0]).toEqual({ name: 'Renamed backups', settings: saved });
    },
  );

  it.each(providerStorages)(
    'sends the replacement when a secret of a saved $provider storage is entered again',
    async ({ saved, secretLabels }) => {
      mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
      const sentUpdates = mockUpdate();
      renderSavedStorageForm({ ...savedS3Storage, settings: saved });

      for (const [secretField, label] of Object.entries(secretLabels))
        fireEvent.change(getProviderField(label), { target: { value: `new-${secretField}` } });
      fireEvent.click(screen.getByRole('button', { name: /Test connection/ }));
      fireEvent.click(await screen.findByRole('button', { name: 'Save' }));

      await waitFor(() => expect(sentUpdates).toHaveLength(1));
      expect(sentUpdates[0].settings).toEqual({
        ...saved,
        ...Object.fromEntries(
          Object.keys(secretLabels).map((secretField) => [secretField, `new-${secretField}`]),
        ),
      });
    },
  );

  it('sends the password and the private key when an SFTP storage is created with both methods', async () => {
    const sentStorages = mockCreation();
    const { user } = await renderNewStorageForm('SFTP');

    await selectSftpMethods(user, 'Password and private key');
    fireEvent.change(getProviderField('Host'), { target: { value: 'sftp.example.com' } });
    fireEvent.change(getProviderField('Username'), { target: { value: 'backup' } });
    fireEvent.change(getProviderField('Password'), { target: { value: 'sftp-password' } });
    fireEvent.change(getProviderField('Private key'), { target: { value: 'sftp-private-key' } });
    fireEvent.click(screen.getByRole('button', { name: /Test connection/ }));
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(sentStorages).toHaveLength(1));
    expect(sentStorages[0].settings).toEqual({
      type: 'SFTP',
      host: 'sftp.example.com',
      port: 22,
      username: 'backup',
      authMethods: ['PASSWORD', 'PRIVATE_KEY'],
      password: 'sftp-password',
      privateKey: 'sftp-private-key',
      isSkipHostKeyVerify: false,
    });
  });

  it.each([
    [undefined, 'Access key'],
    ['gateway:9000/s3', 'Access key'],
    ['http://[fe80::1%25eth0]:9000', 'Secret key'],
    ['http://gateway:9000/', 'Access key'],
    ['http://gateway:9000/s3', 'Secret key'],
    ['', 'Access key'],
  ] as const)(
    'tests and saves S3 endpoint %s after entering %s first',
    async (endpoint, firstKey) => {
      mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
      const sentUpdates = mockUpdate();

      renderSavedStorageForm(
        endpoint === undefined ? savedS3Storage : savedS3StorageAt(invalidEndpoint),
      );

      if (endpoint !== undefined) {
        fillProviderFields({ Endpoint: endpoint });

        expect(getTestButton().disabled).toBe(true);
      }

      const secondKey = firstKey === 'Access key' ? 'Secret key' : 'Access key';

      fillProviderFields({ [firstKey]: s3Keys[firstKey] });

      if (endpoint !== undefined) {
        expect(getTestButton().disabled).toBe(true);
        const description = getProviderField(secondKey).getAttribute('aria-describedby');
        expect(document.getElementById(description ?? '')?.textContent).toBe(
          en.common.messages.addressChangedEnterSecretAgain,
        );
      }

      fillProviderFields({ [secondKey]: s3Keys[secondKey] });
      fireEvent.click(getTestButton());
      fireEvent.click(await screen.findByRole('button', { name: 'Save' }));

      await waitFor(() => expect(sentUpdates).toHaveLength(1));

      const requests = mockServer.getRequests();
      expect(requests.map((request) => request.method)).toEqual(['POST', 'PUT']);

      const settings = {
        ...savedS3Storage.settings,
        s3AccessKey: 'new-access-key',
        s3SecretKey: 'new-secret-key',
        ...(endpoint && { s3Endpoint: endpoint }),
      };

      expect((await requests[0].json()).settings).toStrictEqual(settings);
      expect(sentUpdates[0].settings).toStrictEqual(settings);
    },
  );
});

describe('EditStorageComponent address change', () => {
  const addressChangedMessage = en.common.messages.addressChangedEnterSecretAgain;

  const savedStorageWith = (settings: StorageSettings): Storage => ({
    ...savedS3Storage,
    settings,
  });

  const savedS3AtEndpoint = savedS3StorageAt('https://s3.example.com');

  const savedFtp = savedStorageWith({
    type: 'FTP',
    host: 'ftp.example.com',
    port: 21,
    username: 'backup',
    path: '/backups',
    isSsl: false,
    isSkipTlsVerify: false,
  });

  const savedNas = savedStorageWith({
    type: 'NAS',
    host: 'nas.example.com',
    port: 445,
    share: 'backups',
    username: 'backup',
    isSsl: false,
  });

  const savedAzureWithAccountKey = savedStorageWith({
    type: 'AZURE_BLOB',
    authMethod: 'ACCOUNT_KEY',
    accountName: 'savedaccount',
    containerName: 'backups',
    endpoint: 'https://blob.example.com',
  });

  const savedAzureWithConnectionString = savedStorageWith({
    type: 'AZURE_BLOB',
    authMethod: 'CONNECTION_STRING',
    containerName: 'backups',
    endpoint: 'https://blob.example.com',
  });

  it('takes back the save control when the S3 endpoint changes after a successful test', async () => {
    mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
    renderSavedStorageForm(savedS3AtEndpoint);

    fireEvent.change(screen.getByDisplayValue('Offsite backups'), {
      target: { value: 'Renamed backups' },
    });
    fireEvent.click(getTestButton());
    await screen.findByRole('button', { name: 'Save' });

    fillProviderFields({ Endpoint: 'https://moved.example.com' });

    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(2);
    expect(getTestButton().disabled).toBe(true);

    fillProviderFields({ Endpoint: 'https://s3.example.com' });

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('keeps the typed password in the test request when the FTP host returns to the saved value', async () => {
    const sentTests: ApiComponents['schemas']['StorageSettingsTest'][] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/storage-tests`, async ({ request }) => {
        sentTests.push((await request.json()) as ApiComponents['schemas']['StorageSettingsTest']);

        return HttpResponse.json({ isConnected: true });
      }),
    );
    renderSavedStorageForm(savedFtp);

    fireEvent.change(getProviderField('Host'), { target: { value: 'moved.example.com' } });
    fireEvent.change(getProviderField('Password'), { target: { value: 'typed-password' } });
    expect(screen.queryByText(addressChangedMessage)).toBeNull();

    fireEvent.change(getProviderField('Host'), { target: { value: 'ftp.example.com' } });
    expect((getProviderField('Password') as HTMLInputElement).value).toBe('typed-password');

    fireEvent.click(getTestButton());

    await waitFor(() => expect(sentTests).toHaveLength(1));
    expect(sentTests[0].settings).toMatchObject({ password: 'typed-password' });
  });

  it('offers the test without a password when only the FTP path changes', async () => {
    const sentTests: ApiComponents['schemas']['StorageSettingsTest'][] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/storage-tests`, async ({ request }) => {
        sentTests.push((await request.json()) as ApiComponents['schemas']['StorageSettingsTest']);

        return HttpResponse.json({ isConnected: true });
      }),
    );
    renderSavedStorageForm(savedFtp);

    fireEvent.change(getProviderField('Path'), { target: { value: '/moved' } });

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    fireEvent.click(getTestButton());

    await waitFor(() => expect(sentTests).toHaveLength(1));
    expect(sentTests[0].settings).not.toHaveProperty('password');
  });

  it.each([
    { provider: 'FTP', saved: savedFtp, label: 'Port', movedValue: '2121' },
    { provider: 'NAS', saved: savedNas, label: 'Host', movedValue: 'moved.example.com' },
    { provider: 'NAS', saved: savedNas, label: 'Port', movedValue: '1445' },
  ])(
    'shows the message under the password and offers no test when the $label of a $provider storage changes',
    ({ saved, label, movedValue }) => {
      renderSavedStorageForm(saved);

      fireEvent.change(getProviderField(label), { target: { value: movedValue } });

      expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
      expect(getTestButton().disabled).toBe(true);
    },
  );

  it('asks only for the private key when an SFTP storage moves with only that method selected', async () => {
    const { user } = renderSavedStorageForm(savedSftpStorage(['PASSWORD', 'PRIVATE_KEY']));

    fireEvent.change(getProviderField('Host'), { target: { value: 'moved.example.com' } });
    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(2);
    expect(screen.queryByText(en.storages.edit.sftp.savedPassword)).toBeNull();

    await selectSftpMethods(user, 'Private key');

    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
    expect(screen.queryByText(en.storages.edit.sftp.savedPrivateKey)).toBeNull();
    expect(screen.queryByLabelText('Password', { exact: true })).toBeNull();
    expect(getTestButton().disabled).toBe(true);
  });

  it('shows the saved credential text again when the SFTP host returns to the saved value', () => {
    const storage = savedSftpStorage(['PASSWORD']);
    renderSavedStorageForm(storage);
    const savedHost = (getProviderField('Host') as HTMLInputElement).value;

    fireEvent.change(getProviderField('Host'), { target: { value: 'moved.example.com' } });
    fireEvent.change(getProviderField('Host'), { target: { value: savedHost } });

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(screen.getByText(en.storages.edit.sftp.savedPassword)).toBeTruthy();
    expect(getTestButton().disabled).toBe(false);
  });

  it.each([
    { label: 'Endpoint', movedValue: 'https://moved.example.com' },
    { label: 'Account name', movedValue: 'movedaccount' },
  ])(
    'shows the message under the account key and offers no test when the Azure $label changes',
    ({ label, movedValue }) => {
      renderSavedStorageForm(savedAzureWithAccountKey);

      fireEvent.change(getProviderField(label), { target: { value: movedValue } });

      expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
      expect(getTestButton().disabled).toBe(true);
    },
  );

  it('asks for nothing when the Azure account name is left empty', () => {
    renderSavedStorageForm(
      savedStorageWith({
        type: 'AZURE_BLOB',
        authMethod: 'ACCOUNT_KEY',
        containerName: 'backups',
      }),
    );

    fireEvent.change(getProviderField('Container name'), { target: { value: 'moved-container' } });

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('asks for no secret when the endpoint of an Azure storage with a connection string changes', () => {
    renderSavedStorageForm(savedAzureWithConnectionString);

    fireEvent.click(screen.getByRole('radio', { name: 'Account key' }));
    fireEvent.change(getProviderField('Endpoint'), {
      target: { value: 'https://moved.example.com' },
    });
    fireEvent.click(screen.getByRole('radio', { name: 'Connection string' }));

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });
});

describe('EditStorageComponent Neon Object Storage', () => {
  const neonEndpoint = 'https://br-dark-river-123456.storage.c-9.us-east-2.aws.neon.tech';
  const fakeAccessKey = `nak_live_${'0a1b2c3d'.repeat(4)}`;
  const fakeSecretKey = `nsk_live_${'9f8e7d6c'.repeat(8)}`;
  const consoleBlock = [
    '# S3-compatible storage. Generate a credential to fill in the key ID + secret.',
    `AWS_ENDPOINT_URL_S3="${neonEndpoint}"`,
    `AWS_ACCESS_KEY_ID="${fakeAccessKey}"`,
    `AWS_SECRET_ACCESS_KEY="${fakeSecretKey}"`,
    'AWS_REGION="us-east-2"',
  ].join('\n');
  const blockWithHiddenKeys = [
    `AWS_ENDPOINT_URL_S3="${neonEndpoint}"`,
    'AWS_ACCESS_KEY_ID="••••••••"',
    'AWS_SECRET_ACCESS_KEY="••••••••"',
    'AWS_REGION="us-east-2"',
  ].join('\n');
  const neonPasteTexts = en.storages.edit.s3.neonPaste;

  const getFieldValue = (label: string) => (getProviderField(label) as HTMLInputElement).value;

  it('sends type S3 with the pasted credentials and the typed bucket when a Neon storage is created', async () => {
    const sentStorages = mockCreation();
    const { user } = await renderNewStorageForm('Neon Object Storage');
    stubClipboard(async () => consoleBlock);

    fireEvent.change(getProviderField('S3 Bucket'), { target: { value: 'databasus-bucket' } });
    await user.click(screen.getByRole('button', { name: neonPasteTexts.pasteFromClipboard }));
    await screen.findByDisplayValue(neonEndpoint);
    await user.click(screen.getByRole('button', { name: 'Test connection' }));
    await user.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(sentStorages).toHaveLength(1));
    expect(sentStorages[0].settings).toEqual({
      type: 'S3',
      s3Bucket: 'databasus-bucket',
      s3Region: 'us-east-2',
      s3AccessKey: fakeAccessKey,
      s3SecretKey: fakeSecretKey,
      s3Endpoint: neonEndpoint,
      isVirtualHostedStyle: false,
      isSkipTlsVerify: false,
    });
  });

  it('shows the Neon endpoint and region examples when Neon Object Storage is chosen', async () => {
    await renderNewStorageForm('Neon Object Storage');

    expect(getProviderField('Endpoint').getAttribute('placeholder')).toBe(
      'https://br-<branch>.storage.<cell>.<region>.aws.neon.tech',
    );
    expect(getProviderField('Region').getAttribute('placeholder')).toBe('us-east-2');
  });

  it('keeps the typed bucket when Neon Object Storage is chosen after S3', async () => {
    const { user } = await renderNewStorageForm('S3');

    fireEvent.change(getProviderField('S3 Bucket'), { target: { value: 'typed-bucket' } });
    await user.click(screen.getByRole('combobox', { name: 'Type' }));
    await user.click(await screen.findByRole('option', { name: 'Neon Object Storage' }));

    expect(
      await screen.findByRole('button', { name: neonPasteTexts.pasteFromClipboard }),
    ).toBeTruthy();
    expect(getFieldValue('S3 Bucket')).toBe('typed-bucket');
  });

  it('links to the Russian guide page when the form is in Russian', async () => {
    const { user } = renderScreen(
      <EditStorageComponent
        workspaceId="workspace-id"
        isShowClose={false}
        onClose={() => {}}
        isShowName
        onChanged={() => {}}
      />,
      { locale: 'ru' },
    );

    await user.click(screen.getByRole('combobox', { name: ru.common.fields.type }));
    await user.click(await screen.findByRole('option', { name: 'Neon Object Storage' }));

    expect(
      screen.getByRole('link', { name: ru.storages.edit.s3.neonPaste.guide }).getAttribute('href'),
    ).toBe('https://databasus.com/ru/storages/neon-object-storage/');
    expect(screen.queryByRole('link', { name: ru.storages.edit.s3.cloudflareR2Guide })).toBeNull();
  });

  it('warns and leaves the key fields when the pasted block holds placeholder keys', async () => {
    const { user } = await renderNewStorageForm('Neon Object Storage');
    stubClipboard(async () => blockWithHiddenKeys);

    fireEvent.change(getProviderField('Access key'), { target: { value: 'typed-access-key' } });
    await user.click(screen.getByRole('button', { name: neonPasteTexts.pasteFromClipboard }));

    expect(await screen.findByText(neonPasteTexts.parsedWithoutKeys)).toBeTruthy();
    expect(getFieldValue('Endpoint')).toBe(neonEndpoint);
    expect(getFieldValue('Region')).toBe('us-east-2');
    expect(getFieldValue('Access key')).toBe('typed-access-key');
    expect(getFieldValue('Secret key')).toBe('');
  });

  it('reports an error and changes nothing when the pasted text is unrelated', async () => {
    const { user } = await renderNewStorageForm('Neon Object Storage');
    stubClipboard(async () => 'not a credentials block');

    fireEvent.change(getProviderField('S3 Bucket'), { target: { value: 'typed-bucket' } });
    await user.click(screen.getByRole('button', { name: neonPasteTexts.pasteFromClipboard }));

    expect(await screen.findByText(neonPasteTexts.notNeonCredentials)).toBeTruthy();
    expect(getFieldValue('S3 Bucket')).toBe('typed-bucket');
    for (const label of ['Region', 'Access key', 'Secret key', 'Endpoint'])
      expect(getFieldValue(label)).toBe('');
  });

  it('fills the fields from the offered field when the clipboard API is unavailable', async () => {
    const { user } = await renderNewStorageForm('Neon Object Storage');
    stubClipboardUnavailable();

    await user.click(screen.getByRole('button', { name: neonPasteTexts.pasteFromClipboard }));
    fireEvent.change(await screen.findByRole('textbox', { name: en.app.clipboardPaste.title }), {
      target: { value: consoleBlock },
    });
    await user.click(screen.getByRole('button', { name: en.app.clipboardPaste.submit }));

    await waitFor(() => expect(getFieldValue('Endpoint')).toBe(neonEndpoint));
    expect(getFieldValue('Region')).toBe('us-east-2');
    expect(getFieldValue('Access key')).toBe(fakeAccessKey);
    expect(getFieldValue('Secret key')).toBe(fakeSecretKey);
  });

  it('reports that the clipboard could not be read and changes nothing when reading is refused', async () => {
    const { user } = await renderNewStorageForm('Neon Object Storage');
    stubClipboard(async () => {
      throw new DOMException('Read permission denied', 'NotAllowedError');
    });

    await user.click(screen.getByRole('button', { name: neonPasteTexts.pasteFromClipboard }));

    expect(await screen.findByText(neonPasteTexts.clipboardReadFailed)).toBeTruthy();
    for (const label of ['Region', 'Access key', 'Secret key', 'Endpoint'])
      expect(getFieldValue(label)).toBe('');
  });

  it('sends no request, keeps the secret key masked and shows no key when a block is pasted', async () => {
    const { user } = await renderNewStorageForm('Neon Object Storage');
    stubClipboard(async () => consoleBlock);

    await user.click(screen.getByRole('button', { name: neonPasteTexts.pasteFromClipboard }));
    const confirmation = await screen.findByText(neonPasteTexts.parsed);

    expect(mockServer.getRequests()).toHaveLength(0);
    expect(getProviderField('Secret key').getAttribute('type')).toBe('password');
    expect(getFieldValue('Secret key')).toBe(fakeSecretKey);
    expect(confirmation.textContent).not.toContain(fakeAccessKey);
    expect(document.body.textContent).not.toContain(fakeAccessKey);
    expect(document.body.textContent).not.toContain(fakeSecretKey);
  });

  it('opens a saved storage at a Neon endpoint with the Neon paste and guide link', () => {
    renderSavedStorageForm(savedS3StorageAt(neonEndpoint));

    expect(screen.getByText('S3')).toBeTruthy();
    expect(screen.getByRole('button', { name: neonPasteTexts.pasteFromClipboard })).toBeTruthy();
    expect(screen.getByRole('link', { name: neonPasteTexts.guide }).getAttribute('href')).toBe(
      'https://databasus.com/storages/neon-object-storage/',
    );
  });

  it('opens a saved storage at a Cloudflare R2 endpoint without the Neon paste', () => {
    renderSavedStorageForm(savedS3StorageAt('https://0123456789abcdef.r2.cloudflarestorage.com'));

    expect(screen.queryByRole('button', { name: neonPasteTexts.pasteFromClipboard })).toBeNull();
    expect(screen.queryByRole('link', { name: neonPasteTexts.guide })).toBeNull();
    expect(screen.getByRole('link', { name: en.storages.edit.s3.cloudflareR2Guide })).toBeTruthy();
  });
});

describe('EditStorageComponent local sub-path', () => {
  it('shows the resulting folder while the sub-path is typed and sends it when the storage is saved', async () => {
    const sentStorages = mockCreation();
    await renderNewStorageForm('Local storage');

    fireEvent.click(screen.getByText('Advanced settings'));

    expect(screen.getByText('/databasus-data/backups')).toBeTruthy();
    expect(screen.getByText(en.storages.edit.local.mountHint)).toBeTruthy();

    fireEvent.change(screen.getByRole('textbox', { name: 'Sub-path' }), {
      target: { value: 'nfs/team-a' },
    });

    expect(screen.getByText('/databasus-data/backups/nfs/team-a')).toBeTruthy();
    expect(screen.getByText(en.storages.edit.local.mountHint)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }));

    await waitFor(() => expect(sentStorages).toHaveLength(1));
    expect(sentStorages[0].settings).toEqual({ type: 'LOCAL', subPath: 'nfs/team-a' });
  });

  it('shows the sub-path of a saved local storage in open advanced settings without letting it change', () => {
    renderSavedStorageForm({
      id: 'storage-id',
      workspaceId: 'workspace-id',
      name: 'Team A',
      settings: { type: 'LOCAL', subPath: 'team-a' },
    });

    const subPathField = screen.getByRole('textbox', { name: 'Sub-path' });

    expect(subPathField).toHaveProperty('value', 'team-a');
    expect(subPathField).toHaveProperty('disabled', true);
    expect(screen.getByText('/databasus-data/backups/team-a')).toBeTruthy();
  });
});

describe('S3 deletion protection', () => {
  it('explains protection failures when testing a changed bucket', async () => {
    const sent: unknown[] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/storage-tests`, async ({ request }) => {
        sent.push(await request.json());
        return HttpResponse.json({
          isConnected: false,
          failureCode: 'OBJECT_LOCK_VERIFICATION_FAILED',
          multipartStage: 'READ_BACK',
          error: 'Retention period too short',
        });
      }),
    );
    renderSavedStorageForm({
      ...savedS3Storage,
      settings: {
        ...savedS3Storage.settings,
        type: 'S3',
        s3Bucket: 'original',
        objectLockDays: 30,
        isVirtualHostedStyle: false,
        isSkipTlsVerify: false,
      },
    });
    const duration = screen.getByLabelText(en.storages.lock.label);
    fireEvent.change(duration, { target: { value: '45' } });
    fireEvent.change(getProviderField('S3 Bucket'), { target: { value: 'replacement' } });
    fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(await screen.findByText(en.storages.lock.clearing)).toBeTruthy();
    expect(screen.getByText(/Could not verify protection.*45/)).toBeTruthy();
    expect(screen.getByText('Retention period too short')).toBeTruthy();
    expect(screen.queryByText(en.storages.multipart.read)).toBeNull();
    expect(
      screen.getByRole('link', { name: en.storages.lock.requirements }).getAttribute('href'),
    ).toContain('#s3-object-lock-requirements');
    expect(sent).toEqual([
      expect.objectContaining({
        settings: expect.objectContaining({ s3Bucket: 'replacement', objectLockDays: 45 }),
      }),
    ]);
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
  });
  it('tests the current duration directly after editing a protected draft', async () => {
    const sent: unknown[] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/storage-tests`, async ({ request }) => {
        sent.push(await request.json());
        return HttpResponse.json({ isConnected: true });
      }),
    );
    renderSavedStorageForm(savedS3Storage);
    fireEvent.click(screen.getByText('Advanced settings'));
    const duration = screen.getByLabelText(en.storages.lock.label);
    const testButton = () => screen.getByRole('button', { name: 'Test connection' });
    fireEvent.change(duration, { target: { value: '0' } });
    expect(screen.getByText(en.storages.lock.invalid)).toBeTruthy();
    fireEvent.change(duration, { target: { value: '30' } });
    fireEvent.change(duration, { target: { value: '45' } });
    expect(sent).toHaveLength(0);
    fireEvent.click(testButton());
    expect(screen.queryByRole('dialog')).toBeNull();
    await screen.findByRole('button', { name: 'Save' });
    expect(sent).toEqual([
      expect.objectContaining({ settings: { ...savedS3Storage.settings, objectLockDays: 45 } }),
    ]);
    fireEvent.change(duration, { target: { value: '' } });
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
    expect(testButton()).toBeTruthy();
  });
});
it.each([
  ['INITIATE', 'initiate'],
  ['UPLOAD_PART', 'part'],
  ['COMPLETE', 'complete'],
  ['READ_BACK', 'read'],
] as const)('explains a multipart failure during %s', async (multipartStage, key) => {
  const error = '<b>Provider</b> {{bucket}}';
  mockServer.use(
    mockApi.post('/storage-tests', 200, { isConnected: false, multipartStage, error }),
  );
  renderScreen(
    <>
      <LocaleControl />
      {savedStorageEditor(savedS3Storage)}
    </>,
  );
  fireEvent.change(getProviderField('S3 Bucket'), { target: { value: 'changed' } });
  fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));
  expect(await screen.findByText(en.storages.multipart[key])).toBeTruthy();
  expect(screen.getByText(error)).toBeTruthy();
  expect(screen.queryByText(/could not be reached/)).toBeNull();
  expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'Russian' }));
  expect(await screen.findByText(ru.storages.multipart[key])).toBeTruthy();
  expect(screen.getByText(error)).toBeTruthy();
});

describe('EditStorageComponent S3 endpoint guidance', () => {
  const messages = en.storages.edit.s3;
  const enableVirtualHosting = () => {
    fireEvent.click(screen.getByText('Advanced settings'));
    const toggle = screen.getByRole('checkbox', { name: messages.useVirtualHostedStyle });

    fireEvent.click(toggle);

    return toggle;
  };

  const expectBlocked = (message: string) => {
    expect(mockServer.getRequests()).toHaveLength(0);
    expect(screen.getByText(message)).toBeTruthy();
    expect(getTestButton().disabled).toBe(true);
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
  };

  it('blocks invalid addresses and recovers when only the offending field changes', async () => {
    await renderNewStorageForm('S3');
    fillProviderFields({ 'S3 Bucket': 'archive', ...s3Keys });

    for (const [endpoint, message] of [
      ['https://', messages.invalidHost],
      ['https://{account}.example.com', messages.invalidHost],
      ['http://[fe80::1%25]:9000', messages.invalidHost],
      ['http://[fe80::1%25a%2fb]', messages.invalidHost],
      ['ftp://host', messages.invalidScheme],
      ['https:/host', messages.invalidScheme],
      ['192.168.1.10:/s3', messages.invalidScheme],
      ['[::1]:/s3', messages.invalidScheme],
      ['https://@host', messages.removeCredentials],
      ['https://user:token@host', messages.removeCredentials],
      ['host?', messages.removeSuffix],
      ['host#', messages.removeSuffix],
      ...['/s3//', '/a//b', '/.', '/../b', '/%61', '/a@b', '/a:/b', '/a\\b'].map((path) => [
        'host' + path,
        messages.invalidPath,
      ]),
    ]) {
      fillProviderFields({ Endpoint: endpoint });

      expectBlocked(message);
      expect(document.body.textContent).not.toContain('token');
    }

    for (const endpoint of ['http://192.168.1.10:/s3', 'https://[::1]:/s3', 'gateway/s3']) {
      fillProviderFields({ Endpoint: endpoint });

      expect(getTestButton().disabled).toBe(false);
    }

    const toggle = enableVirtualHosting();

    expectBlocked(messages.disableVirtualHosting);

    fillProviderFields({ Endpoint: 'https://gateway.example.com/' });

    expect((toggle as HTMLInputElement).checked).toBe(true);
    expect(screen.queryByText(messages.disableVirtualHosting)).toBeNull();
    expect(getTestButton().disabled).toBe(false);

    fillProviderFields({ Region: 'us-east-1/path' });

    expect(getTestButton().disabled).toBe(false);

    fillProviderFields({ Endpoint: '' });

    expectBlocked(messages.invalidRegion);
    expect(getProviderField('Region').getAttribute('aria-invalid')).toBe('true');

    for (const region of ['a'.repeat(64), '-a', 'a-']) {
      fillProviderFields({ Region: region });

      expectBlocked(messages.invalidRegion);
    }

    for (const region of ['us-east-1', 'a', 'z'.repeat(63), '']) {
      fillProviderFields({ Region: region });

      expect(screen.queryByText(messages.invalidRegion)).toBeNull();
      expect(getTestButton().disabled).toBe(false);
    }
  });

  it('translates the correction without repeating the pasted address or token', async () => {
    renderScreen(
      <>
        <LocaleControl />
        {savedStorageEditor(savedS3StorageAt(invalidEndpoint))}
      </>,
    );

    expectBlocked(messages.invalidPath);

    fillProviderFields({ Endpoint: 'gateway/s3' });

    expect(screen.getAllByText(en.common.messages.addressChangedEnterSecretAgain)).toHaveLength(2);
    expect(getTestButton().disabled).toBe(true);

    fillProviderFields({ Endpoint: invalidEndpoint });

    expect(screen.queryByText(en.common.messages.addressChangedEnterSecretAgain)).toBeNull();
    expectBlocked(messages.invalidPath);

    const endpoint = 'server.example.com?key=private-token';

    fillProviderFields({ Endpoint: endpoint, ...s3Keys });

    expectBlocked(messages.removeSuffix);

    fireEvent.click(screen.getByRole('button', { name: 'Russian' }));

    expect(await screen.findByText(ru.storages.edit.s3.removeSuffix)).toBeTruthy();
    expect(screen.getByDisplayValue(endpoint)).toBeTruthy();
    expect(document.body.textContent).not.toMatch(/server\.example\.com|private-token/);
  });

  it('reuses saved keys when virtual hosting is switched back off for a gateway', async () => {
    mockServer.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
    const gateway = savedS3StorageAt('https://gateway/s3');

    renderSavedStorageForm(gateway);

    fillProviderFields({ 'S3 Bucket': 'another' });

    const toggle = enableVirtualHosting();

    expectBlocked(messages.disableVirtualHosting);

    fireEvent.click(toggle);
    fireEvent.click(getTestButton());

    await screen.findByRole('button', { name: 'Save' });
    const [request] = mockServer.getRequests();
    expect((await request.json()).settings).toStrictEqual({
      ...gateway.settings,
      s3Bucket: 'another',
    });
  });
});
