import type { SshConnectionSettings } from '@/entities/databases/model/sshtunnel/SshConnectionSettings';
import { toOptionalValue } from '@/shared/lib';

// An empty secret is left out, so a saved database keeps the one it stored while the SSH host and
// port stay the stored ones.
export const toSshConnectionRequest = (
  sshConnection: SshConnectionSettings,
): SshConnectionSettings => ({
  host: sshConnection.host,
  port: sshConnection.port,
  username: sshConnection.username,
  authType: sshConnection.authType,
  password: toOptionalValue(sshConnection.password),
  privateKey: toOptionalValue(sshConnection.privateKey),
  privateKeyPassphrase: toOptionalValue(sshConnection.privateKeyPassphrase),
});
