// @vitest-environment happy-dom
import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { UpdateCard } from '@/app/ui/UpdateCard';
import { DICTIONARIES } from '@/shared/i18n/dictionaries';
import { BrowserClipboard } from '@/shared/lib/BrowserClipboard';
import { renderScreen } from '@/shared/lib/test/renderScreen';

describe('Update card', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  async function openUpdate(installation: string) {
    vi.stubGlobal('isSecureContext', true);

    const { user } = renderScreen(
      <UpdateCard
        installation={installation}
        release={{ version: '2.0.0', status: 'unavailable' }}
      />,
    );

    await user.click(screen.getByRole('button', { name: /^vdev .*New version available$/ }));

    return user;
  }

  it('copies only the selected text when a Docker copy button is clicked', async () => {
    const user = await openUpdate('server-x64-docker');

    for (const [name, command] of Object.entries({
      'Copy Docker': 'docker pull databasus/databasus:latest',
      'Copy Docker Compose': 'docker compose up -d --pull always databasus',
      'Copy prompt': 'AI, please upgrade my Databasus to the latest version.',
    })) {
      await user.click(await screen.findByRole('button', { name }));

      expect(await BrowserClipboard.readFromClipboard()).toBe(command);
    }
  });

  it('reports a clipboard error when copying the Helm command fails after a successful copy', async () => {
    const user = await openUpdate('server-arm64-helm');
    const copy = await screen.findByRole('button', { name: 'Copy Helm' });

    await user.click(copy);

    expect(await screen.findByText(DICTIONARIES.en.common.command.copied)).toBeTruthy();
    expect(await BrowserClipboard.readFromClipboard()).toBe(
      [
        'helm upgrade databasus',
        'oci://ghcr.io/databasus/charts/databasus',
        '-n databasus --version 2.0.0 --reuse-values',
        '--set-string image.tag=v2.0.0',
      ].join(' \\\n  '),
    );
    expect(screen.queryByText('Docker')).toBeNull();

    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValueOnce(new Error());

    await user.click(copy);

    expect(await screen.findByText(DICTIONARIES.en.common.command.failed)).toBeTruthy();
  });

  it('replaces progress with the installer action when the download finishes with the card open', async () => {
    const card = (status: 'downloading' | 'ready' | 'opening' | 'openFailed') => (
      <UpdateCard
        installation="desktop-x64-windows"
        release={{ version: '2.0.0', status, percent: 55 }}
      />
    );

    const { user, rerender } = renderScreen(card('downloading'));

    await user.click(screen.getByRole('button', { name: /New version available/ }));

    expect((await screen.findByRole('progressbar')).getAttribute('aria-valuenow')).toBe('55');

    rerender(card('ready'));

    const getInstallButton = () =>
      screen.getByRole<HTMLButtonElement>('button', { name: 'Update now' });

    expect(screen.queryByRole('progressbar')).toBeNull();
    expect(getInstallButton().disabled).toBe(false);

    rerender(card('opening'));

    expect(getInstallButton().disabled).toBe(true);

    rerender(card('openFailed'));

    expect(screen.queryByRole('button', { name: 'Update now' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Show in folder' })).toBeTruthy();
  });

  it('links to the installers when a desktop profile opens in a browser', async () => {
    await openUpdate('desktop-x64-windows');

    expect(
      (await screen.findByRole('link', { name: DICTIONARIES.en.app.update.manual })).getAttribute(
        'href',
      ),
    ).toBe('https://databasus.com/installation/#desktop-download');
  });
});
