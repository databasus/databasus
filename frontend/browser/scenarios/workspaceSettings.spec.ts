import AxeBuilder from '@axe-core/playwright';
import { expect } from '@playwright/test';

import { DICTIONARIES } from '../../src/shared/i18n/dictionaries';
import { accountFixtures } from '../accountFixtures';
import { applicationFixtures, workspace } from '../applicationFixtures';
import { assertAccountReflow } from '../assertAccountReflow';
import { assertEnlargedTextReflow } from '../assertEnlargedTextReflow';
import { test } from '../browserTest';
import { enlargeText } from '../enlargeText';
import { apiResponse } from '../HttpFixture';
import { openAccount } from '../openAccount';
import { openWorkspaceScreen } from '../openWorkspaceScreen';
import { visualContexts } from '../visualContexts';

const liveInvitation = {
  id: 'invitation-id',
  workspaceId: workspace.id,
  role: 'WORKSPACE_VIEWER' as const,
  temporaryName: 'Guest',
  createdAt: '2026-12-05T10:00:00Z',
  expiresAt: '2026-12-08T10:00:00Z',
};

test.describe('Workspace recovery', () => {
  test.use({
    httpFixtures: [
      [
        ...applicationFixtures(),
        {
          method: 'GET',
          path: '/workspaces/{workspaceId}',
          status: 500,
          body: {
            type: 'urn:databasus:problem:internal',
            title: 'Internal',
            detail: 'Internal',
            status: 500,
            code: 'internal',
          },
        },
        apiResponse({
          method: 'get',
          path: '/workspace-members',
          status: 200,
          body: { items: [] },
        }),
        apiResponse({
          method: 'get',
          path: '/workspace-invitations',
          status: 200,
          body: { items: [] },
        }),
        apiResponse({ method: 'get', path: '/audit-events', status: 200, body: { items: [] } }),
      ],
      { scope: 'test' },
    ],
  });

  test('preserves the name draft when failed workspace settings recover at narrow width', async ({
    page,
    httpFixtures,
  }) => {
    await openAccount({ page });
    await openWorkspaceScreen({ page, locale: 'en', tab: 'workspaceSettings' });
    const retry = page.getByRole('button', { name: 'Retry', exact: true });

    await expect(retry).toBeVisible();

    const fixture = httpFixtures.find((fixture) => fixture.path === '/workspaces/{workspaceId}')!;
    fixture.status = 200;
    fixture.body = workspace;

    await retry.click();

    const name = page.getByRole('textbox', { name: 'Workspace name', exact: true });
    await name.fill('Retained workspace draft');

    await page.setViewportSize({ width: 320, height: 1000 });
    const settings = page.getByRole('main');
    await enlargeText(settings);
    await assertEnlargedTextReflow(page);

    await assertAccountReflow(settings);
    await expect(name).toHaveValue('Retained workspace draft');
  });
});

test.describe('Workspace ownership warning', () => {
  test.use({
    httpFixtures: [
      [
        ...applicationFixtures(),
        apiResponse({
          method: 'get',
          path: '/workspaces/{workspaceId}',
          status: 200,
          body: workspace,
        }),
        apiResponse({
          method: 'get',
          path: '/workspace-members',
          status: 200,
          body: {
            items: [
              {
                id: 'member-id',
                workspaceId: workspace.id,
                userId: 'member-user',
                name: 'Member',
                email: 'member@example.com',
                role: 'WORKSPACE_MEMBER',
                createdAt: workspace.createdAt,
              },
            ],
          },
        }),
        apiResponse({
          method: 'get',
          path: '/workspace-invitations',
          status: 200,
          body: { items: [] },
        }),
        apiResponse({ method: 'get', path: '/audit-events', status: 200, body: { items: [] } }),
      ],
      { scope: 'test' },
    ],
  });

  for (const theme of ['light', 'dark']) {
    test(`keeps the ownership warning readable with ${theme} theme`, async ({ page }) => {
      await openAccount({ page, theme });
      await openWorkspaceScreen({ page, locale: 'en', tab: 'workspaceSettings' });
      await page.getByRole('button', { name: /Transfer ownership/ }).click();
      const dialog = page.getByRole('dialog');

      await expect(
        dialog.getByRole('combobox', {
          name: DICTIONARIES.en.workspaces.transferOwnership.newOwner,
        }),
      ).toBeVisible();

      await dialog.evaluate(async (element) => {
        await Promise.allSettled(
          element.getAnimations({ subtree: true }).map((animation) => animation.finished),
        );
      });

      const accessibility = await new AxeBuilder({ page })
        .disableRules(['color-contrast'])
        .include('[role="dialog"]')
        .withTags(['wcag2a', 'wcag2aa'])
        .analyze();

      expect(accessibility.violations).toEqual([]);
    });
  }
});

