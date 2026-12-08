// @vitest-environment happy-dom
import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { describe, expect, it, vi } from 'vitest';

import {
  DatabaseType,
  type DatabaseSettings,
  PostgresSslMode,
  SshTunnelAuthType,
  createDefaultDatabaseSettings,
} from '@/entities/databases';
import {
  buildCreateDraft,
  buildEditDraft,
  renderEditableForm,
} from '@/features/database-connection/ui/connectionForm.fixture';
import { DatabaseConnectionForm } from '@/features/database-connection/ui/DatabaseConnectionForm';
import { API_BASE_PATH, ApiError, type ApiComponents } from '@/shared/api';
import { useLocale } from '@/shared/i18n';
import { en } from '@/shared/i18n/locales/en';
import { ru } from '@/shared/i18n/locales/ru';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { watchNoticeTimer } from '@/shared/lib/test/noticeTimer';
import { renderScreen } from '@/shared/lib/test/renderScreen';
import { stubClipboard, stubClipboardUnavailable } from '@/shared/lib/test/stubClipboard';

const mockServer = setUpMockApi();

const savedMysqlSettings: DatabaseSettings = {
  ...createDefaultDatabaseSettings(DatabaseType.MYSQL),
  password: undefined,
  host: 'db.example.com',
  username: 'backup',
  database: 'shop',
};

const savedLogicalSettings: DatabaseSettings = {
  ...createDefaultDatabaseSettings(DatabaseType.POSTGRES_LOGICAL),
  password: undefined,
  host: 'db.example.com',
  username: 'backup',
  database: 'shop',
};

const savedPhysicalSettings: DatabaseSettings = {
  ...createDefaultDatabaseSettings(DatabaseType.POSTGRES_PHYSICAL),
  password: undefined,
  host: 'db.example.com',
  username: 'replicator',
};

const clickTest = () => fireEvent.click(screen.getByRole('button', { name: /Test connection$/ }));

const getHostInput = () => screen.getByLabelText('Host') as HTMLInputElement;

