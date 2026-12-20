// @vitest-environment happy-dom
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { HttpResponse } from 'msw';
import { describe, expect, it, vi } from 'vitest';

import type { Storage } from '@/entities/storages';
import { EditStorageComponent } from '@/features/edit-storage/ui/edit/EditStorageComponent';
import { inspectApiRequest } from '@/shared/lib/test/inspectApiRequest';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';

const server = setUpMockApi();
const local: Storage = {
  id: 'created-id',
  workspaceId: 'workspace-id',
  name: 'Submitted',
  settings: { type: 'LOCAL' },
};
const props = {
  workspaceId: 'workspace-id',
  isShowName: true,
  isShowClose: true,
  onClose: () => {},
  onChanged: () => {},
};
const changeStorageName = (value: string) =>
  fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), { target: { value } });
const testAndSave = async () => {
  fireEvent.click(screen.getByRole('button', { name: /Test connection/ }));
  fireEvent.click(await screen.findByRole('button', { name: /Save/ }));
};
const s3Draft = {
  name: 'Offsite',
  settings: {
    type: 'S3' as const,
    s3Bucket: 'entered-bucket',
    s3AccessKey: 'entered-access-key',
    s3SecretKey: 'entered-secret-key',
    isVirtualHostedStyle: false,
    isSkipTlsVerify: false,
  },
};
const beginS3Creation = async (onChanged: (storage: Storage) => void = () => {}) => {
  const view = renderScreen(<EditStorageComponent {...props} onChanged={onChanged} />);

  changeStorageName(s3Draft.name);
  await view.user.click(screen.getByRole('combobox', { name: 'Type' }));
  fireEvent.click(await screen.findByRole('option', { name: 'S3' }));
  fireEvent.change(screen.getByRole('textbox', { name: 'S3 Bucket' }), {
    target: { value: s3Draft.settings.s3Bucket },
  });
  fireEvent.change(screen.getByLabelText('Access key'), {
    target: { value: s3Draft.settings.s3AccessKey },
  });
  fireEvent.change(screen.getByLabelText('Secret key'), {
    target: { value: s3Draft.settings.s3SecretKey },
  });

  return view;
};
const expectS3DraftOnForm = () => {
  expect(screen.getByRole('textbox', { name: 'Name' })).toHaveProperty('value', s3Draft.name);
  expect(screen.getByRole('textbox', { name: 'S3 Bucket' })).toHaveProperty(
    'value',
    s3Draft.settings.s3Bucket,
  );
  expect(screen.getByLabelText('Access key')).toHaveProperty('value', s3Draft.settings.s3AccessKey);
  expect(screen.getByLabelText('Secret key')).toHaveProperty('value', s3Draft.settings.s3SecretKey);
};

