import type { SshConnectionSettings } from '@/entities/databases/model/sshtunnel/SshConnectionSettings';
import { SshTunnelAuthType } from '@/entities/databases/model/sshtunnel/SshTunnelAuthType';
import type { SshTunnelSettings } from '@/entities/databases/model/sshtunnel/SshTunnelSettings';

/**
 * Mirrors what the backend does on save, so the form never submits a secret belonging to the way
 * of logging in the user just abandoned.
 */
export function setSshTunnelAuthTypeAndClearUnusedSecrets<
  Settings extends SshTunnelSettings | SshConnectionSettings,
>(sshTunnel: Settings, authType: SshTunnelAuthType): Settings {
  if (authType === SshTunnelAuthType.PASSWORD) {
    return { ...sshTunnel, authType, privateKey: '', privateKeyPassphrase: '' };
  }

  return { ...sshTunnel, authType, password: '' };
}
