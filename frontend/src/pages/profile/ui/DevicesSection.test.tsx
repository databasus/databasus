// @vitest-environment happy-dom
import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { SESSION_DEVICE_LABEL_KEYS, type SessionDevice } from '@/entities/users';
import { DevicesSection } from '@/pages/profile/ui/DevicesSection';
import { activateSession, getSessionSnapshot } from '@/shared/auth';
import { DICTIONARIES, type Locale } from '@/shared/i18n';
import { buildProblem, mockApi, setUpMockApi } from '@/shared/lib/test/mockApi';
import { renderScreen } from '@/shared/lib/test/renderScreen';

const mockServer = setUpMockApi();
const devicesText = DICTIONARIES.en.users.profile.devices;

const buildSession = (changes: {
  id: string;
  device: SessionDevice;
  lastUsedAt?: string;
  isCurrent?: boolean;
}) => ({
  createdAt: '2026-11-12T09:30:00Z',
  lastUsedAt: new Date().toISOString(),
  isCurrent: false,
  ...changes,
});

const openDevices = (sessions: ReturnType<typeof buildSession>[], locale?: Locale) => {
  activateSession({ userId: 'owner-id' });
  mockServer.use(mockApi.get('/sessions', 200, { items: sessions }));

  return renderScreen(<DevicesSection />, { locale });
};

const getRequestsTo = (method: string, path: string) =>
  mockServer
    .getRequests()
    .filter((request) => request.method === method && new URL(request.url).pathname === path);

