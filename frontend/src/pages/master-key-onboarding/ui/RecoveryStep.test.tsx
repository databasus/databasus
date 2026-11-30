// @vitest-environment happy-dom
import { act, screen, within } from '@testing-library/react';
import { useEffect } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import type { StepProgress } from '@/pages/master-key-onboarding/ui/OnboardingStepFrame';
import { type RecoveryStory, RecoveryStep } from '@/pages/master-key-onboarding/ui/RecoveryStep';
import { DICTIONARIES, type LocaleContextValue, useLocale } from '@/shared/i18n';
import { renderScreen } from '@/shared/lib/test/renderScreen';
import { type ThemeMode, useTheme } from '@/shared/theme';

const text = DICTIONARIES.en.masterKey.onboarding;

const progress: StepProgress = {
  stepNumber: 1,
  stepCount: 2,
  isLast: false,
  isCompleting: false,
  completionError: undefined,
  onComplete: () => {},
};

const controls: {
  setLocale?: LocaleContextValue['setLocale'];
  setTheme?: (theme: ThemeMode) => void;
} = {};

function Controls() {
  const { setLocale } = useLocale();
  const { setTheme } = useTheme();

  useEffect(() => {
    controls.setLocale = setLocale;
    controls.setTheme = setTheme;
  }, [setLocale, setTheme]);

  return null;
}

const renderStep = (story: RecoveryStory) =>
  renderScreen(
    <>
      <Controls />
      <RecoveryStep story={story} progress={progress} />
    </>,
  );

const advance = (milliseconds: number) =>
  act(async () => {
    await vi.advanceTimersByTimeAsync(milliseconds);
  });

const getStageList = () =>
  screen.getByRole('list', { name: (name) => name.length > 0 && name !== undefined });

const getStageNames = () =>
  within(getStageList())
    .getAllByRole('listitem')
    .map((stage) => stage.lastElementChild?.textContent);

const getMarkedStage = () =>
  within(getStageList())
    .getAllByRole('listitem')
    .find((stage) => stage.getAttribute('aria-current') === 'step')?.lastElementChild?.textContent;

const getScene = () => document.querySelector('figure svg')!;

const getKeyOpacity = () =>
  [...getScene().querySelectorAll('text')].find(
    (label) => label.textContent === text.scene.masterKey,
  )?.parentElement?.style.opacity;

const advanceUntilLastStageIsMarked = async () => {
  const stageNames = getStageNames();
  const lastStage = stageNames[stageNames.length - 1];
  for (let elapsed = 0; elapsed < 29_000 && getMarkedStage() !== lastStage; elapsed += 100) {
    await advance(100);
  }
};

const getShownOpacity = (element: Element) => {
  let opacity = 1;
  for (let part: Element | null = element; part; part = part.parentElement) {
    if (part instanceof SVGElement && part.style.opacity) opacity *= Number(part.style.opacity);
  }

  return opacity;
};

const CLAIMED_BACKUP = /(is|are|has been) (already )?backed up/i;

const getActionButton = () =>
  screen.getByRole('button', { name: (name) => name.length > 0 && !name.startsWith('Language') });

const mockReducedMotion = () => {
  const matchMedia = window.matchMedia.bind(window);
  vi.spyOn(window, 'matchMedia').mockImplementation((query) => {
    const mediaQuery = matchMedia(query);
    if (query.includes('prefers-reduced-motion')) {
      Object.defineProperty(mediaQuery, 'matches', { value: true });
    }

    return mediaQuery;
  });
};

