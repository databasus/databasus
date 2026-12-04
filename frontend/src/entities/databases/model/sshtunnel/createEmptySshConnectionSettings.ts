import { DEFAULT_SSH_PORT } from '@/entities/databases/model/sshtunnel/createEmptySshTunnelSettings';
import type { SshConnectionSettings } from '@/entities/databases/model/sshtunnel/SshConnectionSettings';
import { SshTunnelAuthType } from '@/entities/databases/model/sshtunnel/SshTunnelAuthType';

export const createEmptySshConnectionSettings = (): SshConnectionSettings => ({
  host: '',
  port: DEFAULT_SSH_PORT,
  username: '',
  authType: SshTunnelAuthType.PASSWORD,
  password: '',
  privateKey: '',
  privateKeyPassphrase: '',
});