describe('EditStorageComponent', () => {
  it('publishes a created ID without completing newer edits and updates that ID on the next save', async () => {
    const pending = mockApi.delayed({
      method: 'post',
      path: '/storages',
      status: 201,
      body: local,
    });
    server.use(
      pending.handler,
      mockApi.post('/storage-tests', 200, { isConnected: true }),
      mockApi.put('/storages/{storageId}', 200, { ...local, name: 'Newer' }),
    );

    const onPersisted = vi.fn();
    const onChanged = vi.fn();
    renderScreen(
      <EditStorageComponent {...props} onPersisted={onPersisted} onChanged={onChanged} />,
      { isStrictMode: true },
    );

    changeStorageName('Submitted');
    await testAndSave();

    await waitFor(() =>
      expect(
        server
          .getRequests()
          .some(
            (request) =>
              request.method === 'POST' && new URL(request.url).pathname.endsWith('/storages'),
          ),
      ).toBe(true),
    );

    changeStorageName('Newer');
    pending.release();

    await waitFor(() => expect(onPersisted).toHaveBeenCalledWith(local));
    expect(onChanged).not.toHaveBeenCalled();
    expect(screen.getByDisplayValue('Newer')).toBeTruthy();
    expect(screen.queryByRole('combobox', { name: 'Type' })).toBeNull();

    fireEvent.click(await screen.findByRole('button', { name: /Save/ }));

    await waitFor(() => expect(onChanged).toHaveBeenCalledWith({ ...local, name: 'Newer' }));
    expect(
      server
        .getRequests()
        .filter(
          (request) =>
            request.method === 'POST' && new URL(request.url).pathname.endsWith('/storages'),
        ),
    ).toHaveLength(1);
  });

  it('becomes clean when the name returns to its acknowledged baseline while keeping test approval', async () => {
    server.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
    renderScreen(<EditStorageComponent {...props} editingStorage={local} />);

    changeStorageName('Changed');
    fireEvent.click(screen.getByRole('button', { name: /Test connection/ }));
    await screen.findByRole('button', { name: /Save/ });

    changeStorageName('Submitted');

    expect(screen.queryByRole('button', { name: /Save/ })).toBeNull();

    changeStorageName('Changed again');

    expect(screen.getByRole('button', { name: /Save/ })).toBeTruthy();
  });

  it.each([true, false])(
    'rejects an obsolete test after settings A-to-B-to-A with success=%s',
    async (isConnected) => {
      const pending = mockApi.pending('post', '/storage-tests');
      server.use(pending.handler);
      renderScreen(
        <EditStorageComponent
          {...props}
          editingStorage={{
            ...local,
            settings: {
              type: 'S3',
              s3Bucket: 'bucket-a',
              isVirtualHostedStyle: false,
              isSkipTlsVerify: false,
            },
          }}
        />,
      );

      fireEvent.click(screen.getByRole('button', { name: /Test connection/ }));

      await waitFor(() => expect(server.getRequests()).toHaveLength(1));

      fireEvent.change(screen.getByDisplayValue('bucket-a'), { target: { value: 'bucket-b' } });
      fireEvent.change(screen.getByDisplayValue('bucket-b'), { target: { value: 'bucket-a' } });
      const processed = new Promise<void>((resolve) =>
        server.events.on('response:mocked', function onResponse() {
          server.events.removeListener('response:mocked', onResponse);
          resolve();
        }),
      );

      await act(async () => {
        pending.respond(
          HttpResponse.json({ isConnected, error: isConnected ? undefined : 'Old failure' }),
        );
        await processed;
      });

      expect(screen.queryByRole('button', { name: /Save/ })).toBeNull();
      expect(screen.queryByText(/Old failure/)).toBeNull();
      expect(
        (screen.getByRole('button', { name: /Test connection/ }) as HTMLButtonElement).disabled,
      ).toBe(false);
    },
  );

  it.each([false, true])(
    'acknowledges only submitted S3 credentials when a newer secret exists=%s',
    async (hasNewerSecret) => {
      const settings = {
        type: 'S3' as const,
        s3Bucket: 'archive',
        s3AccessKey: 'submitted-access',
        s3SecretKey: 'submitted-secret',
        isVirtualHostedStyle: false,
        isSkipTlsVerify: false,
      };
      const storedSettings = {
        type: 'S3' as const,
        s3Bucket: 'archive',
        isVirtualHostedStyle: false,
        isSkipTlsVerify: false,
      };

      const createdStorage: Storage = { ...local, settings: storedSettings };
      const creation = mockApi.delayed({
        method: 'post',
        path: '/storages',
        status: 201,
        body: createdStorage,
      });

      server.use(creation.handler, mockApi.post('/storage-tests', 200, { isConnected: true }));

      const onPersisted = vi.fn();
      const onChanged = vi.fn();
      renderScreen(
        <EditStorageComponent
          {...props}
          draft={{ name: 'Submitted', settings }}
          onPersisted={onPersisted}
          onChanged={onChanged}
        />,
      );

      await testAndSave();

      await waitFor(() =>
        expect(
          server
            .getRequests()
            .some(
              (request) =>
                request.method === 'POST' && new URL(request.url).pathname.endsWith('/storages'),
            ),
        ).toBe(true),
      );

      const secret = screen.getByDisplayValue('submitted-secret');

      if (hasNewerSecret) fireEvent.change(secret, { target: { value: 'newer-secret' } });

      creation.release();

      await waitFor(() => expect(onPersisted).toHaveBeenCalledWith(createdStorage));
      expect((secret as HTMLInputElement).value).toBe(hasNewerSecret ? 'newer-secret' : '');
      expect(screen.queryByDisplayValue('submitted-access')).toBeNull();

      if (hasNewerSecret) expect(onChanged).not.toHaveBeenCalled();
      else expect(onChanged).toHaveBeenCalledWith(createdStorage);
    },
  );

  it('uses current callbacks when a pending storage draft receives new callbacks', async () => {
    const creation = mockApi.delayed({
      method: 'post',
      path: '/storages',
      status: 201,
      body: local,
    });
    server.use(creation.handler, mockApi.post('/storage-tests', 200, { isConnected: true }));

    const previousCompletion = vi.fn();
    const currentCompletion = vi.fn();
    const currentPersistence = vi.fn();
    const view = renderScreen(<EditStorageComponent {...props} onChanged={previousCompletion} />);

    changeStorageName('Submitted');
    await testAndSave();

    await waitFor(() =>
      expect(
        server
          .getRequests()
          .some(
            (request) =>
              request.method === 'POST' && new URL(request.url).pathname.endsWith('/storages'),
          ),
      ).toBe(true),
    );

    view.rerender(
      <EditStorageComponent
        {...props}
        onChanged={currentCompletion}
        onPersisted={currentPersistence}
      />,
    );

    expect(screen.getByDisplayValue('Submitted')).toBeTruthy();

    creation.release();

    await waitFor(() => expect(currentCompletion).toHaveBeenCalledWith(local));
    expect(currentPersistence).toHaveBeenCalledWith(local);
    expect(previousCompletion).not.toHaveBeenCalled();
  });

  it('keeps pending creates isolated when two storage editors are mounted', async () => {
    const firstRequest = mockApi.pending('post', '/storages');
    const secondRequest = mockApi.pending('post', '/storages');
    server.use(mockApi.post('/storage-tests', 200, { isConnected: true }), firstRequest.handler);

    const firstCompleted = vi.fn();
    const secondCompleted = vi.fn();

    renderScreen(
      <>
        <section aria-label="First editor">
          <EditStorageComponent {...props} onChanged={firstCompleted} />
        </section>
        <section aria-label="Second editor">
          <EditStorageComponent
            {...props}
            workspaceId="second-workspace"
            onChanged={secondCompleted}
          />
        </section>
      </>,
      { isStrictMode: true },
    );

    const first = within(screen.getByRole('region', { name: 'First editor' }));
    const second = within(screen.getByRole('region', { name: 'Second editor' }));

    for (const [editor, editorName] of [
      [first, 'First'],
      [second, 'Second'],
    ] as const) {
      if (editorName === 'Second') server.use(secondRequest.handler);

      fireEvent.change(editor.getByRole('textbox', { name: 'Name' }), {
        target: { value: editorName },
      });
      fireEvent.click(editor.getByRole('button', { name: /Test connection/ }));
      fireEvent.click(await editor.findByRole('button', { name: /Save/ }));

      await waitFor(() =>
        expect(
          server
            .getRequests()
            .filter(
              (request) =>
                request.method === 'POST' && new URL(request.url).pathname.endsWith('/storages'),
            ),
        ).toHaveLength(editorName === 'First' ? 1 : 2),
      );
    }

    await act(async () => {
      secondRequest.respond(
        HttpResponse.json(
          { ...local, id: 'second-id', workspaceId: 'second-workspace', name: 'Second' },
          { status: 201 },
        ),
      );
    });

    await waitFor(() =>
      expect(secondCompleted).toHaveBeenCalledWith(expect.objectContaining({ id: 'second-id' })),
    );
    expect(firstCompleted).not.toHaveBeenCalled();
    expect(first.getByRole('textbox', { name: 'Name' })).toHaveProperty('value', 'First');

    await act(async () => {
      firstRequest.respond(HttpResponse.json({ ...local, name: 'First' }, { status: 201 }));
    });

    await waitFor(() =>
      expect(firstCompleted).toHaveBeenCalledWith(expect.objectContaining({ id: local.id })),
    );
  });

  it('keeps the name and settings, shows the reason and unlocks the type selector when creation is refused', async () => {
    const createdStorage: Storage = { ...local, name: s3Draft.name, settings: s3Draft.settings };
    server.use(
      mockApi.post('/storage-tests', 200, { isConnected: true }),
      mockApi.post('/storages', 403, buildProblem('permission_denied', 403)),
    );
    const onChanged = vi.fn();
    const view = await beginS3Creation(onChanged);

    await testAndSave();

    expect(await screen.findByText('You do not have permission to do this.')).toBeTruthy();
    expectS3DraftOnForm();
    expect(onChanged).not.toHaveBeenCalled();

    const typeSelector = screen.getByRole('combobox', { name: 'Type' });

    await waitFor(() => expect(typeSelector).toHaveProperty('disabled', false));

    await view.user.click(typeSelector);

    expect(await screen.findByRole('option', { name: 'NAS' })).toBeTruthy();

    server.use(mockApi.post('/storages', 201, createdStorage));

    fireEvent.click(screen.getByRole('button', { name: 'Save' }));

    await waitFor(() => expect(onChanged).toHaveBeenCalledWith(createdStorage));

    const creations = server
      .getRequests()
      .filter(
        (request) =>
          request.method === 'POST' && new URL(request.url).pathname.endsWith('/storages'),
      );

    expect(creations).toHaveLength(2);

    for (const creation of creations) {
      const { body } = await inspectApiRequest(creation, { method: 'post', path: '/storages' });

      expect(body).toEqual({
        workspaceId: props.workspaceId,
        name: s3Draft.name,
        settings: s3Draft.settings,
      });
    }
  });

  it.each([
    {
      failure: '403',
      answerTestRequest: () =>
        mockApi.post('/storage-tests', 403, buildProblem('permission_denied', 403)),
      reason: 'You do not have permission to do this.',
    },
    {
      failure: '500',
      answerTestRequest: () => mockApi.post('/storage-tests', 500, buildProblem('internal', 500)),
      reason: 'An internal server error occurred. Please try again later.',
    },
    {
      failure: 'a network loss',
      answerTestRequest: () => mockApi.network('post', '/storage-tests'),
      reason: 'Cannot reach the Databasus server. Check your connection and try again.',
    },
  ])(
    'shows the reason, keeps the draft and allows a retry when the connection test answers $failure',
    async ({ answerTestRequest, reason }) => {
      server.use(answerTestRequest());
      await beginS3Creation();

      fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));

      expect(await screen.findByText(reason)).toBeTruthy();
      expectS3DraftOnForm();
      expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();

      const testAction = screen.getByRole('button', { name: 'Test connection' });

      await waitFor(() => expect(testAction).toHaveProperty('disabled', false));

      server.use(mockApi.post('/storage-tests', 200, { isConnected: true }));

      fireEvent.click(testAction);

      expect(await screen.findByRole('button', { name: 'Save' })).toBeTruthy();
      expect(screen.queryByText(reason)).toBeNull();
      expectS3DraftOnForm();
    },
  );
});

