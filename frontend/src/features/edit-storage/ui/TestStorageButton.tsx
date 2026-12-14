import { Button } from '@mantine/core';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { type StorageSettings, StorageType } from '@/entities/storages';
import { useLocale } from '@/shared/i18n';
import { Dialog } from '@/shared/ui';

interface Props {
  settings: StorageSettings;
  isDisabled: boolean;
  isTesting: boolean;
  onTest: () => void;
}

export function TestStorageButton({ settings, isDisabled, isTesting, onTest }: Props) {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();
  const [confirmedSettings, setConfirmedSettings] = useState<StorageSettings>();
  const s3 = settings.type === StorageType.S3 ? settings : undefined;
  const days = s3?.objectLockDays;
  return (
    <>
      {s3 && <p className="w-full text-sm text-muted">{t('storages.lock.probe')}</p>}
      <Button
        disabled={isDisabled || isTesting}
        loading={isTesting}
        variant="filled"
        aria-label={t('storages.actions.testConnection')}
        aria-busy={isTesting}
        onClick={() => (days ? setConfirmedSettings(settings) : onTest())}
      >
        {t('storages.actions.testConnection')}
      </Button>
      {s3 && days !== undefined && confirmedSettings === settings && (
        <Dialog
          opened
          title={t('storages.lock.confirm', { bucket: s3.s3Bucket })}
          onClose={() => setConfirmedSettings(undefined)}
        >
          <p className="wrap-anywhere">
            {[s3.s3Endpoint || s3.s3Region, s3.s3Bucket, s3.s3Prefix].filter(Boolean).join(' / ')}
          </p>
          <p>{t('storages.lock.minimum', { days: formatNumber(days) })}</p>
          <p>{t('storages.lock.testWarning')}</p>
          <div className="mt-3 flex flex-wrap gap-2">
            <Button variant="outline" onClick={() => setConfirmedSettings(undefined)}>
              {t('common.actions.cancel')}
            </Button>
            <Button
              variant="filled"
              styles={{
                root: { height: 'auto', minHeight: 36, maxWidth: '100%' },
                label: { whiteSpace: 'normal' },
              }}
              disabled={isDisabled || isTesting}
              onClick={() => {
                setConfirmedSettings(undefined);
                onTest();
              }}
            >
              {t('storages.lock.create')}
            </Button>
          </div>
        </Dialog>
      )}
    </>
  );
}
