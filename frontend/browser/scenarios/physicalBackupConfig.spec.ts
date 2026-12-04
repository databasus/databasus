import { expect, type Page } from '@playwright/test';

import type { components } from '../../src/shared/api/schema.gen';
import { DICTIONARIES } from '../../src/shared/i18n/dictionaries';
import { applicationFixtures, workspace } from '../applicationFixtures';
import { assertEnlargedTextReflow } from '../assertEnlargedTextReflow';
import { test } from '../browserTest';
import { listedPhysicalConfigStorages, listedStorages } from '../databaseFixtures';
import { apiResponse } from '../HttpFixture';
import { openAccount } from '../openAccount';
import { openWorkspaceScreen } from '../openWorkspaceScreen';

type BackupConfig = components['schemas']['BackupConfig'];

interface OptionChoice {
  controlName: string;
  optionName: string;
}

const dictionary = DICTIONARIES.ru;
const physicalConfigCopy = dictionary.backups.physical.config;

const database: components['schemas']['Database'] = {
  id: 'orders-id',
  workspaceId: workspace.id,
  name: 'Orders',
  notifierIds: [],
  settings: {
    type: 'POSTGRES_PHYSICAL',
    backupType: 'FULL_INCREMENTAL',
    host: 'postgres.example.com',
    port: 5432,
    username: 'backup',
    sslMode: 'disable',
    sshTunnel: { isEnabled: false },
  } as components['schemas']['Database']['settings'],
};

const storedConfig: BackupConfig = {
  cleanup: { pendingFileCount: 0, failedFileCount: 0 },
  databaseId: database.id,
  storages: [],
  completedBackupCount: 0,
  isBackupsEnabled: true,
  encryption: 'NONE',
  settings: {
    type: 'PHYSICAL',
    fullBackupSchedule: { type: 'HOURLY' },
    incrementalBackupSchedule: { type: 'HOURLY' },
    retention: {
      policy: 'CHAINS_AND_FULL_BACKUPS',
      chainsCount: 3,
      fullBackups: {
        policy: 'GFS',
        count: 0,
        gfsHours: 0,
        gfsDays: 7,
        gfsWeeks: 4,
        gfsMonths: 0,
        gfsYears: 0,
      },
    },
    walLagThresholdBytes: 0,
    notificationTriggers: ['BACKUP_FAILED'],
  },
};

test.use({
  httpFixtures: [
    [
      ...applicationFixtures().filter(
        (fixture) => !['/databases', '/backup-configs', '/storages'].includes(fixture.path),
      ),
      apiResponse({ method: 'get', path: '/databases', status: 200, body: { items: [database] } }),
      apiResponse({ method: 'get', path: '/storages', status: 200, body: { items: [] } }),
      apiResponse({ method: 'get', path: '/backup-configs', status: 200, body: { items: [] } }),
      apiResponse({
        method: 'get',
        path: '/physical-backups',
        status: 200,
        body: { items: [], totalUsageMb: 0 },
      }),
      apiResponse({
        method: 'get',
        path: '/healthcheck-configs/{databaseId}',
        status: 200,
        body: {
          databaseId: database.id,
          isHealthcheckEnabled: false,
          isNotificationEnabled: false,
          intervalMinutes: 1,
          failedAttemptsBeforeUnavailable: 3,
          attemptRetentionDays: 7,
          shouldConfirmEnabling: false,
        },
      }),
      apiResponse({
        method: 'get',
        path: '/verification-configs/{databaseId}',
        status: 200,
        body: {
          databaseId: database.id,
          isAutomaticVerificationEnabled: false,
          scheduleType: 'AFTER_BACKUP',
          schedule: { type: 'DAILY' },
          afterBackupKinds: ['FULL'],
          notificationTriggers: [],
        },
      }),
      apiResponse({
        method: 'get',
        path: '/healthcheck-attempts',
        status: 200,
        body: { items: [] },
      }),
    ],
    { scope: 'test' },
  ],
});

const serveBackupConfigRoutes = async (page: Page, initialConfig = storedConfig) => {
  const submittedConfigs: BackupConfig[] = [];
  let currentConfig = initialConfig;

  await page.route(/\/api\/v1\/databases\/[^/?]+$/, (route) => route.fulfill({ json: database }));

  await page.route(/\/api\/v1\/backup-configs\/[^/?]+$/, async (route) => {
    if (route.request().method() === 'PUT') {
      const submittedConfig = route.request().postDataJSON() as BackupConfig;

      submittedConfigs.push(submittedConfig);
      currentConfig = { ...currentConfig, ...submittedConfig, databaseId: database.id };
    }

    await route.fulfill({ json: currentConfig });
  });

  return submittedConfigs;
};

const openBackupConfigSection = async (page: Page) => {
  await page.getByRole('main').getByText(dictionary.databases.tabs.config, { exact: true }).click();

  const sectionTitle = page.getByText(dictionary.databases.config.sections.backupConfig, {
    exact: true,
  });

  await sectionTitle.locator('xpath=..').locator('img[src="/icons/pen-gray.svg"]').click();
};

const chooseOption = async (page: Page, { controlName, optionName }: OptionChoice) => {
  await page.getByRole('combobox', { name: controlName, exact: true }).click();
  await page.getByRole('option', { name: optionName, exact: true }).click();
};

