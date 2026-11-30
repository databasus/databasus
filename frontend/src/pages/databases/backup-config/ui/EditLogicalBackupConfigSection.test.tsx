// @vitest-environment happy-dom
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import type {
  BackupConfig,
  BackupConfigInput,
  LogicalBackupConfigInput,
} from '@/entities/backup-configs';
import { type Database, DatabaseType, createDefaultDatabaseSettings } from '@/entities/databases';
import { EditLogicalBackupConfigSection } from '@/pages/databases/backup-config/ui/EditLogicalBackupConfigSection';
import { API_BASE_PATH } from '@/shared/api';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';

const mockServer = setUpMockApi();
const database: Database = {
  id: 'database-id',
  workspaceId: 'workspace-id',
  name: 'Orders',
  settings: createDefaultDatabaseSettings(DatabaseType.POSTGRES_LOGICAL),
  notifierIds: [],
};
const logicalSettings: LogicalBackupConfigInput['settings'] = {
  type: 'LOGICAL',
  schedule: { type: 'HOURLY' },
  retention: {
    policy: 'COUNT',
    count: 5,
    period: 'WEEK',
    gfsHours: 0,
    gfsDays: 0,
    gfsWeeks: 0,
    gfsMonths: 0,
    gfsYears: 0,
  },
  isRetryIfFailed: false,
  maxFailedTriesCount: 1,
  notificationTriggers: [],
};
const config: BackupConfig = {
  cleanup: { pendingFileCount: 0, failedFileCount: 0 },
  databaseId: database.id,
  storages: [],
  completedBackupCount: 0,
  isBackupsEnabled: true,
  encryption: 'NONE',
  settings: logicalSettings,
};

const getFieldInput = (label: string) => screen.findByLabelText<HTMLInputElement>(label);

const getSaveButton = () => screen.findByRole('button', { name: /Save$/ });

const chooseOption = async ({
  fieldName,
  optionTitle,
}: {
  fieldName: string;
  optionTitle: string;
}) => {
  const control = await screen.findByRole('combobox', { name: fieldName });

  fireEvent.click(control!);

  const option = await waitFor(() => {
    const visibleOption = screen.queryByRole('option', { name: `${optionTitle}` });
    expect(visibleOption).toBeTruthy();
    return visibleOption!;
  });

  fireEvent.click(option);
};

const renderConfig = (
  schedule: LogicalBackupConfigInput['settings']['schedule'],
  retention = logicalSettings.retention,
  notificationTriggers = logicalSettings.notificationTriggers,
) => {
  const submitted: LogicalBackupConfigInput[] = [];

  mockServer.use(
    mockApi.get('/backup-configs/{databaseId}', 200, {
      ...config,
      settings: { ...logicalSettings, schedule, retention, notificationTriggers },
    }),
    mockApi.get('/logical-backups', 200, { totalUsageMb: 0, items: [] }),
    mockApi.get('/storages', 200, { items: [] }),
    http.put(`*${API_BASE_PATH}/backup-configs/:databaseId`, async ({ request }) => {
      const saved = (await request.json()) as LogicalBackupConfigInput;
      submitted.push(saved);

      return HttpResponse.json({ ...saved, databaseId: database.id });
    }),
  );

  renderScreen(
    <EditLogicalBackupConfigSection database={database} onCancel={() => {}} onSaved={() => {}} />,
  );

  return submitted;
};

const saveAndGetSubmittedSettings = async (submitted: LogicalBackupConfigInput[]) => {
  fireEvent.click(await getSaveButton());
  await waitFor(() => expect(submitted).toHaveLength(1));

  return submitted[0].settings;
};

