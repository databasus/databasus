import type { DatabaseSettings } from '@/entities/databases/model/DatabaseSettings';
import { DatabaseType } from '@/entities/databases/model/DatabaseType';
import type {
  FilesSettings,
  SqliteSettings,
} from '@/entities/databases/model/ProviderDatabaseSettings';

// The settings of a database Databasus reads from a server over SSH: the SSH connection is the
// address itself, and there is no database server with a host, a user and a password of its own.
export type SshServerSettings = SqliteSettings | FilesSettings;

export type DatabaseServerSettings = Exclude<DatabaseSettings, SshServerSettings>;

export const isSshServerSettings = (settings: DatabaseSettings): settings is SshServerSettings =>
  settings.type === DatabaseType.SQLITE || settings.type === DatabaseType.FILES;