for (const width of [320, 1280]) {
  test(`edits a physical retention in Russian and reads it again when viewport width is ${width}`, async ({
    page,
  }) => {
    const submittedConfigs = await serveBackupConfigRoutes(page);
    await page.setViewportSize({ width, height: 720 });
    await openAccount({ page, locale: 'ru' });
    await openWorkspaceScreen({ page, locale: 'ru', tab: 'databases' });

    if (width === 320) await page.getByRole('link', { name: /^Orders/ }).click();

    await openBackupConfigSection(page);

    const saveButton = page.getByRole('button', { name: dictionary.common.actions.save });
    const dailyInput = page.getByRole('spinbutton', {
      name: physicalConfigCopy.gfsFields.daily,
      exact: true,
    });

    await expect(saveButton).toBeDisabled();

    await dailyInput.fill('9');
    await chooseOption(page, {
      controlName: physicalConfigCopy.fullBackups,
      optionName: dictionary.backups.physical.fullBackupsPolicies.lastN,
    });

    const countInput = page.getByRole('spinbutton', {
      name: physicalConfigCopy.fullBackupsCount,
      exact: true,
    });

    await countInput.fill('6');
    await expect(countInput).toBeInViewport({ ratio: 1 });

    await chooseOption(page, {
      controlName: physicalConfigCopy.fullBackups,
      optionName: dictionary.backups.physical.fullBackupsPolicies.gfs,
    });
    await expect(dailyInput).toHaveValue('9');

    await chooseOption(page, {
      controlName: physicalConfigCopy.fullBackups,
      optionName: dictionary.backups.physical.fullBackupsPolicies.lastN,
    });
    await expect(countInput).toHaveValue('6');

    await expect(saveButton).toBeEnabled();
    await assertEnlargedTextReflow(page);

    await saveButton.click();
    await expect(saveButton).toBeHidden();

    expect(submittedConfigs).toHaveLength(1);
    expect(submittedConfigs[0].settings).toMatchObject({
      retention: {
        policy: 'CHAINS_AND_FULL_BACKUPS',
        chainsCount: 3,
        fullBackups: {
          policy: 'LAST_N',
          count: 6,
          gfsHours: 0,
          gfsDays: 0,
          gfsWeeks: 0,
          gfsMonths: 0,
          gfsYears: 0,
        },
      },
    });

    await expect(page.getByText(physicalConfigCopy.fullBackupsKept, { exact: true })).toBeVisible();
    await expect(
      page.getByText(physicalConfigCopy.fullBackupsCountValue.replace('{{count}}', '6'), {
        exact: true,
      }),
    ).toBeVisible();
  });
}

for (const width of [320, 1280]) {
  test(`shows the sync of a two-storage list and names the losses of a removal in Russian when viewport width is ${width}`, async ({
    page,
  }) => {
    const configCopy = dictionary.backups.config;
    const removalCopy = dictionary.backups.storageRemoval;
    const [primaryStorage, secondStorage] = listedStorages;
    const submittedConfigs = await serveBackupConfigRoutes(page, {
      ...storedConfig,
      completedBackupCount: 10,
      storages: listedPhysicalConfigStorages,
    });
    await page.route(/\/api\/v1\/storages(\?.*)?$/, (route) =>
      route.fulfill({ json: { items: listedStorages } }),
    );
    await page.route(
      /\/api\/v1\/backup-configs\/[^/?]+\/storage-removal-impacts(\?.*)?$/,
      (route) =>
        route.fulfill({
          json: {
            backupsToDeleteCount: 2,
            fullBackupsToDeleteCount: 0,
            incrementalBackupsToDeleteCount: 2,
            lostWalSegmentCount: 240,
            lostWalTimeRanges: [{ from: '2026-10-18T11:00:00Z', to: '2026-10-18T12:00:00Z' }],
          },
        }),
    );
    await page.setViewportSize({ width, height: 720 });
    await openAccount({ page, locale: 'ru' });
    await openWorkspaceScreen({ page, locale: 'ru', tab: 'databases' });

    if (width === 320) await page.getByRole('link', { name: /^Orders/ }).click();

    await page
      .getByRole('main')
      .getByText(dictionary.databases.tabs.config, { exact: true })
      .click();

    const shownStorages = page.getByRole('list', { name: configCopy.storageList, exact: true });
    await expect(shownStorages.getByRole('listitem')).toHaveText([
      `${primaryStorage.name}${configCopy.primaryStorage}`,
      `${secondStorage.name}${configCopy.syncSummary.replace('{{stored}}', '4').replace('{{total}}', '10')}${configCopy.syncFailing.replace('{{count}}', '1')}`,
    ]);
    await assertEnlargedTextReflow(page);

    await openBackupConfigSection(page);
    await page
      .getByRole('button', {
        name: configCopy.removeStorage.replace('{{storage}}', primaryStorage.name),
        exact: true,
      })
      .click();
    await page.getByRole('button', { name: dictionary.common.actions.save }).click();

    const confirmation = page.getByRole('dialog', {
      name: dictionary.common.confirmation.title,
      exact: true,
    });
    await expect(confirmation).toContainText(removalCopy.physicalLosses);
    await expect(confirmation).toContainText(
      removalCopy.incrementalBackupsDeleted.replace('{{count}}', '2'),
    );
    await expect(confirmation).toContainText(removalCopy.lostWalPeriods);
    await assertEnlargedTextReflow(page);

    await confirmation.getByRole('button', { name: dictionary.common.actions.cancel }).click();

    await expect(confirmation).toBeHidden();
    await expect(
      page.getByRole('list', { name: configCopy.storageList, exact: true }).getByRole('listitem'),
    ).toHaveCount(1);
    expect(submittedConfigs).toHaveLength(0);
  });
}
