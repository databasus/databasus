import { describe, expect, it } from 'vitest';

import { splitLocalesByBrowserPreference } from '@/pages/master-key-onboarding/lib/localeGroups';

const SUPPORTED = ['en', 'ru', 'zh', 'es', 'fr', 'id', 'pt'] as const;

describe('splitLocalesByBrowserPreference', () => {
  it('puts the supported browser languages first in the browser order, without region or repeats', () => {
    const localeGroups = splitLocalesByBrowserPreference(
      ['ru-RU', 'de', 'en-US', 'ru', 'zh-TW'],
      SUPPORTED,
    );

    expect(localeGroups.preferred).toEqual(['ru', 'en', 'zh']);
    expect(localeGroups.others).toEqual(['es', 'fr', 'id', 'pt']);
  });

  it('leaves every language among the others when the browser prefers none we ship', () => {
    const localeGroups = splitLocalesByBrowserPreference(['de', 'ja'], SUPPORTED);

    expect(localeGroups.preferred).toEqual([]);
    expect(localeGroups.others).toEqual([...SUPPORTED]);
  });
});
