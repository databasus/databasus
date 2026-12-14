import { Alert } from '@mantine/core';
import { useTranslation } from 'react-i18next';

import { useLocale } from '@/shared/i18n';

export function LockFailure({ days, canEdit }: { days: number; canEdit: boolean }) {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();
  return (
    <Alert color="danger" role="alert">
      <p>{t('storages.lock.failed', { days: formatNumber(days) })}</p>
      {canEdit && <p>{t('storages.lock.clearing')}</p>}
      <a
        href="https://github.com/databasus/databasus#s3-object-lock-requirements"
        target="_blank"
        rel="noreferrer"
        className="underline"
      >
        {t('storages.lock.requirements')}
      </a>
    </Alert>
  );
}
