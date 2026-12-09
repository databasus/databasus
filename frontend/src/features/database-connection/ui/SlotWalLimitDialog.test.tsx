// @vitest-environment happy-dom
import { getDefaultNormalizer, screen, waitFor } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';

import {
  DatabaseType,
  type DatabaseSettingsTarget,
  type SlotWalLimitCheck,
  createDefaultDatabaseSettings,
} from '@/entities/databases';
import { SlotWalLimitDialog } from '@/features/database-connection/ui/SlotWalLimitDialog';
import { API_BASE_PATH, type ApiComponents } from '@/shared/api';
import { useLocale } from '@/shared/i18n';
import { en } from '@/shared/i18n/locales/en';
import { ru } from '@/shared/i18n/locales/ru';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';

const mockServer = setUpMockApi();

const BYTES_PER_GIGABYTE = 1024 * 1024 * 1024;

const target: DatabaseSettingsTarget = {
  workspaceId: 'workspace-id',
  settings: {
    ...createDefaultDatabaseSettings(DatabaseType.POSTGRES_PHYSICAL),
    host: 'db.example.com',
    username: 'postgres',
    password: 'secret',
  },
};

const settableCheck: SlotWalLimitCheck = {
  isLimitSet: false,
  proposedLimitBytes: 25 * BYTES_PER_GIGABYTE,
  canSetLimit: true,
  hasOtherSlots: false,
  isOtherSlotAboveProposedLimit: false,
  isManagedService: false,
};

const singleServerCommand =
  "ALTER SYSTEM SET max_slot_wal_keep_size = '25GB';\nSELECT pg_reload_conf();";

const copy = en.databases.slotWalLimit;

interface DialogOptions {
  onCheckAgain?: () => Promise<void>;
  isWithLanguageSwitch?: boolean;
}

const LanguageSwitch = () => {
  const { setLocale } = useLocale();

  return <button onClick={() => setLocale('ru')}>Switch language</button>;
};

const renderDialog = ({
  onCheckAgain = async () => {},
  isWithLanguageSwitch,
}: DialogOptions = {}) =>
  renderScreen(
    <>
      {isWithLanguageSwitch && <LanguageSwitch />}
      <SlotWalLimitDialog target={target} onCheckAgain={onCheckAgain} onClose={() => {}} />
    </>,
  );

const mockChecksInOrder = (...checks: SlotWalLimitCheck[]) => {
  const sentChecks: ApiComponents['schemas']['DatabaseSettingsTarget'][] = [];

  mockServer.use(
    http.post(`*${API_BASE_PATH}/slot-wal-limit-checks`, async ({ request }) => {
      sentChecks.push((await request.json()) as ApiComponents['schemas']['DatabaseSettingsTarget']);

      return HttpResponse.json(checks[Math.min(sentChecks.length, checks.length) - 1]);
    }),
  );

  return sentChecks;
};

// A command keeps its line breaks, so the query must not collapse them.
const getCommand = (command: string) =>
  screen.getByText(command, {
    normalizer: getDefaultNormalizer({ trim: false, collapseWhitespace: false }),
  });

const findSetButton = () => screen.findByRole('button', { name: 'Set 25 GB limit' });

const getCheckAgainButton = () => screen.getByRole('button', { name: copy.checkAgain });

