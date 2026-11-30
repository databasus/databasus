import type { Locale } from '@/shared/i18n';

export interface LocaleGroups {
  preferred: Locale[];
  others: Locale[];
}

// Region subtags are dropped as when the interface picks its first language, so zh-TW still finds
// Chinese and pt-PT the one Portuguese dictionary.
export const splitLocalesByBrowserPreference = (
  browserLanguages: readonly string[],
  supportedLocales: readonly Locale[],
): LocaleGroups => {
  const preferred: Locale[] = [];

  for (const language of browserLanguages) {
    const primarySubtag = language.toLowerCase().split('-')[0];
    const locale = supportedLocales.find((supportedLocale) => supportedLocale === primarySubtag);

    if (locale && !preferred.includes(locale)) {
      preferred.push(locale);
    }
  }

  return {
    preferred,
    others: supportedLocales.filter((locale) => !preferred.includes(locale)),
  };
};
