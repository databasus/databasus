import type { SshConnectionSettings } from '@/entities/databases/model/sshtunnel/SshConnectionSettings';
import type { SshTunnelSettings } from '@/entities/databases/model/sshtunnel/SshTunnelSettings';

// An SSH connection is an SSH tunnel that is always on, so the rules written for a tunnel's address
// and secrets apply to it unchanged.
export const toEnabledSshTunnel = (sshConnection: SshConnectionSettings): SshTunnelSettings => ({
  ...sshConnection,
  isEnabled: true,
});
