import { TextInput, Tooltip } from '@mantine/core';
import { CircleAlert, Info } from 'lucide-react';
import { useId, useState } from 'react';
import { Trans, useTranslation } from 'react-i18next';

import type { LocalStorageSettings } from '@/entities/storages';
import { getLocalStorageFolder } from '@/features/edit-storage/lib/getLocalStorageFolder';
import { toOptionalValue } from '@/shared/lib';
import { AdvancedSettingsToggleComponent, InlineCodeComponent } from '@/shared/ui';

interface Props {
  settings: LocalStorageSettings;
  isSaved: boolean;
  onChange: (settings: LocalStorageSettings) => void;
}

export function EditLocalStorageComponent({ settings, isSaved, onChange }: Props) {
  const { t } = useTranslation();
  const [isShowAdvanced, setIsShowAdvanced] = useState(!!settings.subPath);
  const advancedRegionId = useId();
  const folderHintId = useId();

  return (
    <>
      <div className="flex max-w-[400px] items-start gap-2 text-warning">
        <CircleAlert aria-hidden size={14} className="mt-1 shrink-0" />
        <span className="min-w-0">{t('storages.edit.local.sameMachineWarning')}</span>
      </div>

      <AdvancedSettingsToggleComponent
        label={t('storages.edit.advancedSettings')}
        isShowAdvanced={isShowAdvanced}
        onToggle={() => setIsShowAdvanced(!isShowAdvanced)}
        regionId={advancedRegionId}
      />

      {isShowAdvanced && (
        <div id={advancedRegionId}>
          <div className="mb-1 flex w-full flex-col items-start sm:flex-row sm:items-center">
            <div className="mb-1 min-w-0 wrap-anywhere sm:mb-0 sm:w-[110px] sm:shrink-0 sm:pr-2">
              {t('storages.fields.subPath')}
            </div>
            <div className="flex w-full min-w-0 items-center">
              <TextInput
                aria-label={t('storages.fields.subPath')}
                aria-describedby={folderHintId}
                value={settings.subPath || ''}
                onChange={(e) => {
                  onChange({ ...settings, subPath: toOptionalValue(e.target.value.trim()) });
                }}
                size="xs"
                className="w-full max-w-[250px]"
                placeholder={t('storages.edit.optionalPlaceholder', { example: 'nfs/team-a' })}
                // Every stored file lives under the sub-path, so changing it would lose the backups.
                disabled={isSaved}
              />

              <Tooltip className="cursor-pointer" label={t('storages.edit.local.subPathTooltip')}>
                <Info className="ml-4 inline-block shrink-0 align-middle" size="1em" />
              </Tooltip>
            </div>
          </div>

          <div className="mb-1 flex">
            <div className="hidden sm:block sm:w-[110px] sm:shrink-0" />
            <div id={folderHintId} className="max-w-[300px] text-xs text-muted">
              <p className="wrap-anywhere">
                <Trans
                  i18nKey="storages.edit.local.folderHint"
                  components={{
                    folder: (
                      <InlineCodeComponent>
                        {getLocalStorageFolder(settings.subPath)}
                      </InlineCodeComponent>
                    ),
                  }}
                />
              </p>
              <p>{t('storages.edit.local.mountHint')}</p>
            </div>
          </div>
        </div>
      )}

      <div className="mb-5" />
    </>
  );
}
