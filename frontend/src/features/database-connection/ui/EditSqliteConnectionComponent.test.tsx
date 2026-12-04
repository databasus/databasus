// @vitest-environment happy-dom
import { fireEvent, screen, waitFor } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';

import {
  DatabaseType,
  type SqliteConnectionFailure,
  type SqliteSettings,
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
import { useLocale } from '@/shared/i18n';
import { en } from '@/shared/i18n/locales/en';
import { ru } from '@/shared/i18n/locales/ru';
import { mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';

const mockServer = setUpMockApi();

const addressChangedMessage = en.common.messages.addressChangedEnterSecretAgain;

const savedSqliteWithKey: SqliteSettings = {
  type: 'SQLITE',
  sshConnection: {
    host: 'app.example.com',
    port: 22,
    username: 'deploy',
    authType: SshTunnelAuthType.PRIVATE_KEY,
  },
  filePath: '/srv/app/data.db',
};

const savedSqliteWithPassword: SqliteSettings = {
  ...savedSqliteWithKey,
  sshConnection: { ...savedSqliteWithKey.sshConnection, authType: SshTunnelAuthType.PASSWORD },
};

const typedSqliteSettings: SqliteSettings = {
  ...savedSqliteWithPassword,
  sshConnection: { ...savedSqliteWithPassword.sshConnection, password: 'typed-password' },
};

const getTestButton = () =>
  screen.getByRole('button', { name: /Test connection$/ }) as HTMLButtonElement;

const getFieldValue = (label: string) =>
  (screen.getByLabelText(label) as HTMLInputElement | HTMLTextAreaElement).value;

const changeField = (label: string, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });

const answerTestWithFailure = (reason: SqliteConnectionFailure, error: string) =>
  mockServer.use(mockApi.post('/database-tests', 200, { isConnected: false, reason, error }));

describe('EditSqliteConnectionComponent', () => {
  it('asks for the SSH address, credentials and database file of a new database without a tunnel switch', () => {
    renderEditableForm(buildCreateDraft(createDefaultDatabaseSettings(DatabaseType.SQLITE)));

    expect(getFieldValue('SSH host')).toBe('');
    expect(getFieldValue('SSH port')).toBe('22');
    expect(getFieldValue('SSH username')).toBe('');
    expect(getFieldValue('SSH password')).toBe('');
    expect(getFieldValue('Database file')).toBe('');
    expect(screen.queryByRole('checkbox', { name: 'SSH tunnel' })).toBeNull();
    expect(screen.queryByText('Advanced settings')).toBeNull();
    expect(getTestButton().disabled).toBe(true);
  });

  it('asks for the key again and offers no test when the SSH host of a saved database changes', () => {
    renderEditableForm(buildEditDraft(savedSqliteWithKey));
    expect(screen.getByRole('button', { name: 'Replace' })).toBeTruthy();
    expect(getTestButton().disabled).toBe(false);

    changeField('SSH host', 'moved.example.com');

    expect(screen.queryByRole('button', { name: 'Replace' })).toBeNull();
    expect(getFieldValue('SSH private key')).toBe('');
    expect(getFieldValue('Key passphrase')).toBe('');
    expect(screen.getAllByText(addressChangedMessage)).toHaveLength(1);
    expect(getTestButton().disabled).toBe(true);

    changeField('SSH private key', 'typed-key');

    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('asks for the password again and offers no test when the SSH port of a saved database changes', () => {
    renderEditableForm(buildEditDraft(savedSqliteWithPassword));

    changeField('SSH port', '2222');

    expect(getFieldValue('SSH password')).toBe('');
    expect(screen.getByText(addressChangedMessage)).toBeTruthy();
    expect(getTestButton().disabled).toBe(true);
  });

  it('asks for the password without the address message when the sign-in changes from a key to a password', async () => {
    const { user } = renderEditableForm(buildEditDraft(savedSqliteWithKey));

    await user.click(screen.getByRole('combobox', { name: 'SSH auth' }));
    await user.click(await screen.findByRole('option', { name: 'Password' }));

    expect(screen.queryByRole('button', { name: 'Replace' })).toBeNull();
    expect(getFieldValue('SSH password')).toBe('');
    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(true);
  });

  it('keeps the stored secret and offers the test when only the file path changes', () => {
    renderEditableForm(buildEditDraft(savedSqliteWithKey));

    changeField('Database file', '/srv/app/other.db');

    expect(screen.getByRole('button', { name: 'Replace' })).toBeTruthy();
    expect(screen.queryByText(addressChangedMessage)).toBeNull();
    expect(getTestButton().disabled).toBe(false);
  });

  it('names the saved database and sends no SSH secret when only the file path changes', async () => {
    const sentTests: ApiComponents['schemas']['DatabaseSettingsTarget'][] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/database-tests`, async ({ request }) => {
        sentTests.push(
          (await request.json()) as ApiComponents['schemas']['DatabaseSettingsTarget'],
        );

        return HttpResponse.json({ isConnected: true });
      }),
    );
    renderEditableForm(buildEditDraft(savedSqliteWithKey));

    changeField('Database file', '/srv/app/other.db');
    fireEvent.click(getTestButton());

    await screen.findByRole('button', { name: 'Submit draft' });
    expect(sentTests[0].databaseId).toBe('database-id');
    expect(sentTests[0].settings).toEqual({
      type: 'SQLITE',
      sshConnection: {
        host: 'app.example.com',
        port: 22,
        username: 'deploy',
        authType: SshTunnelAuthType.PRIVATE_KEY,
      },
      filePath: '/srv/app/other.db',
    });
  });

  it('shows the translated step and the server text without the IP hint when the file cannot be read', async () => {
    const serverError = 'cannot read /srv/app.db: permission denied';
    answerTestWithFailure('FILE_NOT_READABLE', serverError);
    renderEditableForm(buildCreateDraft(typedSqliteSettings));

    fireEvent.click(getTestButton());

    expect(
      await screen.findByText(en.databases.sqliteConnectionErrors.fileNotReadable.step),
    ).toBeTruthy();
    expect(screen.getByText(en.databases.sqliteConnectionErrors.fileNotReadable.hint)).toBeTruthy();
    expect(screen.getByText(serverError)).toBeTruthy();
    expect(screen.queryByText(en.databases.edit.ipWhitelistHint)).toBeNull();
    expect(getFieldValue('SSH host')).toBe('app.example.com');
    expect(getFieldValue('SSH port')).toBe('22');
    expect(getFieldValue('SSH username')).toBe('deploy');
    expect(getFieldValue('SSH password')).toBe('typed-password');
    expect(getFieldValue('Database file')).toBe('/srv/app/data.db');
  });

  it('shows the IP hint when the SSH server cannot be reached', async () => {
    const serverError = 'dial tcp 10.0.0.5:22: connect: connection refused';
    answerTestWithFailure('CONNECTION_FAILED', serverError);
    renderEditableForm(buildCreateDraft(typedSqliteSettings));

    fireEvent.click(getTestButton());

    expect(
      await screen.findByText(en.databases.sqliteConnectionErrors.connectionFailed.step),
    ).toBeTruthy();
    expect(screen.getByText(serverError)).toBeTruthy();
    expect(screen.getByText(en.databases.edit.ipWhitelistHint)).toBeTruthy();
  });

  it('translates the step and keeps the server text when the language changes', async () => {
    const serverError = 'open /srv/app/data.db: no such file or directory';
    answerTestWithFailure('FILE_NOT_FOUND', serverError);

    const LanguageSwitch = () => {
      const { setLocale } = useLocale();

      return <button onClick={() => setLocale('ru')}>Switch language</button>;
    };

    renderScreen(
      <>
        <LanguageSwitch />
        <DatabaseConnectionForm
          draft={buildCreateDraft(typedSqliteSettings)}
          onDraftChange={() => {}}
          onSubmit={() => {}}
          submitLabel="Submit draft"
        />
      </>,
    );

    fireEvent.click(getTestButton());
    await screen.findByText(en.databases.sqliteConnectionErrors.fileNotFound.step);

    fireEvent.click(screen.getByRole('button', { name: 'Switch language' }));

    expect(
      await screen.findByText(ru.databases.sqliteConnectionErrors.fileNotFound.step),
    ).toBeTruthy();
    expect(screen.getByText(serverError)).toBeTruthy();
  });

  it('removes the failure when an SSH setting changes', async () => {
    answerTestWithFailure('BAD_CREDENTIALS', 'ssh: unable to authenticate');
    renderEditableForm(buildCreateDraft(typedSqliteSettings));

    fireEvent.click(getTestButton());
    await screen.findByText(en.databases.sqliteConnectionErrors.badCredentials.step);

    changeField('SSH username', 'backup');

    await waitFor(() =>
      expect(
        screen.queryByText(en.databases.sqliteConnectionErrors.badCredentials.step),
      ).toBeNull(),
    );
    expect(screen.queryByText('ssh: unable to authenticate')).toBeNull();
  });

  it('removes the failure when the file path changes', async () => {
    answerTestWithFailure('NOT_SQLITE_DATABASE', 'file is not a database');
    renderEditableForm(buildCreateDraft(typedSqliteSettings));

    fireEvent.click(getTestButton());
    await screen.findByText(en.databases.sqliteConnectionErrors.notSqliteDatabase.step);

    changeField('Database file', '/srv/app/real.db');

    await waitFor(() =>
      expect(
        screen.queryByText(en.databases.sqliteConnectionErrors.notSqliteDatabase.step),
      ).toBeNull(),
    );
    expect(screen.queryByText('file is not a database')).toBeNull();
  });
});
