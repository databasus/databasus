import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';

import { DatabaseType, createDefaultDatabaseSettings } from '@/entities/databases';
import { ShowMariaDbSpecificDataComponent } from '@/pages/databases/settings/ui/show/ShowMariaDbSpecificDataComponent';
import { ShowMySqlSpecificDataComponent } from '@/pages/databases/settings/ui/show/ShowMySqlSpecificDataComponent';
import { LocaleProvider } from '@/shared/i18n';

// The entity's public API imports its API client, and the client's config
// module reads window at import time. The tests run in node, so they supply
// window. LocaleProvider then reads localStorage, which here reports no saved
// language.
vi.hoisted(() => {
  vi.stubGlobal('window', {});
  vi.stubGlobal('localStorage', { getItem: () => null });
  vi.stubGlobal('navigator', { language: 'en-US', languages: ['en-US'] });
});

const connection = { host: 'db.example.com', username: 'backup', database: 'shop' };

describe('ShowMySqlSpecificDataComponent', () => {
  it('shows the included tables of a MySQL database above the excluded ones', () => {
    const markup = renderToStaticMarkup(
      <LocaleProvider>
        <ShowMySqlSpecificDataComponent
          settings={{
            ...createDefaultDatabaseSettings(DatabaseType.MYSQL),
            ...connection,
            includeTables: ['orders', 'items'],
            excludeTables: ['audit_log'],
          }}
        />
      </LocaleProvider>,
    );

    const includeLabelIndex = markup.indexOf('Include tables');

    expect(includeLabelIndex).toBeGreaterThan(-1);
    expect(markup.indexOf('orders, items')).toBeGreaterThan(includeLabelIndex);
    expect(markup.indexOf('Exclude tables')).toBeGreaterThan(markup.indexOf('orders, items'));
  });

  it('shows the included tables of a MariaDB database', () => {
    const markup = renderToStaticMarkup(
      <LocaleProvider>
        <ShowMariaDbSpecificDataComponent
          settings={{
            ...createDefaultDatabaseSettings(DatabaseType.MARIADB),
            ...connection,
            includeTables: ['orders'],
          }}
        />
      </LocaleProvider>,
    );

    expect(markup.indexOf('orders')).toBeGreaterThan(markup.indexOf('Include tables'));
  });

  it('hides the included tables row when the list is empty', () => {
    const markup = renderToStaticMarkup(
      <LocaleProvider>
        <ShowMySqlSpecificDataComponent
          settings={{ ...createDefaultDatabaseSettings(DatabaseType.MYSQL), ...connection }}
        />
      </LocaleProvider>,
    );

    expect(markup).not.toContain('Include tables');
  });
});
