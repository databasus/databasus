import { expect } from '@playwright/test';

import { DICTIONARIES } from '../../src/shared/i18n/dictionaries';
import { accountFixtures } from '../accountFixtures';
import { assertAccountReflow } from '../assertAccountReflow';
import { assertEnlargedTextReflow } from '../assertEnlargedTextReflow';
import { assertScreenshot } from '../assertScreenshot';
import { assertSelectedNavigationEntry } from '../assertSelectedNavigationEntry';
import { assertThemeTextColor } from '../assertThemeTextColor';
import { test } from '../browserTest';
import { enlargeText } from '../enlargeText';
import { apiResponse } from '../HttpFixture';
import { openAccount } from '../openAccount';
import { openAccountTab } from '../openAccountTab';

test.use({ httpFixtures: [accountFixtures(), { scope: 'test' }] });

for (const usedPercent of [50, 90, 95, 96]) {
  test.describe(`disk usage at ${usedPercent} percent`, () => {
    const totalSpaceBytes = 100 * 1024 ** 3;
    const usedSpaceBytes = usedPercent * 1024 ** 3;
    const diskSummary = `${usedPercent.toFixed(1)} of 100.0 GB used (${usedPercent.toFixed(1)}%)`;
    const colorRole = usedPercent > 95 ? '--app-danger' : '--app-muted';
    test.use({
      httpFixtures: [
        accountFixtures().map((fixture) =>
          fixture.method === 'GET' && fixture.path === '/system/disk-usages'
            ? apiResponse({
                method: 'get',
                path: '/system/disk-usages',
                status: 200,
                body: {
                  usedSpaceBytes,
                  totalSpaceBytes,
                  freeSpaceBytes: totalSpaceBytes - usedSpaceBytes,
                },
              })
            : fixture,
        ),
        { scope: 'test' },
      ],
    });

    if (usedPercent === 90 || usedPercent === 96) {
      test('preserves warning color and header reflow when the theme changes with enlarged text', async ({
        page,
      }) => {
        await page.setViewportSize({ width: 769, height: 900 });
        await openAccount({ page });
        const header = page.getByRole('banner');
        const summary = header.getByText(diskSummary, { exact: true });
        await expect(summary).toBeVisible();
        await assertThemeTextColor({ text: summary, role: colorRole });

        await summary.hover();
        await expect(page.getByRole('tooltip')).toHaveText(DICTIONARIES.en.app.diskUsage.hint);
        await page.mouse.move(0, 0);
        await expect(page.getByRole('tooltip')).not.toBeVisible();

        await enlargeText(page.locator('body'));
        await assertEnlargedTextReflow(page);

        await assertAccountReflow(header);
        await expect(summary).toBeInViewport();

        const lightColor = await summary.evaluate((element) => getComputedStyle(element).color);
        await header
          .getByRole('button', {
            name: DICTIONARIES.en.app.theme.title.replace(
              '{{theme}}',
              DICTIONARIES.en.app.theme.light,
            ),
            exact: true,
          })
          .click();
        await page
          .getByRole('menuitemradio', { name: DICTIONARIES.en.app.theme.dark, exact: true })
          .click();

        await expect(page.locator('html')).toHaveClass(/dark/);
        await assertThemeTextColor({ text: summary, role: colorRole });
        await expect(summary).not.toHaveCSS('color', lightColor);
        await expect(summary).toHaveText(diskSummary);
        await assertEnlargedTextReflow(page);

        await assertAccountReflow(header);
        await expect(summary).toBeInViewport();
      });
    }

    if (usedPercent !== 90) {
      for (const theme of ['light', 'dark']) {
        test(`keeps mobile disk information available in the ${theme} theme`, async ({ page }) => {
          await page.setViewportSize({ width: 320, height: 900 });
          await openAccount({ page, theme });
          await page
            .getByRole('button', { name: DICTIONARIES.en.app.navigation.menu, exact: true })
            .click();

          const sidebar = page.getByRole('dialog');
          const summary = sidebar.getByText(diskSummary, { exact: true });
          await expect(summary).toBeVisible();
          await assertThemeTextColor({ text: summary, role: colorRole });
          await expect(
            page.getByRole('banner').getByText(diskSummary, { exact: true }),
          ).toHaveCount(0);
        });
      }
    }
  });
}

