// @vitest-environment happy-dom
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { HttpResponse } from 'msw';
import { describe, expect, it, vi } from 'vitest';

import { ApiTokensSection } from '@/pages/profile/ui/ApiTokensSection';
import { activateSession, getSessionSnapshot, invalidateSession } from '@/shared/auth';
import { DICTIONARIES, formatDateTime, useLocale } from '@/shared/i18n';
import { BrowserClipboard } from '@/shared/lib/BrowserClipboard';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';
import { stubClipboardWrite } from '@/shared/lib/test/stubClipboard';
import { getUserClockFormat } from '@/shared/time';

const server = setUpMockApi();
const text = DICTIONARIES.en.users.profile.apiTokens;
const token = { id: 'token-id', name: '<monitor>', createdAt: '2026-10-01T10:00:00Z' };
const issued = { ...token, token: 'one-time-value' };
const posts = () => server.getRequests().filter((request) => request.method === 'POST');
const creationLabel = (instant: string) =>
  text.createdAt.replace(
    '{{date}}',
    formatDateTime(instant, 'en-GB', getUserClockFormat().use12Hours),
  );

function LanguageSwitch() {
  const { setLocale } = useLocale();
  return <button onClick={() => setLocale('ru')}>Switch language</button>;
}

async function openForm() {
  activateSession({ userId: 'owner' });
  server.use(mockApi.get('/api-tokens', 200, { items: [] }));

  renderScreen(
    <>
      <ApiTokensSection />
      <LanguageSwitch />
    </>,
  );

  await screen.findByText(text.empty);
  expect(screen.getByText(text.description)).toBeTruthy();

  fireEvent.click(screen.getByText(text.create));

  const dialog = within(await screen.findByRole('dialog'));
  const submit = dialog.getByText(text.create).closest('button')!;

  expect(submit.disabled).toBe(true);

  fireEvent.change(dialog.getByRole('textbox'), { target: { value: token.name } });

  return submit;
}

