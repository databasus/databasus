import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { splitLocalesByBrowserPreference } from '@/pages/master-key-onboarding/lib/localeGroups';
import {
  OnboardingStepFrame,
  type StepProgress,
} from '@/pages/master-key-onboarding/ui/OnboardingStepFrame';
import { DICTIONARIES, type Locale, SUPPORTED_LOCALES, useLocale } from '@/shared/i18n';

interface Props {
  progress: StepProgress;
}

export function LanguageStep({ progress }: Props) {
  const { t } = useTranslation();
  const { locale, setLocale } = useLocale();
  const [localeGroups] = useState(() =>
    splitLocalesByBrowserPreference(navigator.languages ?? [navigator.language], SUPPORTED_LOCALES),
  );

  const renderTiles = (tileLocales: Locale[]) => (
    <div className="grid grid-cols-2 gap-2">
      {tileLocales.map((tileLocale) => {
        const isSelected = tileLocale === locale;

        return (
          <button
            key={tileLocale}
            type="button"
            lang={tileLocale}
            aria-pressed={isSelected}
            onClick={() => setLocale(tileLocale)}
            className={`cursor-pointer rounded-xl border px-3 py-3 text-center text-sm transition hover:border-accent ${isSelected ? 'border-accent bg-selected font-medium' : 'border-border bg-surface'}`}
          >
            {/* Each language is named in itself, so a reader finds it whatever the screen shows. */}
            {DICTIONARIES[tileLocale].language.nativeName}
          </button>
        );
      })}
    </div>
  );

  return (
    <OnboardingStepFrame
      progress={progress}
      title={t('masterKey.onboarding.language.title')}
      isWide={false}
      actionLabel={
        progress.isLast ? t('masterKey.onboarding.open') : t('masterKey.onboarding.next')
      }
      isActionDisabled={false}
    >
      <div role="group" aria-label={t('masterKey.onboarding.language.label')}>
        {localeGroups.preferred.length > 0 && renderTiles(localeGroups.preferred)}
        {localeGroups.others.length > 0 && (
          <div className={localeGroups.preferred.length > 0 ? 'mt-6' : ''}>
            {renderTiles(localeGroups.others)}
          </div>
        )}
      </div>
    </OnboardingStepFrame>
  );
}