for (const context of visualContexts) {
  test.describe(`Workspace dialogs ${context.locale} ${context.theme} ${context.width}`, () => {
    test.use({
      httpFixtures: [
        accountFixtures().concat([
          apiResponse({
            method: 'get',
            path: '/workspaces/{workspaceId}',
            status: 200,
            body: workspace,
          }),
          apiResponse({
            method: 'get',
            path: '/workspace-members',
            status: 200,
            body: {
              items: [
                {
                  id: 'colleague-id',
                  workspaceId: workspace.id,
                  userId: 'colleague-user',
                  name: 'Colleague',
                  email: 'colleague@example.com',
                  role: 'WORKSPACE_MEMBER',
                  createdAt: workspace.createdAt,
                },
              ],
            },
          }),
          apiResponse({
            method: 'get',
            path: '/workspace-invitations',
            status: 200,
            body: { items: [liveInvitation] },
          }),
          apiResponse({
            method: 'post',
            path: '/workspace-invitations',
            status: 201,
            body: { ...liveInvitation, id: 'created-invitation-id', token: 'created-token' },
          }),
          apiResponse({
            method: 'post',
            path: '/workspace-members',
            status: 404,
            body: {
              type: 'urn:databasus:problem:user_not_found',
              title: 'User not found',
              detail: 'no user has this email address',
              status: 404,
              code: 'user_not_found',
            },
          }),
        ]),
        { scope: 'test' },
      ],
    });

    test('retains workspace context through member and deletion dialogs', async ({ page }) => {
      const dictionary = DICTIONARIES[context.locale];

      await page.setViewportSize({ width: context.width, height: 1000 });
      await openAccount({ page, ...context });
      await openWorkspaceScreen({ page, locale: context.locale, tab: 'workspaceSettings' });

      await expect(page.getByText('colleague@example.com', { exact: true })).toBeVisible();
      await assertEnlargedTextReflow(page);

      const name = page.getByRole('textbox', { name: dictionary.workspaces.fields.name });

      await name.clear();
      await page
        .getByRole('button', { name: dictionary.workspaces.settings.saveChanges, exact: true })
        .click();

      await expect(name).toHaveAccessibleDescription(dictionary.workspaces.settings.nameRequired);
      await expect(name).toHaveAttribute('aria-invalid', 'true');
      await assertEnlargedTextReflow(page);

      await name.fill(workspace.name);

      await expect(name).not.toHaveAttribute('aria-invalid', 'true');
      await expect(name).not.toHaveAttribute('aria-describedby');

      await page
        .getByRole('button', { name: dictionary.workspaces.members.add.button, exact: true })
        .click();
      const add = page.getByRole('dialog', {
        name: dictionary.workspaces.members.add.title,
        exact: true,
      });

      await add
        .getByRole('button', { name: dictionary.workspaces.members.add.submit, exact: true })
        .click();

      await expect(
        page.getByText(dictionary.workspaces.members.add.emailRequired, { exact: true }),
      ).toBeVisible();
      await assertEnlargedTextReflow(page);

      await add
        .getByRole('combobox', { name: dictionary.workspaces.members.fields.user })
        .fill('newcomer@example.com');
      await add
        .getByRole('button', { name: dictionary.workspaces.members.add.submit, exact: true })
        .click();

      const inviteSuggestion = add.getByRole('button', {
        name: dictionary.workspaces.members.add.inviteInstead.replace(
          /^.*<inviteLink>(.*)<\/inviteLink>.*$/,
          '$1',
        ),
        exact: true,
      });
      await expect(inviteSuggestion).toBeVisible();
      await assertEnlargedTextReflow(page);

      await add
        .getByRole('button', { name: dictionary.common.actions.cancel, exact: true })
        .click();

      await expect(add).toBeHidden();

      await expect(
        page.getByText(dictionary.workspaces.members.invitations.mark, { exact: true }),
      ).toBeVisible();
      await expect(page.getByText(liveInvitation.temporaryName, { exact: true })).toBeVisible();

      await page
        .getByRole('button', { name: dictionary.workspaces.members.add.button, exact: true })
        .click();
      await add.getByText(dictionary.workspaces.members.add.invite, { exact: true }).click();

      await add
        .getByRole('textbox', { name: dictionary.workspaces.members.invitations.dialog.name })
        .fill('Contractor');
      await assertEnlargedTextReflow(page);
      await add
        .getByRole('button', {
          name: dictionary.workspaces.members.invitations.dialog.submit,
          exact: true,
        })
        .click();

      const created = page.getByRole('dialog', {
        name: dictionary.workspaces.members.invitations.created.title,
        exact: true,
      });

      await expect(
        created.getByRole('textbox', {
          name: dictionary.workspaces.members.invitations.created.link,
        }),
      ).toHaveValue(/\/invite#created-token$/);
      await assertEnlargedTextReflow(page);
      await created
        .getByRole('button', { name: dictionary.common.actions.close, exact: true })
        .last()
        .click();

      await expect(created).toBeHidden();

      await page
        .getByRole('button', { name: dictionary.workspaces.transferOwnership.button })
        .click();

      const transfer = page.getByRole('dialog', {
        name: dictionary.workspaces.transferOwnership.title,
        exact: true,
      });

      await expect(
        transfer.getByRole('combobox', { name: dictionary.workspaces.transferOwnership.newOwner }),
      ).toBeVisible();
      await assertEnlargedTextReflow(page);

      await transfer
        .getByRole('button', { name: dictionary.common.actions.cancel, exact: true })
        .focus();
      await page.keyboard.press('Escape');

      await expect(transfer).toBeHidden();

      await page
        .getByRole('button', { name: dictionary.workspaces.members.remove.tooltip, exact: true })
        .click();

      await expect(
        page.getByText(
          dictionary.workspaces.members.remove.question.replace(
            '{{email}}',
            'colleague@example.com',
          ),
          { exact: true },
        ),
      ).toBeVisible();
      await assertEnlargedTextReflow(page);

      await page.keyboard.press('Escape');
      await page
        .getByRole('button', { name: dictionary.workspaces.delete.submit, exact: true })
        .click();

      const deletion = page.getByRole('dialog', {
        name: dictionary.workspaces.delete.confirmation.title,
        exact: true,
      });

      await expect(deletion).toContainText(workspace.name);
      await assertEnlargedTextReflow(page);

      if (context.width === 320) {
        await enlargeText(deletion);
        await assertAccountReflow(deletion);
      }

      await page.keyboard.press('Escape');

      await expect(deletion).toBeHidden();
      await expect(page.getByText('<literal> {{audit}}', { exact: true })).toBeVisible();
      await assertEnlargedTextReflow(page);
    });
  });
}