describe('ApiTokensSection', () => {
  it('copies the English prompt with the new token when the user chooses the AI option', async () => {
    const submit = await openForm();
    server.use(mockApi.post('/api-tokens', 201, issued));
    const writeToClipboard = vi.fn().mockResolvedValue(undefined);
    stubClipboardWrite(writeToClipboard);

    fireEvent.click(submit);
    fireEvent.click(await screen.findByText(text.copy));

    await screen.findByText(text.copied);
    expect(writeToClipboard).toHaveBeenLastCalledWith(issued.token);

    fireEvent.click(screen.getByText('Switch language'));

    const russian = DICTIONARIES.ru;
    await screen.findByText(russian.users.profile.apiTokens.askYourAgent);
    expect(screen.getByText(russian.users.profile.apiTokens.orCopy)).toBeTruthy();

    const prompt = screen.getByText(/Read .*\/SKILL\.MD/).textContent;

    expect(prompt).toBe(
      `Read ${window.location.origin}/SKILL.MD and follow the instructions to save the API token below for future requests to this Databasus server.\n\nToken: ${issued.token}`,
    );

    const copyPrompt = screen.getByRole('button', { name: russian.common.command.prompt });
    const tokenField = screen.getByDisplayValue(issued.token);

    expect(copyPrompt.compareDocumentPosition(tokenField)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);

    fireEvent.click(copyPrompt);

    await screen.findByText(russian.users.profile.apiTokens.copy);
    expect(writeToClipboard).toHaveBeenLastCalledWith(prompt);

    fireEvent.click(screen.getByRole('button', { name: russian.common.actions.close }));

    expect(screen.queryByText(/Read .*\/SKILL\.MD/)).toBeNull();
  });

  it('keeps the new token visible when the user clicks outside or presses Escape', async () => {
    const submit = await openForm();
    server.use(mockApi.post('/api-tokens', 201, issued));

    fireEvent.click(submit);

    await screen.findByDisplayValue(issued.token);

    fireEvent.click(document.querySelector('.mantine-Modal-overlay')!);

    expect(screen.getByDisplayValue(issued.token)).toBeTruthy();

    fireEvent.keyDown(screen.getByRole('button', { name: text.copy }), { key: 'Escape' });

    expect(screen.getByDisplayValue(issued.token)).toBeTruthy();
    expect(screen.queryByText('Close')).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Close' }));

    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('creates one token when submitted twice and keeps it selectable when copying fails', async () => {
    const submit = await openForm();
    const creation = mockApi.pending('post', '/api-tokens');
    const remaining = { ...token, id: 'other-id', createdAt: '2026-10-02T10:00:00Z' };
    server.use(creation.handler, mockApi.get('/api-tokens', 200, { items: [remaining, token] }));

    fireEvent.click(submit);
    fireEvent.click(submit);

    await waitFor(() => expect(posts()).toHaveLength(1));

    creation.respond(HttpResponse.json(issued, { status: 201 }));

    await screen.findByDisplayValue(issued.token);
    expect(document.activeElement).toBe(screen.getByText(text.copy).closest('button'));

    const copy = vi
      .spyOn(BrowserClipboard, 'copyToClipboard')
      .mockRejectedValueOnce(new Error())
      .mockResolvedValue(undefined);

    fireEvent.click(screen.getByText(text.copy));

    await screen.findByText(text.copyFailed);
    expect(screen.getByDisplayValue(issued.token)).toBeTruthy();

    fireEvent.click(screen.getByText(text.copy));

    expect(copy).toHaveBeenCalledWith(issued.token);
    await screen.findByText(text.copied);

    fireEvent.click(screen.getByRole('button', { name: 'Close' }));

    expect(screen.queryByDisplayValue(issued.token)).toBeNull();
    expect(posts()).toHaveLength(1);

    const rows = await screen.findAllByRole('listitem');
    const selectedDate = creationLabel(token.createdAt);

    expect(rows).toHaveLength(2);
    expect(screen.getByText(text.description)).toBeTruthy();
    expect(within(rows[0]).getByText(creationLabel(remaining.createdAt))).toBeTruthy();
    expect(within(rows[1]).getByText(selectedDate)).toBeTruthy();

    server.use(
      mockApi.delete('/api-tokens/{apiTokenId}', 204, undefined),
      mockApi.get('/api-tokens', 200, { items: [remaining] }),
    );

    fireEvent.click(within(rows[1]).getByText('Delete'));

    const confirmation = within(await screen.findByRole('dialog'));

    expect(confirmation.getByText(text.deleteTitle.replace('{{name}}', token.name))).toBeTruthy();
    expect(confirmation.getByText(selectedDate)).toBeTruthy();

    fireEvent.click(await screen.findByText(text.delete));

    await waitFor(() => expect(screen.getAllByRole('listitem')).toHaveLength(1));
    expect(screen.getByRole('listitem').querySelector('time')?.dateTime).toBe(remaining.createdAt);
    expect(
      server
        .getRequests()
        .some(
          (request) => request.method === 'DELETE' && request.url.endsWith('/api-tokens/token-id'),
        ),
    ).toBe(true);
  });

  it.each(['network', 502] as const)(
    'refreshes when creation is uncertain (%s) and keeps the draft on language change',
    async (failure) => {
      const submit = await openForm();
      server.use(
        failure === 'network'
          ? mockApi.network('post', '/api-tokens')
          : mockApi.post('/api-tokens', failure, buildProblem('internal', failure)),
        mockApi.get('/api-tokens', 200, { items: [token] }),
      );

      fireEvent.click(submit);

      await screen.findByText(text.unknown);
      await screen.findByText(token.name);

      fireEvent.click(screen.getByText('Switch language'));

      await screen.findByText(DICTIONARIES.ru.users.profile.apiTokens.unknown);
      expect(screen.getByDisplayValue(token.name)).toBeTruthy();
      expect(posts()).toHaveLength(1);
    },
  );

  it('prevents copying and closes the result when another tab changes accounts', async () => {
    const submit = await openForm();
    server.use(mockApi.post('/api-tokens', 201, issued));

    const copy = vi.spyOn(BrowserClipboard, 'copyToClipboard').mockResolvedValue(undefined);
    copy.mockClear();

    fireEvent.click(submit);

    await screen.findByDisplayValue(issued.token);

    localStorage.setItem('databasus_user_id', 'next');

    fireEvent.click(screen.getByRole('button', { name: DICTIONARIES.en.common.command.prompt }));
    fireEvent.click(screen.getByText(text.copy));

    expect(copy).not.toHaveBeenCalled();

    fireEvent(
      window,
      new StorageEvent('storage', {
        key: 'databasus_user_id',
        storageArea: localStorage,
        oldValue: 'owner',
        newValue: 'next',
      }),
    );

    await waitFor(() => expect(screen.queryByDisplayValue(issued.token)).toBeNull());
  });

  it('closes the result when a queued sign-out arrives after the same owner signs back in', async () => {
    const submit = await openForm();
    server.use(mockApi.post('/api-tokens', 201, issued));

    fireEvent.click(submit);

    await screen.findByDisplayValue(issued.token);

    const storage = { key: 'databasus_user_id', storageArea: localStorage };
    localStorage.removeItem(storage.key);
    localStorage.setItem(storage.key, 'owner');

    fireEvent(
      window,
      new StorageEvent('storage', { ...storage, oldValue: 'owner', newValue: null }),
    );
    fireEvent(
      window,
      new StorageEvent('storage', { ...storage, oldValue: null, newValue: 'owner' }),
    );

    await waitFor(() => expect(screen.queryByDisplayValue(issued.token)).toBeNull());
    expect(getSessionSnapshot().userId).toBe('owner');
  });

  it('ignores a creation response after sign-out', async () => {
    const submit = await openForm();
    const creation = mockApi.pending('post', '/api-tokens');
    server.use(creation.handler);

    fireEvent.click(submit);

    await waitFor(() => expect(posts()).toHaveLength(1));

    await act(async () => {
      invalidateSession();
      activateSession({ userId: 'next' });

      const received = new Promise<void>((resolve) =>
        server.events.on('response:mocked', () => resolve()),
      );

      creation.respond(HttpResponse.json(issued, { status: 201 }));
      await received;
    });

    expect(screen.queryByDisplayValue(issued.token)).toBeNull();
  });

  it('reloads the list after a failed request', async () => {
    activateSession({ userId: 'owner' });
    server.use(mockApi.get('/api-tokens', 500, buildProblem('internal', 500)));

    renderScreen(<ApiTokensSection />);

    const retry = await screen.findByText('Retry');

    server.use(mockApi.get('/api-tokens', 200, { items: [] }));

    fireEvent.click(retry);

    await screen.findByText(text.empty);
  });
});