beforeEach(() => {
  vi.useFakeTimers({
    toFake: [
      'setTimeout',
      'clearTimeout',
      'setInterval',
      'clearInterval',
      'Date',
      'requestAnimationFrame',
      'cancelAnimationFrame',
      'performance',
    ],
  });
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('Server-loss step', () => {
  it('lists the stages of the server loss in order, with no stage about a database outage', async () => {
    renderStep('SERVER_LOSS');
    await advance(0);

    expect(screen.getByRole('heading', { name: text.serverLoss.title, level: 1 })).toBeTruthy();
    expect(getStageList().getAttribute('aria-label')).toBe(text.stagesLabel);
    expect(getStageNames()).toEqual([
      'Databasus backs up the database and itself to the storages',
      'The Databasus server goes down, the database keeps running',
      'You start a new server',
      'Databasus restores itself from its backup with your master key',
      'Database backups continue',
    ]);
    expect(getStageNames().some((stage) => /database (server )?goes down/i.test(stage!))).toBe(
      false,
    );
    expect(getScene().textContent).toContain(text.legend.databaseBackups);
    expect(getScene().textContent).toContain(text.legend.databasusBackups);
    expect(getScene().getAttribute('aria-hidden')).toBe('true');
  });

  it('says Databasus backs itself up in a title with no description and claims no backup', async () => {
    renderStep('SERVER_LOSS');
    await advance(0);

    const title = screen.getByRole('heading', { level: 1 });

    expect(title.textContent).toContain('backs itself up');
    expect(title.nextElementSibling?.tagName).not.toBe('P');
    expect(screen.getByRole('main').textContent).not.toMatch(CLAIMED_BACKUP);
  });

  it('keeps the scene between passes and drops the oldest copy from a full row', async () => {
    renderStep('SERVER_LOSS');
    await advance(0);
    const scene = getScene().firstElementChild;
    const getDatabaseCopies = () =>
      [...scene!.querySelectorAll('rect')].filter(
        (copy) => copy.style.fill === 'var(--app-database-backup)',
      );
    const [oldestCopy] = getDatabaseCopies();
    const getDatabasusCopies = () =>
      [...scene!.querySelectorAll('rect')].filter(
        (copy) => copy.style.fill === 'var(--app-databasus-backup)',
      );

    expect(getDatabaseCopies()).toHaveLength(2);

    await advance(28_000);

    expect(getScene().firstElementChild).toBe(scene);
    expect(getDatabaseCopies()).toHaveLength(4);
    expect(getDatabasusCopies()).toHaveLength(4);

    await advance(44_000);

    expect(getScene().firstElementChild).toBe(scene);
    expect(getDatabaseCopies()).toHaveLength(8);
    expect(oldestCopy.isConnected).toBe(false);
  });

  it('removes the master key once Databasus is restored', async () => {
    renderStep('SERVER_LOSS');

    await advanceUntilLastStageIsMarked();

    expect(getKeyOpacity()).toBe('0');
  });

  it('starts 7.5 seconds after the step appears, marks every stage before the action unlocks and repeats', async () => {
    renderStep('SERVER_LOSS');
    const markedStages: string[] = [];
    await advance(0);
    const startingScene = getScene().innerHTML;

    await advance(7_400);

    expect(getMarkedStage()).toBeUndefined();
    expect(getScene().innerHTML).toBe(startingScene);

    for (let elapsed = 7_400; elapsed < 29_000; elapsed += 100) {
      await advance(100);
      const markedStage = getMarkedStage();
      if (markedStage && markedStages[markedStages.length - 1] !== markedStage)
        markedStages.push(markedStage);
    }

    expect(markedStages.slice(0, 5)).toEqual(getStageNames());
    expect(markedStages.length).toBeGreaterThan(5);
    expect(markedStages[5]).toBe(getStageNames()[0]);
  });

  it('translates the step and restarts the story from the first stage on a language change', async () => {
    renderStep('SERVER_LOSS');
    await advance(17_000);
    expect(getMarkedStage()).toBe(getStageNames()[2]);

    act(() => controls.setLocale!('ru'));
    await advance(0);

    const russian = DICTIONARIES.ru.masterKey.onboarding;
    expect(screen.getByRole('heading', { name: russian.serverLoss.title, level: 1 })).toBeTruthy();
    expect(getStageNames()[0]).toBe(russian.serverLoss.stages.backups);
    expect(getMarkedStage()).toBe(russian.serverLoss.stages.backups);
    expect(getScene().textContent).toContain(russian.legend.databasusBackups);
    expect(getScene().textContent).toContain(russian.scene.databaseRunning);
    expect(getActionButton().textContent).toBe(russian.nextIn.replace('{{seconds}}', '13'));
  });

  it('keeps the marked stage and the backup colors on a theme switch and paints the scene only with theme colors', async () => {
    renderStep('SERVER_LOSS');
    await advance(8_000);
    const markedStage = getMarkedStage();
    const getBackupColors = () =>
      ['--app-database-backup', '--app-databasus-backup'].map((variable) =>
        document.documentElement.style.getPropertyValue(variable),
      );
    const lightBackupColors = getBackupColors();

    act(() => controls.setTheme!('dark'));
    await advance(0);

    expect(getMarkedStage()).toBe(markedStage);
    expect(lightBackupColors.every((color) => color !== '')).toBe(true);
    expect(getBackupColors()).toEqual(lightBackupColors);

    const paintedElements = [...getScene().querySelectorAll<SVGElement>('*')];
    const colors = paintedElements
      .flatMap((element) => [
        element.style.getPropertyValue('fill'),
        element.style.getPropertyValue('stroke'),
      ])
      .filter((color) => color !== '' && color !== 'none');

    expect(colors.length).toBeGreaterThan(0);
    expect(colors.every((color) => /^var\(--app-[a-z-]+\)$/.test(color))).toBe(true);
  });

  it('shows a still scene with no marked stage under reduced motion and still waits 30 seconds', async () => {
    mockReducedMotion();
    renderStep('SERVER_LOSS');
    await advance(0);
    const stillScene = getScene().innerHTML;

    expect(getStageNames()).toHaveLength(5);
    expect(stillScene).not.toBe('');

    await advance(29_000);

    expect(getMarkedStage()).toBeUndefined();
    expect(getScene().innerHTML).toBe(stillScene);
    expect(getActionButton().hasAttribute('disabled')).toBe(true);

    await advance(1_000);

    expect(getActionButton().textContent).toBe(text.next);
    expect(getActionButton().hasAttribute('disabled')).toBe(false);
  });
});

describe('Cloud-loss step', () => {
  it('lists the stages of the cloud loss in order with both kinds of backups labelled in each cloud', async () => {
    renderStep('CLOUD_LOSS');
    await advance(0);

    expect(screen.getByRole('heading', { name: text.cloudLoss.title, level: 1 })).toBeTruthy();
    expect(getStageNames()).toEqual([
      'Databasus backs up to both clouds',
      'Cloud #1 goes down with its servers',
      'You start a new server in cloud #2',
      'Databasus restores itself from its backup with your master key',
      'Databasus restores the database',
    ]);
    expect(getScene().textContent).toContain(text.legend.databaseBackups);
    expect(getScene().textContent).toContain(text.legend.databasusBackups);
    expect(getScene().textContent).toContain('Cloud #1(America)');
    expect(getScene().textContent).toContain('for example, AWS');
    expect(getScene().textContent).toContain('Cloud #2(Europe)');
    expect(getScene().textContent).toContain('for example, Hetzner');
  });

  it('says root admin can back up to 2 or more storages in a title with no description', async () => {
    renderStep('CLOUD_LOSS');
    await advance(0);

    const title = screen.getByRole('heading', { level: 1 });

    expect(title.textContent).toContain('2 or more storages');
    expect(title.nextElementSibling?.tagName).not.toBe('P');
    expect(screen.getByRole('main').textContent).not.toMatch(CLAIMED_BACKUP);
  });

  it('removes the master key once Databasus is restored', async () => {
    renderStep('CLOUD_LOSS');

    await advanceUntilLastStageIsMarked();

    expect(getKeyOpacity()).toBe('0');
  });

  it('restores the database through Databasus, not straight from the storage', async () => {
    renderStep('CLOUD_LOSS');
    await advanceUntilLastStageIsMarked();
    const getDatabaseCopies = () =>
      [...getScene().querySelectorAll('rect')].filter(
        (copy) => copy.style.fill === 'var(--app-database-backup)',
      );
    const shownCopies = new Set(getDatabaseCopies());

    for (let elapsed = 0; elapsed < 3_800; elapsed += 50) {
      await advance(50);
      getDatabaseCopies().forEach((copy) => shownCopies.add(copy));
    }
    const finishedFlights = [...shownCopies].filter((copy) => !copy.isConnected);

    expect(getMarkedStage()).toBe(text.cloudLoss.stages.databaseRestore);
    expect(finishedFlights).toHaveLength(2);
  });

  it('loses the other cloud on the next pass on the same drawing, keeping the copies', async () => {
    renderStep('CLOUD_LOSS');
    await advance(0);
    const scene = getScene().firstElementChild!;
    const countCopies = (color: string) =>
      [...scene.querySelectorAll('rect')].filter((copy) => copy.style.fill === color).length;
    const getAll = (selector: string, label?: string) =>
      [...scene.querySelectorAll(selector)].filter(
        (element) => label === undefined || element.textContent === label,
      );

    expect(countCopies('var(--app-database-backup)')).toBe(8);

    await advance(29_000);

    expect(getScene().firstElementChild).toBe(scene);
    expect(getMarkedStage()).toBe(getStageNames()[0]);
    expect(getStageNames()[1]).toBe('Cloud #2 goes down with its servers');
    expect(getStageNames()[2]).toBe('You start a new server in cloud #1');
    expect(countCopies('var(--app-database-backup)')).toBe(10);
    expect(countCopies('var(--app-databasus-backup)')).toBe(10);

    const [firstServer, secondServer] = getAll('image');
    const [firstDatabase, secondDatabase] = getAll('text', 'PostgreSQL');
    const [firstStorageLabel] = getAll('text', text.legend.databaseBackups);

    expect(getAll('line').every((line) => getShownOpacity(line) === 0)).toBe(true);
    expect(getShownOpacity(firstStorageLabel)).toBe(1);
    expect(getShownOpacity(firstServer)).toBe(0);
    expect(getShownOpacity(firstDatabase)).toBe(0);
    expect(getShownOpacity(secondServer)).toBe(1);
    expect(getShownOpacity(secondDatabase)).toBe(1);
    expect(scene.textContent).not.toContain(text.scene.cloudLost);

    await advance(3_500);

    expect(getMarkedStage()).toBe('Cloud #2 goes down with its servers');
    const [firstCloud, secondCloud] = [...scene.children].filter(
      (cloud) => cloud.querySelector('line') !== null,
    );
    const isCrossedOut = (cloud: Element) =>
      [...cloud.querySelectorAll('line')].every((line) => getShownOpacity(line) === 1) &&
      cloud.textContent!.includes(text.scene.cloudLost);

    expect(isCrossedOut(secondCloud)).toBe(true);
    expect(isCrossedOut(firstCloud)).toBe(false);
    expect(firstCloud.textContent).not.toContain(text.scene.cloudLost);

    await advance(12_000);

    expect(getMarkedStage()).toBe(text.cloudLoss.stages.databaseRestore);
    expect(getShownOpacity(firstCloud.querySelector('image')!)).toBe(1);
    expect(getShownOpacity(secondCloud.querySelector('image')!)).toBeLessThan(1);
  });

  it('marks every stage of the cloud loss before the action unlocks', async () => {
    renderStep('CLOUD_LOSS');
    const markedStages: string[] = [];
    await advance(0);
    const startingScene = getScene().innerHTML;
    const firstPassStages = getStageNames();

    await advance(7_400);

    expect(getMarkedStage()).toBeUndefined();
    expect(getScene().innerHTML).toBe(startingScene);

    for (let elapsed = 7_400; elapsed < 29_000; elapsed += 100) {
      await advance(100);
      const markedStage = getMarkedStage();
      if (markedStage && markedStages[markedStages.length - 1] !== markedStage)
        markedStages.push(markedStage);
    }

    expect(markedStages.slice(0, 5)).toEqual(firstPassStages);
  });
});
