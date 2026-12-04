import { useTranslation } from 'react-i18next';

import type { LocalStorageSettings } from '@/entities/storages';

interface Props {
  settings: LocalStorageSettings;
}

export function ShowLocalStorageComponent({ settings }: Props) {
  const { t } = useTranslation();

  if (!settings.subPath) return null;

  return (
    <div className="mb-1 flex min-w-0 flex-wrap items-center gap-y-1 break-words">
      <div className="min-w-27.5 pr-2">{t('storages.fields.subPath')}</div>
      {settings.subPath}
    </div>
  );
}