test('keeps desktop header actions reachable when the entire shell uses 200% text just above the mobile breakpoint', async ({
  page,
}) => {
  await page.setViewportSize({ width: 769, height: 900 });
  await openAccount({ page, locale: 'ru', theme: 'dark' });
  await openAccountTab({ page, locale: 'ru', tab: 'profile' });

  const dictionary = DICTIONARIES.ru;
  const name = page.getByRole('textbox', { name: dictionary.users.fields.name, exact: true });
  await name.fill('Retained desktop shell draft');
  await enlargeText(page.locator('body'));
  await assertEnlargedTextReflow(page);

  await assertAccountReflow(page.locator('body'));

  const header = page.getByRole('banner');
  for (const action of [
    header.getByRole('link', { name: dictionary.app.navigation.connectAi, exact: true }),
    header.getByRole('link', { name: dictionary.app.navigation.docs, exact: true }),
    header.getByRole('button', { name: dictionary.app.navigation.community, exact: true }),
    header.getByRole('link', { name: dictionary.app.starButton.ariaLabel, exact: true }),
    header.getByRole('button', {
      name: dictionary.app.languageControl.title.replace(
        '{{language}}',
        dictionary.language.nativeName,
      ),
      exact: true,
    }),
  ]) {
    await expect(action).toBeInViewport();
    await action.focus();
    await expect(action).toBeFocused();
  }

  await expect(name).toHaveValue('Retained desktop shell draft');
});

test('keeps workspace creation and navigation reachable when the entire shell uses 200% text at 320px', async ({
  page,
}) => {
  await page.setViewportSize({ width: 320, height: 900 });
  await openAccount({ page, locale: 'ru', theme: 'dark' });
  await openAccountTab({ page, locale: 'ru', tab: 'profile' });

  const dictionary = DICTIONARIES.ru;
  const name = page.getByRole('textbox', { name: dictionary.users.fields.name, exact: true });
  await name.fill('Retained shell draft');
  const shell = page.locator('body');
  await enlargeText(shell);
  await assertEnlargedTextReflow(page);

  await assertAccountReflow(shell);

  const workspaceSelector = page.getByRole('combobox', {
    name: dictionary.app.workspaceSelection.selected,
  });
  await workspaceSelector.focus();
  await workspaceSelector.press('ArrowDown');
  await workspaceSelector.press('Tab');

  const create = page.getByRole('button', {
    name: dictionary.app.workspaceSelection.createNew,
    exact: true,
  });
  await create.scrollIntoViewIfNeeded();
  await expect(create).toBeInViewport();
  await expect(create).toBeFocused();
  await create.press('Enter');

  const creation = page.getByRole('dialog', {
    name: dictionary.workspaces.create.title,
    exact: true,
  });
  await expect(creation).toBeVisible();
  await enlargeText(creation);
  await assertAccountReflow(creation);
  await expect
    .poll(() => creation.evaluate((dialog) => dialog.contains(document.activeElement)))
    .toBe(true);
  await assertEnlargedTextReflow(page);

  await page.keyboard.press('Escape');
  await expect(creation).not.toBeVisible();
  await expect(workspaceSelector).toBeFocused();

  const menu = page.getByRole('button', { name: dictionary.app.navigation.menu, exact: true });
  await menu.focus();
  await menu.press('Enter');
  const sidebar = page.getByRole('dialog');
  await expect(sidebar).toBeVisible();
  await enlargeText(sidebar);

  await assertAccountReflow(sidebar);
  await expect(name).toHaveValue('Retained shell draft');
});

