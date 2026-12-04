import {
  type DatabaseConnectionDraft,
  DatabaseType,
  hasStoredSshTunnelSecretsForAuthType,
  isSshTunnelReadyToTest,
  toEnabledSshTunnel,
} from '@/entities/databases';
import { isConnectionAddressChanged } from '@/features/database-connection/lib/isConnectionAddressChanged';
import { isSshTunnelAddressChanged } from '@/features/database-connection/lib/isSshTunnelAddressChanged';

const hasStoredSshTunnelSecrets = (draft: DatabaseConnectionDraft): boolean => {
  if (draft.scenario !== 'edit') return false;

  const { settings, savedSettings } = draft;

  if (settings.type === DatabaseType.SQLITE || savedSettings.type === DatabaseType.SQLITE) {
    return false;
  }

  return (
    !isSshTunnelAddressChanged(settings.sshTunnel, savedSettings.sshTunnel) &&
    hasStoredSshTunnelSecretsForAuthType(savedSettings.sshTunnel, settings.sshTunnel?.authType)
  );
};

// The secret of a saved SQLite database stays stored while its SSH address and way of signing in
// stay the saved ones.
const hasStoredSqliteSecrets = (draft: DatabaseConnectionDraft): boolean => {
  if (draft.scenario !== 'edit') return false;

  const { settings, savedSettings } = draft;

  if (settings.type !== DatabaseType.SQLITE || savedSettings.type !== DatabaseType.SQLITE) {
    return false;
  }

  return (
    !isConnectionAddressChanged(draft) &&
    hasStoredSshTunnelSecretsForAuthType(
      toEnabledSshTunnel(savedSettings.sshConnection),
      settings.sshConnection.authType,
    )
  );
};

const isClientKeyRequiredAgain = (
  settings: { sslClientCert?: string; sslClientKey?: string },
  isAddressChanged: boolean,
): boolean => isAddressChanged && !!settings.sslClientCert && !settings.sslClientKey;

export const isConnectionDraftFilled = (draft: DatabaseConnectionDraft): boolean => {
  const { settings } = draft;

  if (settings.type === DatabaseType.SQLITE) {
    return (
      !!settings.filePath.trim() &&
      isSshTunnelReadyToTest(
        toEnabledSshTunnel(settings.sshConnection),
        hasStoredSqliteSecrets(draft),
      )
    );
  }

  const isAddressChanged = isConnectionAddressChanged(draft);

  if (!settings.host || !settings.username) return false;
  if ((draft.scenario !== 'edit' || isAddressChanged) && !settings.password?.trim()) return false;
  if (!isSshTunnelReadyToTest(settings.sshTunnel, hasStoredSshTunnelSecrets(draft))) return false;

  switch (settings.type) {
    case DatabaseType.POSTGRES_PHYSICAL:
      return !!settings.port && !isClientKeyRequiredAgain(settings, isAddressChanged);
    case DatabaseType.MONGODB:
      return (!!settings.isSrv || !!settings.port) && !!settings.database;
    case DatabaseType.POSTGRES_LOGICAL:
      return (
        !!settings.port &&
        !!settings.database &&
        !isClientKeyRequiredAgain(settings, isAddressChanged)
      );
    case DatabaseType.MYSQL:
    case DatabaseType.MARIADB:
      return !!settings.port && !!settings.database;
  }
};