describe('S3 protection', () => {
  const settings = {
    type: 'S3' as const,
    s3Bucket: 'archive',
    isVirtualHostedStyle: false,
    isSkipTlsVerify: false,
  };
  const duration = () => screen.getByLabelText('Backup lock');
  const changeDays = (value: string) => fireEvent.change(duration(), { target: { value } });
  const test = () => fireEvent.click(screen.getByRole('button', { name: 'Test connection' }));
  const save = () => screen.queryByRole('button', { name: 'Save' });
  const warning =
    /Even administrators cannot delete protected files early. Clearing this setting or cancelling edits leaves existing locks in place/;
  it.each(['S3', 'Neon Object Storage'])(
    'validates protection on a new %s storage',
    async (provider) => {
      const view = await beginS3Creation();
      if (provider !== 'S3') {
        await view.user.click(screen.getByRole('combobox', { name: 'Type' }));
        fireEvent.click(await screen.findByRole('option', { name: provider }));
      }
      const advanced = screen.getByRole('button', { name: 'Advanced settings' });
      fireEvent.click(advanced);
      await view.user.type(duration(), '23d');
      expect(duration()).toHaveProperty('value', '23');
      changeDays('9999999');
      expect(screen.getByText('This period is too long. Enter fewer days.')).toBeTruthy();
      expect(advanced).toHaveProperty('disabled', true);
      expect(screen.getByRole('button', { name: 'Test connection' })).toHaveProperty(
        'disabled',
        true,
      );
      changeDays('30');
      expect(advanced).toHaveProperty('disabled', false);
      fireEvent.click(advanced);
      expect(screen.queryByLabelText('Backup lock')).toBeNull();
      expect(screen.queryByText(warning)).toBeNull();
    },
  );
  it('saves and reloads a minimum and later removes it without resending credentials', async () => {
    const persisted = vi.fn();
    const saved = { ...local, settings };
    const protectedStorage = { ...saved, settings: { ...settings, objectLockDays: 30 } };
    server.use(
      mockApi.post('/storage-tests', 200, { isConnected: true }),
      mockApi.put('/storages/{storageId}', 200, protectedStorage),
    );
    const view = renderScreen(
      <EditStorageComponent {...props} editingStorage={saved} onChanged={persisted} />,
    );
    expect(screen.queryByText(/The bucket may keep up to two test files/)).toBeNull();
    fireEvent.click(screen.getByText('Advanced settings'));
    const hint =
      'Set days only if the bucket has no default protection period. Leave empty to use bucket rules without checking a minimum.';
    expect(screen.queryByText(hint)).toBeNull();
    const info = screen.getByRole('button', { name: hint });
    await view.user.hover(info);
    expect(await screen.findByText(hint)).toBeTruthy();
    expect(screen.getByText(warning)).toBeTruthy();
    await view.user.unhover(info);
    expect(screen.getByText('days')).toBeTruthy();
    changeDays('0');
    fireEvent.click(screen.getByText('Advanced settings'));
    expect(screen.getByText(/Enter a whole number/)).toBeTruthy();
    changeDays('30');
    test();
    expect(screen.queryByRole('dialog')).toBeNull();
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }));
    await waitFor(() => expect(persisted).toHaveBeenCalledWith(protectedStorage));
    view.rerender(
      <EditStorageComponent
        key="protected"
        {...props}
        editingStorage={persisted.mock.calls[0][0]}
        onChanged={persisted}
      />,
    );
    expect(duration()).toHaveProperty('value', '30');
    server.use(mockApi.put('/storages/{storageId}', 200, saved));
    changeDays('');
    expect(screen.queryByText(warning)).toBeNull();
    const savedInfo = screen.getByRole('button', { name: hint });
    await view.user.hover(savedInfo);
    expect(await screen.findByText(warning)).toBeTruthy();
    await view.user.unhover(savedInfo);
    await testAndSave();
    await waitFor(() => expect(persisted).toHaveBeenCalledWith(saved));
    view.rerender(
      <EditStorageComponent key="cleared" {...props} editingStorage={persisted.mock.calls[1][0]} />,
    );
    fireEvent.click(screen.getByText('Advanced settings'));
    expect(duration()).toHaveProperty('value', '');
    const requests = server.getRequests().filter((request) => request.method === 'PUT');
    expect(requests).toHaveLength(2);
    for (const [index, request] of requests.entries()) {
      const { body } = await inspectApiRequest(request, {
        method: 'put',
        path: '/storages/{storageId}',
      });
      expect(body.settings).toEqual(index === 0 ? protectedStorage.settings : settings);
    }
  });
  it.each(['duration', 'bucket'])(
    'cancels the queued probe after a %s edit before dispatch',
    async (field) => {
      server.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
      renderScreen(
        <EditStorageComponent
          {...props}
          editingStorage={{ ...local, settings: { ...settings, objectLockDays: 30 } }}
        />,
      );
      await act(async () => {
        test();
        if (field === 'duration') changeDays('60');
        else
          fireEvent.change(screen.getByDisplayValue('archive'), {
            target: { value: 'replacement' },
          });
      });
      expect(server.getRequests()).toHaveLength(0);
      expect(save()).toBeNull();
      test();
      await screen.findByRole('button', { name: 'Save' });
      expect(server.getRequests()).toHaveLength(1);
    },
  );
  it('ignores a successful probe after the duration changes in flight', async () => {
    const pending = mockApi.pending('post', '/storage-tests');
    server.use(pending.handler);
    renderScreen(
      <EditStorageComponent
        {...props}
        editingStorage={{ ...local, settings: { ...settings, objectLockDays: 30 } }}
      />,
    );
    changeDays('40');
    test();
    await waitFor(() => expect(server.getRequests()).toHaveLength(1));
    changeDays('60');
    await act(async () => {
      const handled = new Promise<void>((resolve) =>
        server.events.on('response:mocked', function onResponse() {
          server.events.removeListener('response:mocked', onResponse);
          resolve();
        }),
      );
      pending.respond(HttpResponse.json({ isConnected: true }));
      await handled;
    });
    expect(save()).toBeNull();
    server.use(mockApi.post('/storage-tests', 200, { isConnected: true }));
    test();
    await screen.findByRole('button', { name: 'Save' });
    expect(server.getRequests()).toHaveLength(2);
  });
});