test('keeps navigation reachable when the viewport crosses the 768px boundary', async ({
  page,
}) => {
  await page.setViewportSize({ width: 768, height: 900 });
  await openAccount({ page });

  const dictionary = DICTIONARIES.en;
  const menu = page.getByRole('button', { name: dictionary.app.navigation.menu, exact: true });
  await expect(menu).toBeVisible();
  await openAccountTab({ page, locale: 'en', tab: 'profile' });
  const name = page.getByRole('textbox', { name: dictionary.users.fields.name, exact: true });
  await name.fill('Retained boundary draft');

  await page.setViewportSize({ width: 769, height: 900 });
  await expect(menu).not.toBeVisible();
  await expect(
    page.getByRole('link', { name: dictionary.app.navigation.users, exact: true }),
  ).toBeVisible();
  await expect(name).toHaveValue('Retained boundary draft');

  await page.setViewportSize({ width: 768, height: 900 });
  await expect(menu).toBeVisible();
  await openAccountTab({ page, locale: 'en', tab: 'users' });
  await expect(
    page.getByRole('heading', { name: dictionary.users.list.title, exact: true }),
  ).toBeVisible();
});

for (const theme of ['light', 'dark']) {
  test(`shows the selected section on the sidebar in the ${theme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 769, height: 900 });
    await openAccount({ page, theme });

    const navigation = DICTIONARIES.en.app.navigation;
    const profile = page.getByRole('link', { name: navigation.profile, exact: true });
    const users = page.getByRole('link', { name: navigation.users, exact: true });

    await profile.click();
    await page.mouse.move(0, 0);
    await assertSelectedNavigationEntry({ entry: profile, iconName: 'profile' });
    await expect(page.locator('[aria-current="page"]')).toHaveCount(1);

    await users.click();
    await page.mouse.move(0, 0);
    await assertSelectedNavigationEntry({ entry: users, iconName: 'user-card' });
    await expect(profile).not.toHaveAttribute('aria-current');
    await expect(page.locator('[aria-current="page"]')).toHaveCount(1);
    await assertScreenshot(page, `application-shell-${theme}.png`);
  });

  test(`shows the selected section in the narrow menu in the ${theme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 900 });
    await openAccount({ page, theme });

    const navigation = DICTIONARIES.en.app.navigation;
    const menu = page.getByRole('button', { name: navigation.menu, exact: true });
    const profile = page.getByRole('link', { name: navigation.profile, exact: true });
    const users = page.getByRole('link', { name: navigation.users, exact: true });

    await openAccountTab({ page, locale: 'en', tab: 'profile' });
    await menu.click();
    await page.mouse.move(0, 0);
    await assertSelectedNavigationEntry({
      entry: profile,
      iconName: 'profile',
      label: profile.getByText(navigation.profile, { exact: true }),
    });
    await expect(page.locator('[aria-current="page"]')).toHaveCount(1);

    await users.click();
    await expect(menu).toBeFocused();
    await menu.click();
    await page.mouse.move(0, 0);
    await assertSelectedNavigationEntry({
      entry: users,
      iconName: 'user-card',
      label: users.getByText(navigation.users, { exact: true }),
    });
    await expect(profile).not.toHaveAttribute('aria-current');
    await expect(page.locator('[aria-current="page"]')).toHaveCount(1);
  });
}

test('retains the profile draft and sidebar when language is selected with the keyboard at 320px', async ({
  page,
}) => {
  await page.setViewportSize({ width: 320, height: 900 });
  await openAccount({ page });
  await openAccountTab({ page, locale: 'en', tab: 'profile' });
  await page.getByRole('textbox', { name: 'Name', exact: true }).fill('Retained narrow draft');

  const menu = page.getByRole('button', { name: DICTIONARIES.en.app.navigation.menu, exact: true });
  await menu.click();
  const sidebar = page.getByRole('dialog');
  await sidebar.getByRole('button', { name: /Language:/ }).focus();
  await page.keyboard.press('ArrowDown');
  await expect
    .poll(() => page.getByRole('menu').evaluate((menu) => menu.contains(document.activeElement)))
    .toBe(true);

  await page.keyboard.press('Home');
  await page.keyboard.press('ArrowDown');
  await expect(
    page.getByRole('menuitemradio', { name: DICTIONARIES.ru.language.nativeName, exact: true }),
  ).toBeFocused();
  await page.keyboard.press('Enter');
  const language = sidebar.getByRole('button', {
    name: DICTIONARIES.ru.app.languageControl.title.replace(
      '{{language}}',
      DICTIONARIES.ru.language.nativeName,
    ),
    exact: true,
  });

  await expect(sidebar).toBeVisible();
  await expect(
    sidebar.getByRole('link', { name: DICTIONARIES.ru.app.navigation.profile, exact: true }),
  ).toBeVisible();
  await expect(language).toBeFocused();
  await language.press('ArrowDown');
  await expect
    .poll(() => page.getByRole('menu').evaluate((menu) => menu.contains(document.activeElement)))
    .toBe(true);
  await assertEnlargedTextReflow(page);

  await page.keyboard.press('Escape');
  await expect(sidebar).toBeVisible();
  await expect(language).toBeFocused();
  await language.press('Escape');
  await expect(sidebar).not.toBeVisible();

  await expect(
    page.getByRole('button', { name: DICTIONARIES.ru.app.navigation.menu, exact: true }),
  ).toBeFocused();
  await expect(
    page.getByRole('textbox', { name: DICTIONARIES.ru.users.fields.name, exact: true }),
  ).toHaveValue('Retained narrow draft');
});

