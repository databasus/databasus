// @vitest-environment happy-dom
import { screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { type BackupConfig, toLogicalBackupConfigInput } from '@/entities/backup-configs';
import { type Database, DatabaseType, createDefaultDatabaseSettings } from '@/entities/databases';
import type { Schedule } from '@/entities/schedules';
import { ShowLogicalBackupConfigComponent } from '@/pages/databases/backup-config/ui/ShowLogicalBackupConfigComponent';
import { mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';

const mockServer = setUpMockApi();
const database: Database = {
  id: 'database-id',
  workspaceId: 'workspace-id',
  name: 'Orders',
  settings: createDefaultDatabaseSettings(DatabaseType.POSTGRES_LOGICAL),
  notifierIds: [],
};

const buildConfig = (
  schedule: Schedule,
  storages: BackupConfig['storages'] = [],
  completedBackupCount = 0,
): BackupConfig => ({
  cleanup: { pendingFileCount: 0, failedFileCount: 0 },
  databaseId: database.id,
  storages,
  completedBackupCount,
  isBackupsEnabled: true,
  encryption: 'NONE',
  settings: {
    type: 'LOGICAL',
    schedule,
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
  },
});

const renderConfig = (config: BackupConfig) =>
  renderScreen(
    <ShowLogicalBackupConfigComponent
      database={database}
      backupConfig={toLogicalBackupConfigInput(config)!}
      storages={config.storages}
      completedBackupCount={config.completedBackupCount}
    />,
  );

const renderWeeklyConfig = (weekday: number) =>
  renderConfig(buildConfig({ type: 'WEEKLY', timeOfDay: '12:00', weekday }));

describe('ShowLogicalBackupConfigComponent', () => {
  beforeEach(() => {
    vi.stubEnv('TZ', 'UTC');
  });

  afterEach(() => {
    vi.unstubAllEnvs();
  });

  it('names the fields of a weekly schedule without the word Backup', async () => {
    renderWeeklyConfig(1);

    expect(await screen.findByText('Weekday')).toBeTruthy();
    expect(screen.getByText('Time of day')).toBeTruthy();
    expect(screen.getByText('Mon')).toBeTruthy();
    expect(screen.queryByText('Backup weekday')).toBeNull();
    expect(screen.queryByText('Backup time of day')).toBeNull();
  });

  it('shows a saved weekday 0 as Sunday', async () => {
    renderWeeklyConfig(0);

    expect(await screen.findByText('Sun')).toBeTruthy();
  });

  it('lists every storage in order with the primary mark and a sync summary only while copies are missing', async () => {
    mockServer.use(
      mockApi.get('/storages', 200, {
        items: ['Nightly', 'Offsite', 'Cold'].map((name) => ({
          id: `${name.toLowerCase()}-id`,
          workspaceId: database.workspaceId,
          name,
          settings: { type: 'LOCAL' as const },
        })),
      }),
    );
    renderConfig(
      buildConfig(
        { type: 'HOURLY' },
        [
          {
            storageId: 'nightly-id',
            sync: { storedBackupCount: 10, pendingBackupCount: 0, failingBackupCount: 0 },
          },
          {
            storageId: 'offsite-id',
            sync: { storedBackupCount: 4, pendingBackupCount: 5, failingBackupCount: 1 },
          },
          {
            storageId: 'cold-id',
            sync: { storedBackupCount: 0, pendingBackupCount: 0, failingBackupCount: 0 },
          },
        ],
        10,
      ),
    );

    const list = screen.getByRole('list', { name: 'Storages' });
    await within(list).findByText('Cold');
    const items = within(list).getAllByRole('listitem');

    expect(items.map((item) => item.textContent)).toEqual([
      'NightlyPrimary',
      'OffsiteCopied 4 of 10Copies failing: 1',
      'ColdCopied 0 of 10',
    ]);
    expect(items.map((item) => within(item).queryAllByRole('status').length)).toEqual([0, 1, 0]);
  });

  it('says that no storage is chosen for an empty list', async () => {
    renderConfig(buildConfig({ type: 'HOURLY' }));

    expect(await screen.findByText('No storage')).toBeTruthy();
  });
});
