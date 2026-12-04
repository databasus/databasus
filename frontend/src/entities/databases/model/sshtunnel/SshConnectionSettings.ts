import type { ApiComponents } from '@/shared/api';

// The SSH server a SQLite database is reached on: the connection itself, not a tunnel to another host.
export type SshConnectionSettings = ApiComponents['schemas']['SshConnectionSettings'];
