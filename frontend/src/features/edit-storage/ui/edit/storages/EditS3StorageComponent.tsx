import {
  Autocomplete,
  Checkbox,
  NumberInput,
  PasswordInput,
  TextInput,
  Tooltip,
} from '@mantine/core';
import { Info } from 'lucide-react';
import { useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';

import {
  type NeonObjectStorageCredentials,
  S3_COMPATIBLE_SERVICES,
  S3_STORAGE_CLASS_LABEL_KEYS,
  type S3CompatibleService,
  type S3StorageSettings,
} from '@/entities/storages';
import { getLockDaysError } from '@/features/edit-storage/lib/getLockDaysError';
import { getS3AddressError } from '@/features/edit-storage/lib/getS3AddressError';
import { NeonCredentialsPasteComponent } from '@/features/edit-storage/ui/edit/storages/NeonCredentialsPasteComponent';
import { getWebsitePageUrl, useLocale } from '@/shared/i18n';
import { toOptionalValue } from '@/shared/lib';
import { AddressChangedSecretNoticeComponent, AdvancedSettingsToggleComponent } from '@/shared/ui';

interface Props {
  settings: S3StorageSettings;
  isSaved: boolean;
  isAddressChanged: boolean;
  onChange: (settings: S3StorageSettings) => void;
  // The error of the latest failed connection test.
  connectionError?: string;
  // The managed object storage service the member chose or the saved endpoint points to.
  s3CompatibleService?: S3CompatibleService;
}

export function EditS3StorageComponent({
  settings,
  isSaved,
  isAddressChanged,
  onChange,
  connectionError,
  s3CompatibleService,
}: Props) {
  const { t } = useTranslation();
  const { locale } = useLocale();
  const accessKeyNoticeId = useId();
  const secretKeyNoticeId = useId();
  const isAccessKeyRequiredAgain = isAddressChanged && !settings.s3AccessKey;
  const isSecretKeyRequiredAgain = isAddressChanged && !settings.s3SecretKey;
  const lockDaysId = useId();
  const lockDaysUnitId = useId();
  const addressError = getS3AddressError(settings);
  const lockError = getLockDaysError(settings.objectLockDays);
  const hasAdvancedValues =
    settings.objectLockDays !== undefined ||
    !!settings.s3Prefix ||
    !!settings.isVirtualHostedStyle ||
    !!settings.isSkipTlsVerify ||
    !!settings.s3StorageClass;
  const [isShowAdvanced, setIsShowAdvanced] = useState(hasAdvancedValues);
  const advancedRegionId = useId();
  const serviceDetails = s3CompatibleService && S3_COMPATIBLE_SERVICES[s3CompatibleService];

  const applyNeonCredentials = (credentials: NeonObjectStorageCredentials) =>
    onChange({
      ...settings,
      s3Endpoint: credentials.endpoint,
      s3Region: credentials.region ?? settings.s3Region,
      s3AccessKey: credentials.accessKey ?? settings.s3AccessKey,
      s3SecretKey: credentials.secretKey ?? settings.s3SecretKey,
    });

  useEffect(() => {
    if (lockError || connectionError?.includes('failed to verify certificate')) {
      setIsShowAdvanced(true);
    }
  }, [connectionError, lockError]);

  return (
    <>
      {s3CompatibleService === 'neon' && (
        <NeonCredentialsPasteComponent onParsed={applyNeonCredentials} />
      )}

      <div className="mb-2 flex items-center">
        <div className="hidden min-w-[110px] sm:block" />

        <div className="text-xs text-accent">
          {serviceDetails ? (
            <a
              href={getWebsitePageUrl(serviceDetails.guidePage, locale)}
              target="_blank"
              rel="noreferrer"
            >
              {t(serviceDetails.guideLinkKey)}
            </a>
          ) : (
            <a
              href={getWebsitePageUrl('storagesCloudflareR2', locale)}
              target="_blank"
              rel="noreferrer"
            >
              {t('storages.edit.s3.cloudflareR2Guide')}
            </a>
          )}
        </div>
      </div>

      <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
        <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
          {t('storages.fields.s3Bucket')}
        </div>
        <TextInput
          aria-label={t('storages.fields.s3Bucket')}
          value={settings.s3Bucket || ''}
          onChange={(e) => {
            onChange({ ...settings, s3Bucket: e.target.value.trim() });
          }}
          size="xs"
          className="w-full max-w-[250px]"
          // eslint-disable-next-line i18next/no-literal-string -- example bucket name
          placeholder="my-bucket-name"
        />
      </div>

      <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
        <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
          {t('storages.fields.region')}
        </div>
        <TextInput
          aria-label={t('storages.fields.region')}
          error={!settings.s3Endpoint && addressError && t(addressError)}
          classNames={{ error: 'wrap-anywhere' }}
          value={settings.s3Region || ''}
          onChange={(e) => {
            onChange({ ...settings, s3Region: toOptionalValue(e.target.value.trim()) });
          }}
          size="xs"
          className="w-full max-w-[250px]"
          // eslint-disable-next-line i18next/no-literal-string -- example region code
          placeholder={serviceDetails?.examples.region ?? 'us-east-1'}
        />
      </div>

      <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
        <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
          {t('storages.fields.accessKey')}
        </div>
        <div className="w-full max-w-[250px]">
          <PasswordInput
            aria-label={t('storages.fields.accessKey')}
            value={settings.s3AccessKey || ''}
            onChange={(e) => {
              onChange({ ...settings, s3AccessKey: toOptionalValue(e.target.value.trim()) });
            }}
            size="xs"
            className="w-full"
            // eslint-disable-next-line i18next/no-literal-string -- AWS example access key
            placeholder="AKIAIOSFODNN7EXAMPLE"
            autoComplete="off"
            data-1p-ignore
            data-lpignore="true"
            data-form-type="other"
            visibilityToggleButtonProps={{
              'aria-label': t('common.actions.togglePasswordVisibility'),
            }}
            description={
              isAccessKeyRequiredAgain && (
                <AddressChangedSecretNoticeComponent id={accessKeyNoticeId} />
              )
            }
          />
        </div>
      </div>

      <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
        <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
          {t('storages.fields.secretKey')}
        </div>
        <div className="w-full max-w-[250px]">
          <PasswordInput
            aria-label={t('storages.fields.secretKey')}
            value={settings.s3SecretKey || ''}
            onChange={(e) => {
              onChange({ ...settings, s3SecretKey: toOptionalValue(e.target.value.trim()) });
            }}
            size="xs"
            autoComplete="off"
            data-1p-ignore
            data-lpignore="true"
            data-form-type="other"
            className="w-full"
            // eslint-disable-next-line i18next/no-literal-string -- AWS example secret key
            placeholder="wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
            visibilityToggleButtonProps={{
              'aria-label': t('common.actions.togglePasswordVisibility'),
            }}
            description={
              isSecretKeyRequiredAgain && (
                <AddressChangedSecretNoticeComponent id={secretKeyNoticeId} />
              )
            }
          />
        </div>
      </div>

      <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
        <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
          {t('storages.fields.endpoint')}
        </div>
        <div className="flex w-full min-w-0 items-center">
          <TextInput
            aria-label={t('storages.fields.endpoint')}
            error={settings.s3Endpoint && addressError && t(addressError)}
            classNames={{ error: 'wrap-anywhere' }}
            value={settings.s3Endpoint || ''}
            onChange={(e) => {
              onChange({ ...settings, s3Endpoint: toOptionalValue(e.target.value.trim()) });
            }}
            size="xs"
            className="w-full max-w-[250px]"
            placeholder={
              serviceDetails?.examples.endpoint ??
              t('storages.edit.optionalPlaceholder', { example: 'https://s3.example.com' })
            }
          />

          <Tooltip className="cursor-pointer" label={t('storages.edit.s3.endpointTooltip')}>
            <Info className="ml-2 inline-block shrink-0 align-middle" size="1em" />
          </Tooltip>
        </div>
      </div>

      <AdvancedSettingsToggleComponent
        label={t('storages.edit.advancedSettings')}
        isShowAdvanced={isShowAdvanced}
        isDisabled={!!lockError}
        onToggle={() => setIsShowAdvanced(!isShowAdvanced)}
        regionId={advancedRegionId}
      />

      {isShowAdvanced && (
        <div id={advancedRegionId}>
          <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
            <label
              htmlFor={lockDaysId}
              className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2"
            >
              {t('storages.lock.label')}
            </label>
            <div className="flex w-full min-w-0 items-center">
              <NumberInput
                id={lockDaysId}
                attributes={
                  lockError ? undefined : { input: { 'aria-describedby': lockDaysUnitId } }
                }
                size="xs"
                className="w-full max-w-[250px]"
                inputMode="numeric"
                rightSection={
                  <span id={lockDaysUnitId} className="text-xs text-muted">
                    {t('storages.lock.days')}
                  </span>
                }
                rightSectionWidth="3.5em"
                rightSectionPointerEvents="none"
                min={1}
                clampBehavior="none"
                allowDecimal={false}
                allowNegative={false}
                allowLeadingZeros={false}
                error={lockError && t(lockError)}
                value={settings.objectLockDays ?? ''}
                onChange={(value) =>
                  onChange({
                    ...settings,
                    objectLockDays: value === '' ? undefined : Number(value),
                  })
                }
              />
              <Tooltip
                label={
                  <>
                    <p>{t('storages.lock.hint')}</p>
                    <p className="mt-2">{t('storages.lock.warning')}</p>
                  </>
                }
                multiline
                w={288}
                events={{ hover: true, focus: true, touch: true }}
              >
                <button
                  type="button"
                  className="ml-4 shrink-0 cursor-pointer"
                  aria-label={t('storages.lock.hint')}
                >
                  <Info size="1em" />
                </button>
              </Tooltip>
            </div>
          </div>
          <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
            <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
              {t('storages.fields.folderPrefix')}
            </div>
            <div className="flex w-full min-w-0 items-center">
              <TextInput
                aria-label={t('storages.fields.folderPrefix')}
                value={settings.s3Prefix || ''}
                onChange={(e) => {
                  onChange({ ...settings, s3Prefix: toOptionalValue(e.target.value.trim()) });
                }}
                size="xs"
                className="w-full max-w-[250px]"
                placeholder={t('storages.edit.optionalPlaceholder', { example: 'my-prefix/' })}
                // we do not allow to change the prefix after creation,
                // otherwise we will have to migrate all the data to the new prefix
                disabled={isSaved}
              />

              <Tooltip className="cursor-pointer" label={t('storages.edit.s3.prefixTooltip')}>
                <Info className="ml-4 inline-block shrink-0 align-middle" size="1em" />
              </Tooltip>
            </div>
          </div>

          <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
            <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
              {t('storages.fields.virtualHost')}
            </div>
            <div className="flex items-center">
              <Checkbox
                checked={settings.isVirtualHostedStyle || false}
                onChange={(e) => {
                  onChange({ ...settings, isVirtualHostedStyle: e.target.checked });
                }}
                label={<>{t('storages.edit.s3.useVirtualHostedStyle')}</>}
              />

              <Tooltip className="cursor-pointer" label={t('storages.edit.s3.virtualHostTooltip')}>
                <Info className="ml-2 inline-block shrink-0 align-middle" size="1em" />
              </Tooltip>
            </div>
          </div>

          <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
            <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
              {t('storages.fields.skipTlsVerify')}
            </div>
            <div className="flex items-center">
              <Checkbox
                checked={settings.isSkipTlsVerify || false}
                onChange={(e) => {
                  onChange({ ...settings, isSkipTlsVerify: e.target.checked });
                }}
                label={<>{t('storages.edit.s3.skipTls')}</>}
              />

              <Tooltip
                className="cursor-pointer"
                label={t('storages.edit.s3.skipTlsVerifyTooltip')}
              >
                <Info className="ml-2 inline-block shrink-0 align-middle" size="1em" />
              </Tooltip>
            </div>
          </div>

          <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
            <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
              {t('storages.fields.storageClass')}
            </div>
            <div className="flex w-full max-w-[280px] min-w-0 items-center">
              <Autocomplete
                aria-label={t('storages.fields.storageClass')}
                value={settings.s3StorageClass ?? ''}
                placeholder={t('storages.s3StorageClasses.default')}
                renderOption={({ option }) => {
                  const key = S3_STORAGE_CLASS_LABEL_KEYS.get(option.value);
                  return key ? t(key) : t('storages.s3StorageClasses.default');
                }}
                data={[
                  {
                    value: '',
                  },
                  ...Array.from(S3_STORAGE_CLASS_LABEL_KEYS, ([storageClass]) => ({
                    value: storageClass,
                  })),
                ]}
                onChange={(value: string) => {
                  onChange({
                    ...settings,
                    s3StorageClass: value === '' ? undefined : value,
                  });
                }}
                size="xs"
                className="w-full max-w-62.5 min-w-0"
              />

              <Tooltip className="cursor-pointer" label={t('storages.edit.s3.storageClassTooltip')}>
                <Info className="ml-2 inline-block shrink-0 align-middle" size="1em" />
              </Tooltip>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
