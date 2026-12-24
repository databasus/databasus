import { Anchor, Button, Loader, Progress } from '@mantine/core';
import { useTranslation } from 'react-i18next';

import type { Release } from '@/app/model/useRelease';
import { getWebsitePageUrl, useLocale } from '@/shared/i18n';

export function DesktopUpdate({ release }: { release: Release }) {
  const { t } = useTranslation();
  const { locale, formatNumber } = useLocale();

  if (release.status === 'downloading') {
    const percent = release.percent ?? 0;

    return (
      <>
        <div className="flex items-center gap-2">
          <Loader size="xs" aria-hidden />
          {t('app.update.downloading')} {formatNumber(percent / 100, { style: 'percent' })}
        </div>
        <Progress value={percent} aria-label={t('app.update.downloading')} />
      </>
    );
  }

  if (release.status === 'unavailable')
    return (
      <p>
        {t('app.update.unavailable')}{' '}
        <Anchor
          href={getWebsitePageUrl('desktopDownload', locale)}
          target="_blank"
          rel="noreferrer"
        >
          {t('app.update.manual')}
        </Anchor>
      </p>
    );

  const hasFailed = release.status === 'openFailed';

  return (
    <>
      {hasFailed && <p>{t('app.update.openFailed')}</p>}
      <Button
        fullWidth
        data-update={hasFailed ? 'reveal' : 'install'}
        data-version={release.version}
        loading={release.status === 'opening'}
      >
        {hasFailed ? t('app.update.reveal') : t('app.update.install')}
      </Button>
    </>
  );
}