describe('EditLogicalBackupConfigSection', () => {
  describe('storage list', () => {
    const workspaceStorages = ['Nightly', 'Offsite', 'Cold'].map((name) => ({
      id: `${name.toLowerCase()}-id`,
      workspaceId: database.workspaceId,
      name,
      settings: { type: 'LOCAL' as const },
    }));

    const toConfigStorages = (storageIds: string[]) =>
      storageIds.map((storageId) => ({
        storageId,
        sync: { storedBackupCount: 0, pendingBackupCount: 0, failingBackupCount: 0 },
      }));

    const renderEditor = ({
      storageIds,
      completedBackupCount,
      backupsToDeleteCount = 0,
    }: {
      storageIds: string[];
      completedBackupCount: number;
      backupsToDeleteCount?: number;
    }) => {
      const submitted: BackupConfigInput[] = [];
      const impactRequests: string[][] = [];
      const onSaved = vi.fn();
      mockServer.use(
        mockApi.get('/backup-configs/{databaseId}', 200, {
          ...config,
          storages: toConfigStorages(storageIds),
          completedBackupCount,
        }),
        mockApi.get('/storages', 200, { items: workspaceStorages }),
        http.get(
          `*${API_BASE_PATH}/backup-configs/:databaseId/storage-removal-impacts`,
          ({ request }) => {
            impactRequests.push(new URL(request.url).searchParams.getAll('storageId'));

            return HttpResponse.json({
              backupsToDeleteCount,
              fullBackupsToDeleteCount: 0,
              incrementalBackupsToDeleteCount: 0,
              lostWalSegmentCount: 0,
              lostWalTimeRanges: [],
            });
          },
        ),
        http.put(`*${API_BASE_PATH}/backup-configs/:databaseId`, async ({ request }) => {
          const saved = (await request.json()) as BackupConfigInput;
          submitted.push(saved);

          return HttpResponse.json({
            ...config,
            storages: toConfigStorages(saved.storages.map((storage) => storage.storageId)),
            completedBackupCount,
          });
        }),
      );
      const view = renderScreen(
        <EditLogicalBackupConfigSection
          database={database}
          onCancel={() => {}}
          onSaved={onSaved}
        />,
      );

      return { ...view, submitted, impactRequests, onSaved };
    };

    const addStorage = async (user: ReturnType<typeof renderEditor>['user'], name: string) => {
      await user.click(await screen.findByRole('combobox', { name: 'Add storage' }));
      await user.click(await screen.findByRole('option', { name }));
    };

    it('saves added storages without a dialog when the database has completed backups', async () => {
      const { user, submitted, impactRequests } = renderEditor({
        storageIds: ['nightly-id'],
        completedBackupCount: 3,
      });

      await addStorage(user, 'Offsite');
      await addStorage(user, 'Cold');
      await user.click(await getSaveButton());

      await waitFor(() => expect(submitted).toHaveLength(1));
      expect(screen.queryByRole('dialog')).toBeNull();
      expect(submitted[0].storages).toEqual([
        { storageId: 'nightly-id' },
        { storageId: 'offsite-id' },
        { storageId: 'cold-id' },
      ]);
      expect(impactRequests).toHaveLength(0);
    });

    it('names the backups a removal deletes and sends nothing when the user cancels', async () => {
      const { user, submitted, impactRequests } = renderEditor({
        storageIds: ['nightly-id', 'offsite-id'],
        completedBackupCount: 3,
        backupsToDeleteCount: 2,
      });
      await screen.findByText('Offsite');

      await user.click(screen.getByRole('button', { name: 'Remove Offsite' }));
      await user.click(await getSaveButton());

      const confirmation = await screen.findByRole('dialog');

      expect(confirmation.textContent).toContain('Sync has not finished');
      expect(confirmation.textContent).toContain('Backups to delete: 2.');
      expect(impactRequests).toEqual([['offsite-id']]);

      await user.click(within(confirmation).getByRole('button', { name: 'Cancel' }));

      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
      expect(submitted).toHaveLength(0);
      const storageList = screen.getByRole('list', { name: 'Storages' });

      expect(
        within(storageList)
          .getAllByRole('listitem')
          .map((item) => item.textContent),
      ).toEqual(['NightlyPrimary']);
      expect(await getSaveButton()).toHaveProperty('disabled', false);
    });

    it('confirms a removal without a number when every backup stays stored and saves the list', async () => {
      const { user, submitted } = renderEditor({
        storageIds: ['nightly-id', 'offsite-id'],
        completedBackupCount: 3,
      });
      await screen.findByText('Nightly');

      await user.click(screen.getByRole('button', { name: 'Remove Nightly' }));
      await user.click(await getSaveButton());

      expect(
        await screen.findByText(
          'Copies of backups in the removed storages will be deleted. Every backup stays in the remaining storages.',
        ),
      ).toBeTruthy();

      await user.click(screen.getByRole('button', { name: 'Remove storages and save' }));

      await waitFor(() => expect(submitted).toHaveLength(1));
      expect(submitted[0].storages.map((storage) => storage.storageId)).toEqual(['offsite-id']);
    });

    it('sends a reordered list without a confirmation and disables Save after the order returns', async () => {
      const { user, submitted, impactRequests } = renderEditor({
        storageIds: ['nightly-id', 'offsite-id'],
        completedBackupCount: 3,
      });
      await screen.findByText('Offsite');

      await user.click(screen.getByRole('button', { name: 'Move Offsite up' }));
      await user.click(screen.getByRole('button', { name: 'Move Offsite down' }));

      expect(await getSaveButton()).toHaveProperty('disabled', true);

      await user.click(screen.getByRole('button', { name: 'Move Offsite up' }));
      await user.click(await getSaveButton());

      await waitFor(() => expect(submitted).toHaveLength(1));
      expect(screen.queryByRole('dialog')).toBeNull();
      expect(impactRequests).toHaveLength(0);
      expect(submitted[0].storages.map((storage) => storage.storageId)).toEqual([
        'offsite-id',
        'nightly-id',
      ]);
    });

    it('saves an emptied list without a confirmation, because clearing keeps every copy', async () => {
      const { user, submitted, impactRequests } = renderEditor({
        storageIds: ['nightly-id'],
        completedBackupCount: 3,
      });
      await screen.findByText('Nightly');

      await user.click(screen.getByRole('button', { name: 'Remove Nightly' }));
      await user.click(await getSaveButton());

      await waitFor(() => expect(submitted).toHaveLength(1));
      expect(submitted[0].storages).toEqual([]);
      expect(impactRequests).toHaveLength(0);
    });

    it('counts the backups outside the new list when storages are assigned after the list was cleared', async () => {
      const { user, submitted, impactRequests } = renderEditor({
        storageIds: [],
        completedBackupCount: 3,
        backupsToDeleteCount: 1,
      });

      await addStorage(user, 'Offsite');
      await user.click(await getSaveButton());

      const confirmation = await screen.findByRole('dialog');

      expect(confirmation.textContent).toContain('Backups to delete: 1.');
      expect(impactRequests).toEqual([['nightly-id', 'cold-id']]);

      await user.click(screen.getByRole('button', { name: 'Remove storages and save' }));

      await waitFor(() => expect(submitted).toHaveLength(1));
      expect(submitted[0].storages).toEqual([{ storageId: 'offsite-id' }]);
    });
  });

  it('shows a refused save in the form with the entered values', async () => {
    const onSaved = vi.fn();
    mockServer.use(
      mockApi.get('/backup-configs/{databaseId}', 200, config),
      mockApi.get('/logical-backups', 200, { totalUsageMb: 0, items: [] }),
      mockApi.get('/storages', 200, { items: [] }),
      mockApi.put('/backup-configs/{databaseId}', 403, buildProblem('permission_denied', 403)),
    );
    renderScreen(
      <EditLogicalBackupConfigSection database={database} onCancel={() => {}} onSaved={onSaved} />,
    );
    const saveButton = await screen.findByRole('button', { name: /Save$/ });
    fireEvent.click(screen.getAllByRole('checkbox')[0]);

    fireEvent.click(saveButton);

    expect(await screen.findByText('You do not have permission to do this.')).toBeTruthy();
    expect((screen.getAllByRole('checkbox')[0] as HTMLInputElement).checked).toBe(true);
    expect(screen.getByRole('button', { name: 'Cancel' })).toHaveProperty('disabled', false);
    expect(onSaved).not.toHaveBeenCalled();
  });

  it('accepts a new retention count typed after the field is cleared, and shows the minimum after leaving it empty', async () => {
    mockServer.use(
      mockApi.get('/backup-configs/{databaseId}', 200, config),
      mockApi.get('/logical-backups', 200, { totalUsageMb: 0, items: [] }),
      mockApi.get('/storages', 200, { items: [] }),
    );
    const { user } = renderScreen(
      <EditLogicalBackupConfigSection database={database} onCancel={() => {}} onSaved={() => {}} />,
    );
    const countField = await screen.findByLabelText<HTMLInputElement>('Most recent backups');

    await user.clear(countField);

    expect(countField.value).toBe('');

    await user.type(countField, '9');

    expect(countField.value).toBe('9');

    await user.clear(countField);
    await user.tab();

    expect(countField.value).toBe('1');
  });

  describe('when a saved configuration changes', () => {
    const ENCRYPTED_OPTION = 'Encrypt backup files';

    it('sends the chosen encryption when encryption changes', async () => {
      const submitted = renderConfig({ type: 'HOURLY' });

      await chooseOption({ fieldName: 'Encryption', optionTitle: ENCRYPTED_OPTION });
      await saveAndGetSubmittedSettings(submitted);

      expect(submitted[0].encryption).toBe('ENCRYPTED');
    });

    it('sends the checked triggers without the unchecked one when notification triggers change', async () => {
      const submitted = renderConfig({ type: 'HOURLY' }, logicalSettings.retention, [
        'BACKUP_FAILED',
      ]);

      fireEvent.click(await screen.findByRole('checkbox', { name: 'Backup success' }));
      fireEvent.click(screen.getByRole('checkbox', { name: 'Backup failed' }));
      const submittedSettings = await saveAndGetSubmittedSettings(submitted);

      expect(submittedSettings.notificationTriggers).toEqual(['BACKUP_SUCCESS']);
    });

    it('says that the backup failed trigger includes failed storage writes', async () => {
      renderConfig({ type: 'HOURLY' });

      expect(
        await screen.findByRole('checkbox', {
          name: 'Backup failed',
          description: 'Includes failed writes to a storage of the list.',
        }),
      ).toBeTruthy();
      expect(
        screen.getByRole('checkbox', { name: 'Backup success' }).getAttribute('aria-describedby'),
      ).toBeNull();
    });

    it('disables Save again when encryption returns to the saved value', async () => {
      renderConfig({ type: 'HOURLY' });

      expect(await getSaveButton()).toHaveProperty('disabled', true);

      await chooseOption({ fieldName: 'Encryption', optionTitle: ENCRYPTED_OPTION });

      expect(await getSaveButton()).toHaveProperty('disabled', false);

      await chooseOption({ fieldName: 'Encryption', optionTitle: 'None' });

      expect(await getSaveButton()).toHaveProperty('disabled', true);
    });

    it('disables Save again when notification triggers return to the saved set in another order', async () => {
      renderConfig({ type: 'HOURLY' }, logicalSettings.retention, [
        'BACKUP_SUCCESS',
        'BACKUP_FAILED',
      ]);
      const successTrigger = await screen.findByRole('checkbox', { name: 'Backup success' });

      fireEvent.click(successTrigger);

      expect(await getSaveButton()).toHaveProperty('disabled', false);

      fireEvent.click(successTrigger);

      expect(await getSaveButton()).toHaveProperty('disabled', true);
    });

    it('sends the entered daily, weekly, monthly and yearly values when the GFS policy is chosen', async () => {
      const submitted = renderConfig({ type: 'HOURLY' });

      await chooseOption({
        fieldName: 'Retention policy',
        optionTitle: 'GFS (calendar retention)',
      });
      fireEvent.change(await getFieldInput('Daily backups'), { target: { value: '11' } });
      fireEvent.change(await getFieldInput('Weekly backups'), { target: { value: '12' } });
      fireEvent.change(await getFieldInput('Monthly backups'), { target: { value: '13' } });
      fireEvent.change(await getFieldInput('Yearly backups'), { target: { value: '14' } });
      const submittedSettings = await saveAndGetSubmittedSettings(submitted);

      expect(submittedSettings.retention).toMatchObject({
        policy: 'GFS',
        gfsDays: 11,
        gfsWeeks: 12,
        gfsMonths: 13,
        gfsYears: 14,
      });
    });

    it('sends the chosen period when the time period policy is chosen', async () => {
      const submitted = renderConfig({ type: 'HOURLY' });

      await chooseOption({
        fieldName: 'Retention policy',
        optionTitle: 'Time period (last N days)',
      });
      await chooseOption({ fieldName: 'Period', optionTitle: '6 months' });
      const submittedSettings = await saveAndGetSubmittedSettings(submitted);

      expect(submittedSettings.retention).toMatchObject({
        policy: 'TIME_PERIOD',
        period: 'SIX_MONTHS',
      });
    });
  });

  describe('with a schedule', () => {
    const gfsRetention: LogicalBackupConfigInput['settings']['retention'] = {
      ...logicalSettings.retention,
      policy: 'GFS',
      gfsHours: 5,
      gfsDays: 7,
    };

    const chooseScheduleType = (optionTitle: string) =>
      chooseOption({ fieldName: 'Backup interval', optionTitle });

    const chooseTime = async (time: string) => {
      const timeInput = await getFieldInput('Time of day');

      fireEvent.click(timeInput);
      fireEvent.paste(timeInput, { clipboardData: { getData: () => time } });
      fireEvent.keyDown(timeInput, { key: 'Enter' });
    };

    it('names the retention period field', async () => {
      renderConfig(
        { type: 'HOURLY' },
        { ...logicalSettings.retention, policy: 'TIME_PERIOD', period: 'MONTH' },
      );

      expect(await screen.findByRole('combobox', { name: 'Period' })).toBeTruthy();
    });

    const renderMonthlyConfig = (dayOfMonth: number) =>
      renderConfig({ type: 'MONTHLY', timeOfDay: '12:00', dayOfMonth });

    const saveAndGetSubmittedSchedule = async (submitted: LogicalBackupConfigInput[]) =>
      (await saveAndGetSubmittedSettings(submitted)).schedule;

    beforeEach(() => {
      vi.stubEnv('TZ', 'UTC');
      vi.useFakeTimers({ toFake: ['Date'] });
      vi.setSystemTime(new Date('2026-11-15T12:00:00Z'));
    });

    afterEach(() => {
      vi.unstubAllEnvs();
    });

    it('shows day 31 when a loaded config is on day 31', async () => {
      renderMonthlyConfig(31);

      const dayInput = await getFieldInput('Day of month');

      expect(dayInput.value).toBe('31');
    });

    it('submits day 31 when the user chooses day 31', async () => {
      const submitted = renderMonthlyConfig(10);
      const dayInput = await getFieldInput('Day of month');

      fireEvent.change(dayInput, { target: { value: '31' } });
      const submittedSchedule = await saveAndGetSubmittedSchedule(submitted);

      expect(submittedSchedule.dayOfMonth).toBe(31);
    });

    it('submits day 31 when the user changes only the time', async () => {
      const submitted = renderMonthlyConfig(31);
      const timeInput = await getFieldInput('Time of day');

      fireEvent.click(timeInput);
      fireEvent.paste(timeInput, { clipboardData: { getData: () => '1:00 PM' } });
      fireEvent.keyDown(timeInput, { key: 'Enter' });
      const submittedSchedule = await saveAndGetSubmittedSchedule(submitted);

      expect(submittedSchedule.timeOfDay).toBe('13:00');
      expect(submittedSchedule.dayOfMonth).toBe(31);
    });

    const fullyFilledHourlySchedule: LogicalBackupConfigInput['settings']['schedule'] = {
      type: 'HOURLY',
      timeOfDay: '12:00',
      weekday: 1,
      dayOfMonth: 1,
      cronExpression: '0 2 * * *',
    };

    it.each([
      ['Daily', 'DAILY'],
      ['Weekly', 'WEEKLY'],
      ['Monthly', 'MONTHLY'],
    ])(
      'sets the GFS hours to 24 when the type changes to %s',
      async (optionTitle, scheduleType) => {
        const submitted = renderConfig(fullyFilledHourlySchedule, gfsRetention);

        await chooseScheduleType(optionTitle);
        const submittedSettings = await saveAndGetSubmittedSettings(submitted);

        expect(submittedSettings.schedule.type).toBe(scheduleType);
        expect(submittedSettings.retention.gfsHours).toBe(24);
      },
    );

    it('keeps the GFS hours when the type changes to cron', async () => {
      const submitted = renderConfig(fullyFilledHourlySchedule, gfsRetention);

      await chooseScheduleType('Cron');
      const submittedSettings = await saveAndGetSubmittedSettings(submitted);

      expect(submittedSettings.schedule.type).toBe('CRON');
      expect(submittedSettings.retention.gfsHours).toBe(5);
    });

    it('keeps the GFS hours when only the time changes', async () => {
      const submitted = renderConfig({ type: 'DAILY', timeOfDay: '12:00' }, gfsRetention);

      await chooseTime('1:00 PM');
      const submittedSettings = await saveAndGetSubmittedSettings(submitted);

      expect(submittedSettings.schedule.timeOfDay).toBe('13:00');
      expect(submittedSettings.retention.gfsHours).toBe(5);
    });

    it('keeps Save disabled until an incomplete schedule gets its time', async () => {
      renderConfig({ type: 'HOURLY' });

      await chooseScheduleType('Daily');

      expect(await getSaveButton()).toHaveProperty('disabled', true);

      await chooseTime('4:00 AM');

      expect(await getSaveButton()).toHaveProperty('disabled', false);
    });

    it('names the fields of a weekly schedule without the word Backup', async () => {
      renderConfig({ type: 'WEEKLY', timeOfDay: '12:00', weekday: 1 });

      expect(await screen.findByLabelText('Weekday')).toBeTruthy();
      expect(screen.getByLabelText('Time of day')).toBeTruthy();
      expect(screen.queryByText('Backup weekday')).toBeNull();
      expect(screen.queryByText('Backup time of day')).toBeNull();
    });

    it('shows a saved weekday 0 as Sunday and allows saving', async () => {
      const submitted = renderConfig({ type: 'WEEKLY', timeOfDay: '12:00', weekday: 0 });
      const weekdayControl = await screen.findByRole('combobox', { name: 'Weekday' });

      expect(
        weekdayControl.closest('div')!.querySelector('button[role="combobox"]')?.textContent,
      ).toBe('Sun');

      fireEvent.click(screen.getAllByRole('checkbox')[0]);

      expect(await getSaveButton()).toHaveProperty('disabled', false);

      const submittedSchedule = await saveAndGetSubmittedSchedule(submitted);

      expect(submittedSchedule.weekday).toBe(0);
    });

    it('keeps Save disabled for a saved time zone prefix until the expression is replaced', async () => {
      const submitted = renderConfig({
        type: 'CRON',
        cronExpression: 'TZ=Europe/Moscow 0 2 * * *',
      });
      const cronInput = await getFieldInput('Cron expression (UTC)');

      expect(screen.getByText('Invalid cron expression')).toBeTruthy();

      fireEvent.click(screen.getAllByRole('checkbox')[0]);

      expect(await getSaveButton()).toHaveProperty('disabled', true);

      fireEvent.change(cronInput, { target: { value: '0 2 * * *' } });

      expect(await getSaveButton()).toHaveProperty('disabled', false);

      const submittedSchedule = await saveAndGetSubmittedSchedule(submitted);

      expect(submittedSchedule.cronExpression).toBe('0 2 * * *');
    });

    it('allows saving a saved time zone prefix after backups are turned off', async () => {
      const submitted = renderConfig({
        type: 'CRON',
        cronExpression: 'TZ=Europe/Moscow 0 2 * * *',
      });
      await getFieldInput('Cron expression (UTC)');

      fireEvent.click(screen.getAllByRole('switch')[0]);

      expect(await getSaveButton()).toHaveProperty('disabled', false);

      const submittedSettings = await saveAndGetSubmittedSettings(submitted);

      expect(submittedSettings.schedule.cronExpression).toBe('TZ=Europe/Moscow 0 2 * * *');
      expect(submitted[0].isBackupsEnabled).toBe(false);
    });
  });
});