test.describe('installation label', () => {
  const installationType = 'desktop-x64-windows';
  const fixtures = accountFixtures();
  fixtures.push(
    apiResponse({
      method: 'get',
      path: '/system/version',
      status: 200,
      body: { version: '1.0.0' },
    }),
  );
  const settings = fixtures.find((fixture) => fixture.path === '/instance-settings')!;
  settings.body = { ...(settings.body as object), installationType };
  fixtures.find((fixture) => fixture.path.endsWith('/releases/latest'))!.body = {
    tag_name: 'v2.0.0',
  };

  test.use({ httpFixtures: [fixtures, { scope: 'test' }] });

  test('fits a long installation label below the version inside the update button', async ({
    page,
  }) => {
    await page.addInitScript(() => {
      const release = { version: '2.0.0', status: 'ready' };

      Object.assign(window, {
        watchDesktopUpdate(listener: (update: typeof release) => void) {
          listener(release);
          return () => {};
        },
      });
    });

    await page.route('/', (route) => route.fulfill({ path: 'dist/release/index.html' }));
    await page.route('**/logo.svg', (route) => route.continue());

    let releaseSettings!: () => void;
    const pendingSettings = new Promise<void>((resolve) => {
      releaseSettings = resolve;
    });
    await page.route('**/api/v1/instance-settings', async (route) => {
      await pendingSettings;
      await route.fallback();
    });

    await openAccount({ page, theme: 'light' });

    const version = page.getByText('v1.0.0', { exact: true });
    const label = page.getByLabel(installationType, { exact: true });
    const trigger = page.getByRole('button', {
      name: DICTIONARIES.en.app.navigation.newVersionAvailable,
    });
    const dot = trigger.locator('[aria-hidden="true"]');
    const measureVersionAndUpdateLayout = async () => ({
      version: await version.boundingBox(),
      font: await version.evaluate((element) => getComputedStyle(element).fontSize),
      dotWidth: (await dot.boundingBox())!.width,
    });

    await expect(trigger).toBeVisible();
    await expect(trigger).toHaveAccessibleName(
      `v1.0.0 ${DICTIONARIES.en.app.navigation.newVersionAvailable}`,
    );

    const layoutBeforeSettings = await measureVersionAndUpdateLayout();
    const heading = page.getByRole('heading', {
      name: DICTIONARIES.en.app.navigation.newVersionAvailable,
    });

    await expect(trigger).toBeDisabled();

    await trigger.click({ force: true });

    await expect(heading).toBeHidden();

    releaseSettings();

    await expect(label).toBeVisible();
    await expect(trigger).toBeEnabled();
    expect(await measureVersionAndUpdateLayout()).toEqual(layoutBeforeSettings);

    await trigger.click();

    const install = page.getByRole('button', { name: DICTIONARIES.en.app.update.install });

    await install.hover();
    await page.mouse.down();

    const hasOverflow = await install.evaluate((button) => {
      for (let box = button.parentElement; box; box = box.parentElement) {
        if (getComputedStyle(box).overflowY === 'auto')
          return box.scrollHeight > box.clientHeight || box.scrollWidth > box.clientWidth;
      }
      return false;
    });

    await page.mouse.up();

    expect(hasOverflow).toBe(false);

    await page.keyboard.press('Escape');

    for (const width of [1280, 768]) {
      await page.setViewportSize({ width, height: 900 });

      for (const item of [version, label, trigger]) await expect(item).toBeInViewport();

      const number = (await version.boundingBox())!;
      const bounds = (await label.boundingBox())!;
      const update = (await dot.boundingBox())!;
      const navigation =
        width === 768
          ? page.getByRole('button', { name: DICTIONARIES.en.app.navigation.menu, exact: true })
          : page.getByRole('link', { name: DICTIONARIES.en.app.navigation.profile, exact: true });

      const menu = (await navigation.boundingBox())!;
      const content = (await page.getByRole('main').first().boundingBox())!;

      expect(number.y).toBeGreaterThanOrEqual(menu.y + menu.height);

      if (width === 768) expect(number.y).toBeGreaterThanOrEqual(content.y + content.height);
      else expect(bounds.x + bounds.width).toBeLessThanOrEqual(content.x);

      expect(await label.innerText()).toBe('desktop\nwindows\nx64');
      expect(await label.evaluate((element) => getComputedStyle(element).fontSize)).toBe(
        layoutBeforeSettings.font,
      );
      expect(await label.evaluate((element) => element.scrollWidth <= element.clientWidth)).toBe(
        true,
      );
      expect(bounds.x).toBe(number.x);
      expect(update.x).toBeGreaterThan(bounds.x);
      expect(bounds.x + bounds.width).toBeLessThanOrEqual(width);
      expect(bounds.y).toBeGreaterThanOrEqual(number.y + number.height);
      expect(update.y).toBeGreaterThanOrEqual(bounds.y + (bounds.height * 2) / 3);
    }

    await page.setViewportSize({ width: 320, height: 900 });

    for (const item of [version, label, trigger]) await expect(item).toBeHidden();
  });

  test('keeps server instructions reachable by pointer and keyboard', async ({ page }) => {
    await page.route('/', (route) => route.fulfill({ path: 'dist/release/index.html' }));
    await page.route('**/logo.svg', (route) => route.continue());
    await page.route('**/api/v1/instance-settings', (route) =>
      route.fulfill({
        json: { ...(settings.body as object), installationType: 'server-x64-docker' },
      }),
    );

    await page.setViewportSize({ width: 768, height: 900 });
    await openAccount({ page, theme: 'light', locale: 'fr' });

    await expect(page.getByLabel('server-x64-docker')).toBeVisible();
    expect(await page.getByLabel('server-x64-docker').innerText()).toBe('server\ndocker\nx64');

    const trigger = page.getByRole('button', {
      name: DICTIONARIES.fr.app.navigation.newVersionAvailable,
    });
    const copy = page.getByRole('button', { name: 'Copier Docker', exact: true });

    await page.getByText('v1.0.0', { exact: true }).hover();

    await expect(copy).toBeInViewport();

    const bounds = (await copy.boundingBox())!;

    await page.mouse.move(bounds.x + bounds.width / 2, bounds.y + bounds.height / 2, { steps: 24 });

    await expect(copy).toBeVisible();
    await expect(copy).toBeEnabled();

    await page.mouse.move(750, 20);

    await expect(copy).toBeHidden();

    await page.getByLabel('server-x64-docker').hover();

    await expect(
      page.getByRole('heading', { name: DICTIONARIES.fr.app.navigation.newVersionAvailable }),
    ).toBeVisible();

    await page.mouse.move(750, 20);

    await expect(copy).toBeHidden();

    await trigger.focus();

    for (const key of ['Enter', 'Space']) {
      await expect(copy).toBeInViewport();

      await page.keyboard.press('Tab');

      await expect(copy).toBeFocused();

      await page.keyboard.press('Escape');

      await expect(trigger).toBeFocused();
      await expect(copy).toBeHidden();

      await trigger.press(key);
    }

    await expect(copy).toBeVisible();
  });
});
