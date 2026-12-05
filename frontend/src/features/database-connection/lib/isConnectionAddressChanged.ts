import {
  type DatabaseConnectionDraft,
  DatabaseType,
  isSshServerSettings,
  toEnabledSshTunnel,
} from '@/entities/databases';
import { isSshTunnelAddressChanged } from '@/features/database-connection/lib/isSshTunnelAddressChanged';
import { isOptionalValueChanged } from '@/shared/lib';

// Mirrors the resource address each database provider compares on the backend, which stays the
// authority: a stale list here only makes the user see the generic refusal.
export const isConnectionAddressChanged = (draft: DatabaseConnectionDraft): boolean => {
  if (draft.scenario !== 'edit') return false;

  const { settings, savedSettings } = draft;

  // A SQLite or Files database is addressed by its SSH host and port alone; the file path and the
  // listed paths are not part of it.
  if (
    isSshServerSettings(settings) &&
    isSshServerSettings(savedSettings) &&
    settings.type === savedSettings.type
  ) {
    return isSshTunnelAddressChanged(
      toEnabledSshTunnel(settings.sshConnection),
      toEnabledSshTunnel(savedSettings.sshConnection),
    );
  }

  if (isSshServerSettings(settings) || isSshServerSettings(savedSettings)) return true;

  return (
    isOptionalValueChanged(settings.host, savedSettings.host) ||
    isOptionalValueChanged(settings.port, savedSettings.port) ||
    isSshTunnelAddressChanged(settings.sshTunnel, savedSettings.sshTunnel) ||
    (settings.type === DatabaseType.MONGODB &&
      savedSettings.type === DatabaseType.MONGODB &&
      !!settings.isSrv !== !!savedSettings.isSrv)
  );
};