describe('SlotWalLimitDialog', () => {
  it('shows only the reason and a loader while the check is pending', async () => {
    const pendingCheck = mockApi.pending('post', '/slot-wal-limit-checks');
    mockServer.use(pendingCheck.handler);
    renderDialog();

    expect(await screen.findByRole('status', { name: copy.checking })).toBeTruthy();
    expect(screen.getByText(copy.explanation)).toBeTruthy();
    expect(screen.queryByRole('radiogroup', { name: copy.platformLabel })).toBeNull();
    expect(screen.queryByText(/max_slot_wal_keep_size/)).toBeNull();
    expect(screen.queryByRole('button', { name: /^Set / })).toBeNull();
    expect(screen.queryByText(/25 GB/)).toBeNull();
  });

  it('shows the reason of a failed check and points to Check again', async () => {
    mockServer.use(
      mockApi.post('/slot-wal-limit-checks', 400, {
        ...buildProblem('database_connection_failed', 400),
        detail: 'connection refused',
      }),
    );
    renderDialog();

    expect(
      await screen.findByText(
        'Databasus could not check the server. Fix the cause, then use Check again: Could not connect to the database: connection refused',
      ),
    ).toBeTruthy();
    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.queryByRole('radiogroup', { name: copy.platformLabel })).toBeNull();
    expect(screen.queryByRole('button', { name: /^Set / })).toBeNull();
  });

  it('says that the server now has a limit when the check finds one', async () => {
    mockChecksInOrder({ ...settableCheck, isLimitSet: true, limitBytes: 5 * BYTES_PER_GIGABYTE });
    renderDialog();

    expect(await screen.findByText(copy.limitAlreadySet)).toBeTruthy();
    expect(screen.queryByText(/25 GB/)).toBeNull();
    expect(screen.queryByRole('radiogroup', { name: copy.platformLabel })).toBeNull();
    expect(screen.queryByRole('button', { name: /^Set / })).toBeNull();
  });

  it('recommends the proposed limit with its reason and its cost', async () => {
    mockChecksInOrder(settableCheck);
    renderDialog();

    const recommendation = await screen.findByText(/We recommend a limit of 25 GB/);
    expect(recommendation.textContent).toContain('a quarter of the size of your databases');
    expect(recommendation.textContent).toContain('at least 10 GB');
    expect(recommendation.textContent).toContain('deletes the oldest files');
    expect(recommendation.textContent).toContain('the next one starts from a full backup');
  });

  it('selects the single server and offers the set button with Check again as outline', async () => {
    mockChecksInOrder(settableCheck);
    renderDialog();

    const setButton = await findSetButton();
    expect(
      screen.getByRole('radio', { name: copy.platforms.singleServer }).getAttribute('aria-checked'),
    ).toBe('true');
    expect(screen.getByText(copy.instructions.setByDatabasus)).toBeTruthy();
    expect(screen.getByText(copy.or)).toBeTruthy();
    expect(
      setButton.compareDocumentPosition(screen.getByText(copy.instructions.runManually)) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(
      setButton.compareDocumentPosition(getCommand(singleServerCommand)) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(setButton.getAttribute('data-variant')).toBe('filled');
    expect(getCheckAgainButton().getAttribute('data-variant')).toBe('outline');
  });

  it('shows the superuser commands without the set button when the user may not set the limit', async () => {
    mockChecksInOrder({ ...settableCheck, canSetLimit: false });
    renderDialog();

    expect(await screen.findByText(copy.instructions.runAsSuperuser)).toBeTruthy();
    expect(getCommand(singleServerCommand)).toBeTruthy();
    expect(screen.queryByRole('button', { name: /^Set / })).toBeNull();
    expect(getCheckAgainButton().getAttribute('data-variant')).toBe('filled');
  });

  it('selects the cloud provider and names the setting for a managed PostgreSQL service', async () => {
    mockChecksInOrder({ ...settableCheck, canSetLimit: false, isManagedService: true });
    renderDialog();

    expect(
      await screen.findByText(
        (_, element) =>
          element?.tagName === 'P' &&
          !!element.textContent?.startsWith(
            "Set max_slot_wal_keep_size to 25GB in your provider's",
          ),
      ),
    ).toBeTruthy();
    expect(
      screen
        .getByRole('radio', {
          name: `${copy.platforms.cloudProvider} (Amazon RDS, Google Cloud SQL, Azure, Aiven)`,
        })
        .getAttribute('aria-checked'),
    ).toBe('true');
  });

  it('shows the Patroni and CloudNativePG commands with the proposed limit', async () => {
    mockChecksInOrder(settableCheck);
    const { user } = renderDialog();
    await findSetButton();

    await user.click(screen.getByRole('radio', { name: 'Patroni' }));

    expect(
      await screen.findByText("patronictl edit-config -p 'max_slot_wal_keep_size=25GB'"),
    ).toBeTruthy();
    expect(screen.getByText(copy.instructions.patroni)).toBeTruthy();
    expect(screen.queryByRole('button', { name: /^Set / })).toBeNull();

    await user.click(screen.getByRole('radio', { name: 'CloudNativePG (CNPG)' }));

    await screen.findByText(copy.instructions.cloudNativePg);
    expect(
      getCommand('spec:\n  postgresql:\n    parameters:\n      max_slot_wal_keep_size: "25GB"'),
    ).toBeTruthy();
  });

  it('warns about replicas only when the source has other slots', async () => {
    mockChecksInOrder({ ...settableCheck, hasOtherSlots: true });
    renderDialog();

    expect(
      await screen.findByText(
        'This limit applies to every replication slot on this server. A replica that falls more than 25 GB behind loses its connection and has to be rebuilt.',
      ),
    ).toBeTruthy();
    expect(await findSetButton()).toBeTruthy();
  });

  it('shows no replica warning on a single server', async () => {
    mockChecksInOrder(settableCheck);
    renderDialog();
    await findSetButton();

    expect(screen.queryByText(/A replica/)).toBeNull();
  });

  it('says that a replica is too far behind and withholds the button when a slot is above the limit', async () => {
    mockChecksInOrder({
      ...settableCheck,
      hasOtherSlots: true,
      isOtherSlotAboveProposedLimit: true,
    });
    renderDialog();

    expect(
      await screen.findByText(
        'A replica on this server is already more than 25 GB behind, and this limit would cut it off. Check the replica first.',
      ),
    ).toBeTruthy();
    expect(screen.queryByText(/applies to every replication slot/)).toBeNull();
    expect(screen.getByText(copy.instructions.runAsSuperuser)).toBeTruthy();
    expect(screen.queryByRole('button', { name: /^Set / })).toBeNull();
  });

  it('sets the limit once for a double click and then reruns the test', async () => {
    mockChecksInOrder(settableCheck);
    const sentSets: ApiComponents['schemas']['DatabaseSettingsTarget'][] = [];
    const pendingSet = mockApi.pending('post', '/slot-wal-limits');
    mockServer.use(
      http.post(`*${API_BASE_PATH}/slot-wal-limits`, async ({ request }) => {
        sentSets.push((await request.json()) as ApiComponents['schemas']['DatabaseSettingsTarget']);

        return pendingSet.response;
      }),
    );
    let checkAgainCount = 0;
    const { user } = renderDialog({
      onCheckAgain: async () => {
        checkAgainCount++;
      },
    });
    const setButton = await findSetButton();

    await user.dblClick(setButton);
    await waitFor(() => expect(sentSets).toHaveLength(1));
    pendingSet.respond(HttpResponse.json({ limitBytes: 25 * BYTES_PER_GIGABYTE }, { status: 201 }));

    await waitFor(() => expect(checkAgainCount).toBe(1));
    expect(sentSets).toHaveLength(1);
    expect(sentSets[0].settings).toMatchObject({ host: 'db.example.com', password: 'secret' });
  });

  it('replaces the button with the superuser commands for good when the set is refused', async () => {
    const sentChecks = mockChecksInOrder(settableCheck);
    mockServer.use(
      mockApi.post('/slot-wal-limits', 409, buildProblem('slot_wal_limit_not_settable', 409)),
    );
    const { user } = renderDialog();

    await user.click(await findSetButton());

    const setFailure = await screen.findByText(en.errors.slotWalLimitNotSettable);
    const command = getCommand(singleServerCommand);

    expect(
      setFailure.compareDocumentPosition(command) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(screen.queryByRole('button', { name: /^Set / })).toBeNull();

    await user.click(getCheckAgainButton());

    await waitFor(() => expect(sentChecks).toHaveLength(2));
    expect(await screen.findByText(copy.stillMissing)).toBeTruthy();
    expect(screen.getByText(en.errors.slotWalLimitNotSettable)).toBeTruthy();
    expect(screen.queryByRole('button', { name: /^Set / })).toBeNull();
  });

  it('shows the reason of another failed set and keeps the button', async () => {
    mockChecksInOrder(settableCheck);
    mockServer.use(
      mockApi.post('/slot-wal-limits', 400, {
        ...buildProblem('database_connection_failed', 400),
        detail: 'connection refused',
      }),
    );
    const { user } = renderDialog();

    await user.click(await findSetButton());

    expect(
      await screen.findByText('Could not connect to the database: connection refused'),
    ).toBeTruthy();
    expect(getCommand(singleServerCommand)).toBeTruthy();
    expect((await findSetButton()).hasAttribute('disabled')).toBe(false);

    await user.click(getCheckAgainButton());

    expect(await screen.findByText(copy.stillMissing)).toBeTruthy();
    expect(screen.queryByText('Could not connect to the database: connection refused')).toBeNull();
  });

  it('reruns the test once for a double click on Check again and disables the set button meanwhile', async () => {
    mockChecksInOrder(settableCheck);
    let checkAgainCount = 0;
    let finishTest: () => void = () => {};
    const { user } = renderDialog({
      onCheckAgain: () => {
        checkAgainCount++;

        return new Promise<void>((resolve) => {
          finishTest = resolve;
        });
      },
    });
    const setButton = await findSetButton();

    await user.dblClick(getCheckAgainButton());

    expect(checkAgainCount).toBe(1);
    expect(setButton.hasAttribute('disabled')).toBe(true);
    expect(getCheckAgainButton().hasAttribute('disabled')).toBe(true);

    finishTest();
    await waitFor(() => expect(setButton.hasAttribute('disabled')).toBe(false));
  });

  it('keeps the platform and instructions and says the limit is still missing after Check again', async () => {
    const sentChecks = mockChecksInOrder({ ...settableCheck, canSetLimit: false });
    const { user } = renderDialog();
    await screen.findByText(copy.instructions.runAsSuperuser);

    await user.click(screen.getByRole('radio', { name: 'Patroni' }));
    await user.click(getCheckAgainButton());

    const stillMissing = await screen.findByText(copy.stillMissing);
    await waitFor(() => expect(sentChecks).toHaveLength(2));
    const patroniCommand = screen.getByText(
      "patronictl edit-config -p 'max_slot_wal_keep_size=25GB'",
    );

    expect(
      patroniCommand.compareDocumentPosition(stillMissing) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(screen.queryByRole('status', { name: copy.checking })).toBeNull();
  });

  it('keeps the selected platform when the language changes', async () => {
    mockChecksInOrder(settableCheck);
    const { user } = renderDialog({ isWithLanguageSwitch: true });
    await findSetButton();

    await user.click(screen.getByRole('radio', { name: 'Patroni' }));
    await user.click(screen.getByRole('button', { name: 'Switch language' }));

    expect(await screen.findByText(ru.databases.slotWalLimit.title)).toBeTruthy();
    expect(screen.getByText(ru.databases.slotWalLimit.instructions.patroni)).toBeTruthy();
    expect(
      screen.getByText("patronictl edit-config -p 'max_slot_wal_keep_size=25GB'"),
    ).toBeTruthy();
  });
});