describe('DevicesSection', () => {
  it('lists this device as active now and another device with its last activity', async () => {
    openDevices([
      buildSession({ id: 'current', device: 'MACOS', isCurrent: true }),
      buildSession({
        id: 'phone',
        device: 'IPHONE',
        lastUsedAt: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
      }),
    ]);

    const [currentDevice, phone] = await screen.findAllByRole('listitem');

    expect(within(currentDevice).getByText('macOS')).toBeTruthy();
    expect(within(currentDevice).getByText(devicesText.thisDevice)).toBeTruthy();
    expect(within(currentDevice).getByText(devicesText.activeNow)).toBeTruthy();
    expect(within(phone).getByText('iPhone')).toBeTruthy();
    expect(within(phone).queryByText(devicesText.thisDevice)).toBeNull();
    expect(within(phone).getByText('Active 2 hours ago')).toBeTruthy();
    expect(within(phone).getByText('Signed in on 12 Nov 2026')).toBeTruthy();
  });

  it.each([
    ['IPHONE', 'iPhone'],
    ['IPAD', 'iPad'],
    ['ANDROID', 'Android'],
    ['WINDOWS', 'Windows'],
    ['MACOS', 'macOS'],
    ['LINUX', 'Linux'],
    ['OTHER', 'Other device'],
  ] as const)('labels a %s session as %s', async (device, label) => {
    openDevices([buildSession({ id: 'listed', device })]);

    expect(await screen.findByText(label)).toBeTruthy();
  });

  it.each(Object.keys(DICTIONARIES) as Locale[])(
    'labels every kind of device in %s',
    async (locale) => {
      const devices = Object.keys(SESSION_DEVICE_LABEL_KEYS) as SessionDevice[];
      openDevices(
        devices.map((device) => buildSession({ id: device, device })),
        locale,
      );

      const listedDevices = await screen.findAllByRole('listitem');
      const kindText = DICTIONARIES[locale].users.profile.devices.kind;

      expect(listedDevices.map((listedDevice) => listedDevice.firstChild?.textContent)).toEqual([
        kindText.iphone,
        kindText.ipad,
        kindText.android,
        kindText.windows,
        kindText.macos,
        kindText.linux,
        kindText.other,
      ]);
    },
  );

  it('lists one computer signed in twice as two entries', async () => {
    openDevices([
      buildSession({ id: 'first-browser', device: 'WINDOWS', isCurrent: true }),
      buildSession({ id: 'second-browser', device: 'WINDOWS' }),
    ]);

    expect(await screen.findAllByText('Windows')).toHaveLength(2);
    expect(screen.getAllByRole('listitem')).toHaveLength(2);
  });

  it('offers a retry when the devices cannot be loaded', async () => {
    activateSession({ userId: 'owner-id' });
    mockServer.use(mockApi.get('/sessions', 500, buildProblem('internal', 500)));
    const view = renderScreen(<DevicesSection />);

    const retry = await screen.findByRole('button', { name: 'Retry' });
    mockServer.use(
      mockApi.get('/sessions', 200, {
        items: [buildSession({ id: 'current', device: 'LINUX', isCurrent: true })],
      }),
    );
    await view.user.click(retry);

    expect(await screen.findByText('Linux')).toBeTruthy();
  });

  it.each([
    { name: 'the server ends the session', answer: 'ended' },
    { name: 'the server refuses the sign-out', answer: 'refused' },
    { name: 'the server cannot be reached', answer: 'unreachable' },
  ] as const)('signs out on this device when $name', async ({ answer }) => {
    const view = openDevices([buildSession({ id: 'current', device: 'MACOS', isCurrent: true })]);
    mockServer.use(
      answer === 'ended'
        ? mockApi.post('/sign-outs', 204, undefined)
        : answer === 'refused'
          ? mockApi.post('/sign-outs', 500, buildProblem('internal', 500))
          : mockApi.network('post', '/sign-outs'),
    );
    await screen.findByText('macOS');

    await view.user.click(screen.getByRole('button', { name: 'Sign out' }));

    await waitFor(() => expect(getSessionSnapshot().userId).toBeUndefined());
    expect(getRequestsTo('POST', '/api/v1/sign-outs')).toHaveLength(1);
  });

  it('signs out on every device after the confirmation', async () => {
    const view = openDevices([buildSession({ id: 'current', device: 'MACOS', isCurrent: true })]);
    mockServer.use(mockApi.delete('/sessions', 204, undefined));
    await screen.findByText('macOS');

    await view.user.click(screen.getByRole('button', { name: devicesText.signOutEverywhere }));
    const dialog = await screen.findByRole('dialog', { name: devicesText.signOutEverywhereTitle });
    expect(within(dialog).getByText(devicesText.signOutEverywhereDescription)).toBeTruthy();
    await view.user.click(
      within(dialog).getByRole('button', { name: devicesText.signOutEverywhere }),
    );

    await waitFor(() => expect(getSessionSnapshot().userId).toBeUndefined());
    expect(getRequestsTo('DELETE', '/api/v1/sessions')).toHaveLength(1);
  });

  it('changes nothing when signing out on every device is cancelled', async () => {
    const view = openDevices([buildSession({ id: 'current', device: 'MACOS', isCurrent: true })]);
    await screen.findByText('macOS');

    await view.user.click(screen.getByRole('button', { name: devicesText.signOutEverywhere }));
    const dialog = await screen.findByRole('dialog', { name: devicesText.signOutEverywhereTitle });
    await view.user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(getSessionSnapshot().userId).toBe('owner-id');
    expect(getRequestsTo('DELETE', '/api/v1/sessions')).toHaveLength(0);
  });

  it('keeps the user signed in and shows the error when signing out on every device fails', async () => {
    const view = openDevices([buildSession({ id: 'current', device: 'MACOS', isCurrent: true })]);
    mockServer.use(mockApi.delete('/sessions', 403, buildProblem('permission_denied', 403)));
    await screen.findByText('macOS');

    await view.user.click(screen.getByRole('button', { name: devicesText.signOutEverywhere }));
    const dialog = await screen.findByRole('dialog', { name: devicesText.signOutEverywhereTitle });
    await view.user.click(
      within(dialog).getByRole('button', { name: devicesText.signOutEverywhere }),
    );

    expect(await within(dialog).findByText(DICTIONARIES.en.errors.permissionDenied)).toBeTruthy();
    expect(getSessionSnapshot().userId).toBe('owner-id');
  });
});