describe('DatabaseConnectionForm', () => {
  it('sends no password in the test when a saved database leaves the password empty', async () => {
    const sentTests: ApiComponents['schemas']['DatabaseSettingsTarget'][] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/database-tests`, async ({ request }) => {
        sentTests.push(
          (await request.json()) as ApiComponents['schemas']['DatabaseSettingsTarget'],
        );

        return HttpResponse.json({ isConnected: true });
      }),
    );
    renderEditableForm(buildEditDraft(savedMysqlSettings));
    const passwordInput = screen.getByLabelText('Password');

    fireEvent.change(passwordInput, { target: { value: 'typed by mistake' } });
    fireEvent.change(passwordInput, { target: { value: '' } });
    clickTest();

    await screen.findByRole('button', { name: 'Submit draft' });
    expect(sentTests[0].databaseId).toBe('database-id');
    expect(sentTests[0].settings).not.toHaveProperty('password');
  });

  it('shows the steps without the server fallback text when a physical test fails', async () => {
    const pgHbaServerReason =
      'pg_hba.conf has no replication entry for user "backup". ' +
      'Add "host replication backup all scram-sha-256" to pg_hba.conf and reload PostgreSQL';
    mockServer.use(
      mockApi.post('/database-tests', 200, {
        isConnected: false,
        reason: 'PG_HBA_NO_ENTRY',
        error: pgHbaServerReason,
      }),
    );
    renderEditableForm(buildEditDraft(savedPhysicalSettings));

    clickTest();

    expect(await screen.findByText('Replication is not allowed from this host')).toBeTruthy();
    expect(screen.queryByText(pgHbaServerReason)).toBeNull();
    expect(screen.queryByText(/IP whitelist/)).toBeNull();
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
  });

  it('shows the server reason when a physical test cannot connect', async () => {
    const connectionServerReason = 'dial tcp 10.0.0.5:5432: connect: connection refused';
    mockServer.use(
      mockApi.post('/database-tests', 200, {
        isConnected: false,
        reason: 'CONNECTION_FAILED',
        error: connectionServerReason,
      }),
    );
    renderEditableForm(buildEditDraft(savedPhysicalSettings));

    clickTest();

    expect(await screen.findByText('Could not connect')).toBeTruthy();
    expect(screen.getByText(connectionServerReason)).toBeTruthy();
  });

  it('explains that Neon supports only logical backups when a physical test is refused for Neon', async () => {
    mockServer.use(
      mockApi.post('/database-tests', 200, {
        isConnected: false,
        reason: 'PHYSICAL_REPLICATION_UNSUPPORTED',
        error: 'Neon supports only logical backups: it accepts no physical replication connections',
      }),
    );
    renderEditableForm(buildEditDraft(savedPhysicalSettings));

    clickTest();

    expect(await screen.findByText('Neon supports only logical backups')).toBeTruthy();
    expect(screen.getByText(/Add it again with the Logical backup type/)).toBeTruthy();
    expect(screen.queryByText(/pg_hba\.conf/)).toBeNull();
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
  });

  it('tells to add the database as MongoDB when a logical test finds DocumentDB collections', async () => {
    const documentdbServerReason =
      'This database stores DocumentDB collections, which a PostgreSQL backup cannot restore. ' +
      'Add it to Databasus as MongoDB, using the address of its MongoDB-compatible gateway.';
    mockServer.use(
      mockApi.post('/database-tests', 200, {
        isConnected: false,
        reason: 'DOCUMENTDB_COLLECTIONS',
        error: documentdbServerReason,
      }),
    );

    const LanguageSwitch = () => {
      const { setLocale } = useLocale();

      return <button onClick={() => setLocale('ru')}>Switch language</button>;
    };

    renderScreen(
      <>
        <LanguageSwitch />
        <DatabaseConnectionForm
          draft={buildEditDraft({ ...savedLogicalSettings, password: 'typed' })}
          onDraftChange={() => {}}
          onSubmit={() => {}}
          submitLabel="Submit draft"
        />
      </>,
    );

    clickTest();

    const englishTitle = await screen.findByText('Use MongoDB for this database');
    expect(
      screen.getByText(en.databases.logicalConnectionErrors.documentdbCollections.summary),
    ).toBeTruthy();
    expect(screen.queryByText(documentdbServerReason)).toBeNull();
    expect(screen.queryByText(en.databases.edit.ipWhitelistHint)).toBeNull();
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();

    const cardText = englishTitle.closest('[role="alert"]')?.textContent ?? '';
    for (const internalName of ['FerretDB', 'pg_dump', 'pg_restore', 'psql']) {
      expect(cardText).not.toContain(internalName);
    }

    fireEvent.click(screen.getByRole('button', { name: 'Switch language' }));

    expect(
      await screen.findByText(ru.databases.logicalConnectionErrors.documentdbCollections.title),
    ).toBeTruthy();
    expect(screen.queryByText('Use MongoDB for this database')).toBeNull();
    expect(screen.getByDisplayValue('db.example.com')).toBeTruthy();
    expect(screen.getByDisplayValue('backup')).toBeTruthy();
    expect(screen.getByDisplayValue('shop')).toBeTruthy();
    expect(screen.getByDisplayValue('typed')).toBeTruthy();
  });

  it('reports a classified failure and its removal to the wizard', async () => {
    mockServer.use(
      mockApi.post('/database-tests', 200, {
        isConnected: false,
        reason: 'PG_HBA_NO_ENTRY',
        error: 'no pg_hba.conf entry',
      }),
    );

    const onConnectionErrorChange = vi.fn();
    const Form = () => (
      <DatabaseConnectionForm
        draft={buildEditDraft(savedPhysicalSettings)}
        onDraftChange={() => {}}
        onSubmit={() => {}}
        submitLabel="Submit draft"
        onConnectionErrorChange={onConnectionErrorChange}
      />
    );

    const view = renderScreen(<Form />);

    clickTest();

    expect(await screen.findByText('Replication is not allowed from this host')).toBeTruthy();
    await waitFor(() => expect(onConnectionErrorChange).toHaveBeenLastCalledWith(true));

    view.unmount();

    expect(onConnectionErrorChange).toHaveBeenLastCalledWith(false);
  });

  it('removes a classified failure when the connection changes', async () => {
    mockServer.use(
      mockApi.post('/database-tests', 200, {
        isConnected: false,
        reason: 'PG_HBA_NO_ENTRY',
        error: 'no pg_hba.conf entry',
      }),
    );

    const onConnectionErrorChange = vi.fn();
    renderScreen(
      <DatabaseConnectionForm
        draft={buildEditDraft(savedPhysicalSettings)}
        onDraftChange={() => {}}
        onSubmit={() => {}}
        submitLabel="Submit draft"
        onConnectionErrorChange={onConnectionErrorChange}
      />,
    );

    clickTest();
    await screen.findByText('Replication is not allowed from this host');
    expect(screen.getByText(/^Add the line below to pg_hba\.conf/)).toBeTruthy();
    expect(screen.getByText(/^host\s+replication\s+all/)).toBeTruthy();

    fireEvent.change(getHostInput(), { target: { value: 'other.example.com' } });

    await waitFor(() =>
      expect(screen.queryByText('Replication is not allowed from this host')).toBeNull(),
    );
    expect(screen.queryByText(/^Add the line below to pg_hba\.conf/)).toBeNull();
    expect(screen.queryByText(/^host\s+replication\s+all/)).toBeNull();
    expect(onConnectionErrorChange).toHaveBeenLastCalledWith(false);
  });

  it('shows a refused test inline with its translated reason and no dialog', async () => {
    const showAlert = vi.fn();
    vi.stubGlobal('alert', showAlert);
    mockServer.use(mockApi.post('/database-tests', 403, buildProblem('permission_denied', 403)));
    renderEditableForm(buildEditDraft(savedMysqlSettings));

    clickTest();

    expect(await screen.findByText('You do not have permission to do this.')).toBeTruthy();
    expect(showAlert).not.toHaveBeenCalled();
  });

  it('leaves no notice timer running after the form unmounts', async () => {
    mockServer.use(mockApi.post('/database-tests', 200, { isConnected: true }));
    const noticeTimer = watchNoticeTimer(4_000);
    const view = renderEditableForm(buildEditDraft(savedMysqlSettings));

    clickTest();
    await waitFor(() => expect(noticeTimer.getStartedCount()).toBeGreaterThan(0));
    view.unmount();

    expect(noticeTimer.getLeftRunningCount()).toBe(0);
  });

  it('identifies the password field by its visible label', () => {
    renderEditableForm(buildEditDraft(savedMysqlSettings));

    expect(screen.getByLabelText('Password').getAttribute('type')).toBe('password');
  });

  it('starts the import by keyboard focus and activation', async () => {
    const { user } = renderEditableForm(buildCreateDraft(savedMysqlSettings));
    stubClipboard(async () => 'mysql://user:secret@imported.example.com:3306/shop');
    const importControl = screen.getByRole('button', { name: 'Parse from clipboard' });

    importControl.focus();
    await user.keyboard('{Enter}');

    await waitFor(() => expect(getHostInput().value).toBe('imported.example.com'));
    expect(document.activeElement).toBe(importControl);
  });

  it('fills the direct host with no message when a Neon pooler string is imported', async () => {
    renderEditableForm(buildCreateDraft(savedLogicalSettings));
    stubClipboard(
      async () =>
        'postgresql://owner:secret@ep-young-dew-123456-pooler.c-8.us-east-2.aws.neon.tech/neondb?sslmode=require&channel_binding=require',
    );

    fireEvent.click(screen.getByRole('button', { name: 'Parse from clipboard' }));

    await waitFor(() =>
      expect(getHostInput().value).toBe('ep-young-dew-123456.c-8.us-east-2.aws.neon.tech'),
    );
    expect((screen.getByLabelText('Username') as HTMLInputElement).value).toBe('owner');
    expect(screen.queryByText(/pooler/i)).toBeNull();
  });

  it('keeps a Neon pooler host typed into the host field', () => {
    renderEditableForm(buildCreateDraft(savedLogicalSettings));
    const typedPoolerHost = 'ep-young-dew-123456-pooler.c-8.us-east-2.aws.neon.tech';

    fireEvent.change(getHostInput(), { target: { value: typedPoolerHost } });

    expect(getHostInput().value).toBe(typedPoolerHost);
  });

  it('offers a manual paste when the clipboard API is unavailable and imports the pasted string', async () => {
    renderEditableForm(buildCreateDraft(savedMysqlSettings));
    stubClipboardUnavailable();

    fireEvent.click(screen.getByRole('button', { name: 'Parse from clipboard' }));
    fireEvent.change(await screen.findByPlaceholderText('Paste your connection string here...'), {
      target: { value: 'mysql://user:secret@pasted.example.com:3306/shop' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Submit' }));

    await waitFor(() => expect(getHostInput().value).toBe('pasted.example.com'));
  });

  it('shows an error, opens no manual paste and changes nothing when reading the clipboard fails', async () => {
    renderEditableForm(buildCreateDraft(savedMysqlSettings));
    stubClipboard(async () => {
      throw new Error('denied');
    });

    fireEvent.click(screen.getByRole('button', { name: 'Parse from clipboard' }));

    expect(await screen.findByText(/Failed to read clipboard/)).toBeTruthy();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(getHostInput().value).toBe('db.example.com');
  });

  it('keeps the literal reason of a failure and its values across a language change', async () => {
    mockServer.use(
      mockApi.post('/database-tests', 200, { isConnected: false, error: 'dial tcp: refused' }),
    );

    const LanguageSwitch = () => {
      const { setLocale } = useLocale();

      return <button onClick={() => setLocale('ru')}>Switch language</button>;
    };

    renderScreen(
      <>
        <LanguageSwitch />
        <DatabaseConnectionForm
          draft={buildEditDraft({ ...savedMysqlSettings, password: 'typed' })}
          onDraftChange={() => {}}
          onSubmit={() => {}}
          submitLabel="Submit draft"
        />
      </>,
    );

    clickTest();
    await screen.findByText('The database could not be reached: dial tcp: refused');

    fireEvent.click(screen.getByRole('button', { name: 'Switch language' }));

    await waitFor(() =>
      expect(screen.queryByText('The database could not be reached: dial tcp: refused')).toBeNull(),
    );
    expect(screen.getByText(/dial tcp: refused/)).toBeTruthy();
    expect(screen.getByDisplayValue('db.example.com')).toBeTruthy();
  });

  it('shows a refused submission inline, keeps the input and accepts input again', async () => {
    const showAlert = vi.fn();
    vi.stubGlobal('alert', showAlert);
    mockServer.use(mockApi.post('/database-tests', 200, { isConnected: true }));
    renderEditableForm(buildEditDraft(savedMysqlSettings), () => {
      throw new Error('refused');
    });
    fireEvent.change(getHostInput(), { target: { value: 'replica.example.com' } });
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'replica-password' } });
    clickTest();

    fireEvent.click(await screen.findByRole('button', { name: 'Submit draft' }));

    expect(await screen.findByText('Something went wrong. Please try again.')).toBeTruthy();
    expect(showAlert).not.toHaveBeenCalled();
    expect(getHostInput().value).toBe('replica.example.com');
    expect(getHostInput().disabled).toBe(false);
  });

  it('accepts no input and no second submission while a submission is pending', async () => {
    mockServer.use(mockApi.post('/database-tests', 200, { isConnected: true }));
    let finishSubmission = () => {};
    const onSubmit = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          finishSubmission = resolve;
        }),
    );

    renderEditableForm(buildEditDraft(savedMysqlSettings), onSubmit);
    clickTest();
    const submitButton = await screen.findByRole('button', { name: 'Submit draft' });

    fireEvent.click(submitButton);
    fireEvent.click(submitButton);

    await waitFor(() =>
      expect((getHostInput().closest('fieldset') as HTMLFieldSetElement).disabled).toBe(true),
    );
    expect(onSubmit).toHaveBeenCalledTimes(1);

    await act(async () => finishSubmission());

    expect(getHostInput().disabled).toBe(false);
  });

  it('submits a snapshot that later changes do not reach', async () => {
    mockServer.use(mockApi.post('/database-tests', 200, { isConnected: true }));
    const onSubmit = vi.fn();
    const draft = buildEditDraft({ ...savedMysqlSettings, password: 'typed' });
    renderEditableForm(draft, onSubmit);
    clickTest();

    fireEvent.click(await screen.findByRole('button', { name: 'Submit draft' }));

    await waitFor(() => expect(onSubmit).toHaveBeenCalledTimes(1));
    expect(onSubmit.mock.calls[0][0]).toEqual(draft);
    expect(onSubmit.mock.calls[0][0]).not.toBe(draft);
  });
});

describe('DatabaseConnectionForm address change', () => {
  const addressChangedMessage = en.common.messages.addressChangedEnterSecretAgain;

  const savedMysqlBehindTunnel: DatabaseSettings = {
    ...savedMysqlSettings,
    sshTunnel: {
      isEnabled: true,
      host: 'bastion.example.com',
      port: 22,
      username: 'tunnel',
      authType: SshTunnelAuthType.PRIVATE_KEY,
    },
  };

  const savedPhysicalWithClientCertificate: DatabaseSettings = {
    ...savedPhysicalSettings,
    sslMode: PostgresSslMode.Require,
    sslClientCert: 'saved-client-certificate',
  };

  const getTestButton = () =>
    screen.getByRole('button', { name: /Test connection$/ }) as HTMLButtonElement;

  const changeField = (label: string, value: string) =>
    fireEvent.change(screen.getByLabelText(label), { target: { value } });

  it('asks for the password and offers no test when the port changes', () => {
    renderEditableForm(buildEditDraft(savedMysqlSettings));

    changeField('Port', '3307');

    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
    expect(getTestButton().disabled).toBe(true);
  });

  it('tests with the new user name and no password when only the user name changes', async () => {
    const sentTests: ApiComponents['schemas']['DatabaseSettingsTarget'][] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/database-tests`, async ({ request }) => {
        sentTests.push(
          (await request.json()) as ApiComponents['schemas']['DatabaseSettingsTarget'],
        );

        return HttpResponse.json({ isConnected: true });
      }),
    );
    renderEditableForm(buildEditDraft(savedMysqlSettings));

    changeField('Username', 'another-user');

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);

    fireEvent.click(getTestButton());

    await screen.findByRole('button', { name: 'Submit draft' });
    expect(sentTests[0].databaseId).toBe('database-id');
    expect(sentTests[0].settings).toMatchObject({ username: 'another-user' });
    expect(sentTests[0].settings).not.toHaveProperty('password');
  });

  it('removes the message when the host returns to the saved value', () => {
    renderEditableForm(buildEditDraft(savedMysqlSettings));

    changeField('Host', 'moved.example.com');
    expect(getTestButton().disabled).toBe(true);

    changeField('Host', 'db.example.com');

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('keeps a typed password when the host returns to the saved value', () => {
    renderEditableForm(buildEditDraft(savedMysqlSettings));

    changeField('Host', 'moved.example.com');
    changeField('Password', 'typed-password');
    expect(screen.queryByText(addressChangedMessage)).toBeNull();

    changeField('Host', 'db.example.com');

    expect((screen.getByLabelText('Password') as HTMLInputElement).value).toBe('typed-password');
  });

  it('leaves the stored state and asks for both secrets when the tunnel moves', () => {
    renderEditableForm(buildEditDraft(savedMysqlBehindTunnel));
    expect(screen.getByRole('button', { name: 'Replace' })).toBeTruthy();

    changeField('SSH host', 'moved-bastion.example.com');

    expect(screen.queryByRole('button', { name: 'Replace' })).toBeNull();
    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(2);
    expect(getTestButton().disabled).toBe(true);

    changeField('SSH private key', 'typed-key');
    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
    expect(getTestButton().disabled).toBe(true);

    changeField('Password', 'typed-password');
    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('brings the stored state back when the tunnel returns to the saved host', () => {
    renderEditableForm(buildEditDraft(savedMysqlBehindTunnel));

    changeField('SSH port', '2222');
    changeField('SSH port', '22');

    expect(screen.getByRole('button', { name: 'Replace' })).toBeTruthy();
    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('asks for the SSH password without the message when a disabled tunnel is turned on', () => {
    renderEditableForm(
      buildEditDraft({
        ...savedMysqlSettings,
        sshTunnel: { isEnabled: false, authType: SshTunnelAuthType.PASSWORD },
      }),
    );
    fireEvent.click(screen.getByText('Advanced settings'));

    fireEvent.click(screen.getByLabelText('SSH tunnel'));
    changeField('SSH host', 'bastion.example.com');
    changeField('SSH username', 'tunnel');

    expect((screen.getByLabelText('SSH password') as HTMLInputElement).value).toBe('');
    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
    expect(screen.getByLabelText('Password').getAttribute('aria-describedby')).toBeTruthy();
    expect(screen.getByLabelText('SSH password').getAttribute('aria-describedby')).toBeNull();
    expect(getTestButton().disabled).toBe(true);

    changeField('Password', 'typed-password');
    expect(getTestButton().disabled).toBe(true);

    changeField('SSH password', 'typed-ssh-password');
    expect(getTestButton().disabled).toBe(false);
  });

  it('hides the SSH fields and asks for the password when the tunnel is turned off', () => {
    renderEditableForm(buildEditDraft(savedMysqlBehindTunnel));

    fireEvent.click(screen.getByLabelText('SSH tunnel'));

    expect(screen.queryByLabelText('SSH host')).toBeNull();
    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
    expect(getTestButton().disabled).toBe(true);
  });

  it('keeps the SSH stored state and asks for the password when the database moves behind the same tunnel', () => {
    renderEditableForm(buildEditDraft(savedMysqlBehindTunnel));

    changeField('Host', 'moved.example.com');

    expect(screen.getByRole('button', { name: 'Replace' })).toBeTruthy();
    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
    expect(getTestButton().disabled).toBe(true);

    changeField('Password', 'typed-password');

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('shows an empty client key field under the stored certificate when the host moves', () => {
    renderEditableForm(buildEditDraft(savedPhysicalWithClientCertificate));
    expect(screen.queryByLabelText('Client key')).toBeNull();

    changeField('Host', 'moved.example.com');
    changeField('Password', 'typed-password');

    expect(screen.getByRole('button', { name: 'Replace' })).toBeTruthy();
    expect((screen.getByLabelText('Client key') as HTMLTextAreaElement).value).toBe('');
    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
    expect(getTestButton().disabled).toBe(true);

    changeField('Client key', 'typed-key');

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('shows only the stored certificate when the host returns to the saved value', () => {
    renderEditableForm(buildEditDraft(savedPhysicalWithClientCertificate));

    changeField('Host', 'moved.example.com');
    changeField('Host', 'db.example.com');

    expect(screen.getByRole('button', { name: 'Replace' })).toBeTruthy();
    expect(screen.queryByLabelText('Client key')).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('keeps a typed client key in view when the host returns to the saved value', () => {
    renderEditableForm(buildEditDraft(savedPhysicalWithClientCertificate));

    changeField('Host', 'moved.example.com');
    changeField('Client key', 'typed-key');
    changeField('Host', 'db.example.com');

    expect((screen.getByLabelText('Client key') as HTMLTextAreaElement).value).toBe('typed-key');
  });

  it('asks for no client key when the certificates are replaced with nothing at a moved host', () => {
    renderEditableForm(buildEditDraft(savedPhysicalWithClientCertificate));

    changeField('Host', 'moved.example.com');
    changeField('Password', 'typed-password');
    fireEvent.click(screen.getByRole('button', { name: 'Replace' }));

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('asks for no secret again in the create scenario', () => {
    renderEditableForm(buildCreateDraft(savedMysqlSettings));

    changeField('Host', 'moved.example.com');

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
  });
});

describe('DatabaseConnectionForm with a source without a slot WAL limit', () => {
  const slotWalLimitCopy = en.databases.slotWalLimit;

  const missingLimitResult = {
    isConnected: false,
    reason: 'NO_SLOT_WAL_LIMIT',
    error: 'max_slot_wal_keep_size is -1 on this server',
  } as const;

  const unsettableCheck: ApiComponents['schemas']['SlotWalLimitCheck'] = {
    isLimitSet: false,
    proposedLimitBytes: 10 * 1024 * 1024 * 1024,
    canSetLimit: false,
    hasOtherSlots: false,
    isOtherSlotAboveProposedLimit: false,
    isManagedService: false,
  };

  const mockTestResultsInOrder = (...results: ApiComponents['schemas']['DatabaseTestResult'][]) => {
    const sentTests: ApiComponents['schemas']['DatabaseSettingsTarget'][] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/database-tests`, async ({ request }) => {
        sentTests.push(
          (await request.json()) as ApiComponents['schemas']['DatabaseSettingsTarget'],
        );

        return HttpResponse.json(results[Math.min(sentTests.length, results.length) - 1]);
      }),
    );

    return sentTests;
  };

  const mockChecks = () => {
    const sentChecks: ApiComponents['schemas']['DatabaseSettingsTarget'][] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/slot-wal-limit-checks`, async ({ request }) => {
        sentChecks.push(
          (await request.json()) as ApiComponents['schemas']['DatabaseSettingsTarget'],
        );

        return HttpResponse.json(unsettableCheck);
      }),
    );

    return sentChecks;
  };

  const findDialog = () => screen.findByRole('dialog', { name: slotWalLimitCopy.title });

  const clickCheckAgain = () =>
    fireEvent.click(screen.getByRole('button', { name: slotWalLimitCopy.checkAgain }));

  const physicalCreateSettings: DatabaseSettings = {
    ...createDefaultDatabaseSettings(DatabaseType.POSTGRES_PHYSICAL),
    host: 'db.example.com',
    username: 'postgres',
    password: 'admin-secret',
  };

  it('opens the dialog after a failed test and keeps the entered values', async () => {
    mockTestResultsInOrder(missingLimitResult);
    mockChecks();
    renderEditableForm(buildCreateDraft(physicalCreateSettings));

    clickTest();

    expect(await findDialog()).toBeTruthy();
    expect(screen.getByText(slotWalLimitCopy.explanation)).toBeTruthy();
    expect(screen.queryByText(missingLimitResult.error)).toBeNull();
    expect(screen.queryByText(/Could not connect/)).toBeNull();
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
    expect(getHostInput().value).toBe('db.example.com');
  });

  it('leaves one sentence after closing and opens the dialog again with a new check', async () => {
    mockTestResultsInOrder(missingLimitResult);
    const sentChecks = mockChecks();
    renderEditableForm(buildCreateDraft(physicalCreateSettings));
    clickTest();
    await findDialog();
    await screen.findByText(slotWalLimitCopy.instructions.runAsSuperuser);

    const [, footerCloseButton] = screen.getAllByRole('button', { name: 'Close' });
    fireEvent.click(footerCloseButton);

    expect(await screen.findByText(slotWalLimitCopy.formNotice)).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: slotWalLimitCopy.howToSet }));

    expect(await findDialog()).toBeTruthy();
    await waitFor(() => expect(sentChecks).toHaveLength(2));
  });

  it('closes the dialog and offers saving when Check again passes', async () => {
    mockTestResultsInOrder(missingLimitResult, { isConnected: true });
    mockChecks();
    renderEditableForm(buildCreateDraft(physicalCreateSettings));
    clickTest();
    await findDialog();
    await screen.findByText(slotWalLimitCopy.instructions.runAsSuperuser);

    clickCheckAgain();

    expect(await screen.findByRole('button', { name: 'Submit draft' })).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(screen.queryByText(slotWalLimitCopy.formNotice)).toBeNull();
  });

  it('keeps the dialog open when Check again still finds no limit', async () => {
    const sentTests = mockTestResultsInOrder(missingLimitResult);
    mockChecks();
    renderEditableForm(buildCreateDraft(physicalCreateSettings));
    clickTest();
    await findDialog();
    await screen.findByText(slotWalLimitCopy.instructions.runAsSuperuser);

    clickCheckAgain();

    expect(await screen.findByText(slotWalLimitCopy.stillMissing)).toBeTruthy();
    expect(sentTests).toHaveLength(2);
    expect(screen.getByRole('dialog', { name: slotWalLimitCopy.title })).toBeTruthy();
  });

  it('closes the dialog and shows another failure in the form', async () => {
    mockTestResultsInOrder(missingLimitResult, {
      isConnected: false,
      reason: 'BAD_CREDENTIALS',
      error: 'password authentication failed',
    });
    mockChecks();
    renderEditableForm(buildCreateDraft(physicalCreateSettings));
    clickTest();
    await findDialog();
    await screen.findByText(slotWalLimitCopy.instructions.runAsSuperuser);

    clickCheckAgain();

    expect(
      await screen.findByText(en.databases.physicalConnectionErrors.badCredentials.title),
    ).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(screen.queryByText(slotWalLimitCopy.formNotice)).toBeNull();
  });

  it('sets the limit and retests until the form offers saving', async () => {
    mockTestResultsInOrder(missingLimitResult, { isConnected: true });
    mockServer.use(
      mockApi.post('/slot-wal-limit-checks', 200, { ...unsettableCheck, canSetLimit: true }),
      mockApi.post('/slot-wal-limits', 201, { limitBytes: unsettableCheck.proposedLimitBytes }),
    );
    renderEditableForm(buildCreateDraft(physicalCreateSettings));
    clickTest();

    fireEvent.click(await screen.findByRole('button', { name: 'Set 10 GB limit' }));

    expect(await screen.findByRole('button', { name: 'Submit draft' })).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });

  it('checks the saved database with its stored secrets when its connection section is tested', async () => {
    mockTestResultsInOrder(missingLimitResult);
    const sentChecks = mockChecks();
    renderEditableForm(buildEditDraft(savedPhysicalSettings));

    clickTest();

    await findDialog();
    await waitFor(() => expect(sentChecks).toHaveLength(1));
    expect(sentChecks[0].databaseId).toBe('database-id');
    expect(sentChecks[0].settings).not.toHaveProperty('password');
  });

  it('opens the dialog without a connection failure when a save is refused for the limit', async () => {
    mockTestResultsInOrder({ isConnected: true });
    mockChecks();
    renderEditableForm(buildEditDraft(savedPhysicalSettings), () => {
      throw new ApiError({ code: 'slot_wal_limit_missing', status: 400 });
    });
    clickTest();

    fireEvent.click(await screen.findByRole('button', { name: 'Submit draft' }));

    expect(await findDialog()).toBeTruthy();
    expect(screen.queryByText(/Could not connect/)).toBeNull();
    expect(screen.queryByText(en.errors.slotWalLimitMissing)).toBeNull();
    expect(getHostInput().value).toBe('db.example.com');
  });

  it('leaves one notice after a refused save, a failing Check again and a closed dialog', async () => {
    mockTestResultsInOrder({ isConnected: true }, missingLimitResult);
    mockChecks();
    renderEditableForm(buildEditDraft(savedPhysicalSettings), () => {
      throw new ApiError({ code: 'slot_wal_limit_missing', status: 400 });
    });
    clickTest();
    fireEvent.click(await screen.findByRole('button', { name: 'Submit draft' }));
    await findDialog();
    await screen.findByText(slotWalLimitCopy.instructions.runAsSuperuser);

    clickCheckAgain();
    await screen.findByText(slotWalLimitCopy.stillMissing);
    const [, footerCloseButton] = screen.getAllByRole('button', { name: 'Close' });
    fireEvent.click(footerCloseButton);

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(screen.getAllByRole('button', { name: slotWalLimitCopy.howToSet })).toHaveLength(1);
    expect(screen.getAllByText(slotWalLimitCopy.formNotice)).toHaveLength(1);
    expect(screen.queryByRole('button', { name: 'Submit draft' })).toBeNull();
  });
});
