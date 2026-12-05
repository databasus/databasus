import type { DatabaseSettings } from '@/entities/databases/model/DatabaseSettings';
import { DatabaseType } from '@/entities/databases/model/DatabaseType';
import { toSshConnectionRequest } from '@/entities/databases/model/sshtunnel/toSshConnectionRequest';
import { toSshTunnelRequest } from '@/entities/databases/model/sshtunnel/toSshTunnelRequest';
import { toOptionalValue, trimTextValues } from '@/shared/lib';

// A path or a pattern may end with a space that is part of a file name, so the lists of a Files
// database go as typed; only an entry of nothing but spaces is dropped.
const FILES_LIST_KEYS: ReadonlySet<string> = new Set(['paths', 'exclusionPatterns']);

const dropBlankEntries = (entries: string[]): string[] =>
  entries.filter((entry) => entry.trim() !== '');

// The settings as a request sends them: without surrounding spaces, with an empty secret left out,
// so a saved database keeps the one it stored while the resource address stays the stored one, and
// without the values only the server sets.
export const toDatabaseSettingsRequest = (enteredSettings: DatabaseSettings): DatabaseSettings => {
  const settings = trimTextValues(enteredSettings, FILES_LIST_KEYS);

  switch (settings.type) {
    case DatabaseType.POSTGRES_LOGICAL:
      return {
        ...settings,
        password: toOptionalValue(settings.password),
        database: toOptionalValue(settings.database),
        sslClientCert: toOptionalValue(settings.sslClientCert),
        sslClientKey: toOptionalValue(settings.sslClientKey),
        sslRootCert: toOptionalValue(settings.sslRootCert),
        sshTunnel: toSshTunnelRequest(settings.sshTunnel),
      };
    case DatabaseType.POSTGRES_PHYSICAL: {
      const { systemIdentifier: _, walSegmentSizeBytes: __, ...editableSettings } = settings;

      return {
        ...editableSettings,
        password: toOptionalValue(settings.password),
        sslClientCert: toOptionalValue(settings.sslClientCert),
        sslClientKey: toOptionalValue(settings.sslClientKey),
        sslRootCert: toOptionalValue(settings.sslRootCert),
        sshTunnel: toSshTunnelRequest(settings.sshTunnel),
      };
    }
    case DatabaseType.MYSQL:
    case DatabaseType.MARIADB: {
      const { privileges: _, ...editableSettings } = settings;

      return {
        ...editableSettings,
        password: toOptionalValue(settings.password),
        database: toOptionalValue(settings.database),
        sshTunnel: toSshTunnelRequest(settings.sshTunnel),
      };
    }
    case DatabaseType.MONGODB:
      return {
        ...settings,
        password: toOptionalValue(settings.password),
        sshTunnel: toSshTunnelRequest(settings.sshTunnel),
      };
    case DatabaseType.SQLITE:
      return {
        ...settings,
        sshConnection: toSshConnectionRequest(settings.sshConnection),
      };
    case DatabaseType.FILES:
      return {
        ...settings,
        sshConnection: toSshConnectionRequest(settings.sshConnection),
        paths: dropBlankEntries(settings.paths),
        exclusionPatterns: dropBlankEntries(settings.exclusionPatterns),
      };
  }
};
