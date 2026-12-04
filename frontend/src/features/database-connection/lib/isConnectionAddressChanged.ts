import {
  type DatabaseConnectionDraft,
  DatabaseType,
  toEnabledSshTunnel,
} from '@/entities/databases';
import { isSshTunnelAddressChanged } from '@/features/database-connection/lib/isSshTunnelAddressChanged';
import { isOptionalValueChanged } from '@/shared/lib';

// Mirrors the resource address each database provider compares on the backend, which stays the
// authority: a stale list here only makes the user see the generic refusal.
export const isConnectionAddressChanged = (draft: DatabaseConnectionDraft): boolean => {
  if (draft.scenario !== 'edit') return false;

  const { settings, savedSettings } = draft;

  // A SQLite database is addressed by its SSH host and port alone; the file path is not part of it.
  if (settings.type === DatabaseType.SQLITE && savedSettings.type === DatabaseType.SQLITE) {
    return isSshTunnelAddressChanged(
      toEnabledSshTunnel(settings.sshConnection),
      toEnabledSshTunnel(savedSettings.sshConnection),
    );
  }

  if (settings.type === DatabaseType.SQLITE || savedSettings.type === DatabaseType.SQLITE) {
    return true;
  }

  return (
    isOptionalValueChanged(settings.host, savedSettings.host) ||
    isOptionalValueChanged(settings.port, savedSettings.port) ||
    isSshTunnelAddressChanged(settings.sshTunnel, savedSettings.sshTunnel) ||
    (settings.type === DatabaseType.MONGODB &&
      savedSettings.type === DatabaseType.MONGODB &&
      !!settings.isSrv !== !!savedSettings.isSrv)
  );
};
