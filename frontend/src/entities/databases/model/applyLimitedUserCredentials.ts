import type { DatabaseSettings } from '@/entities/databases/model/DatabaseSettings';
import type { LimitedUser } from '@/entities/databases/model/LimitedUser';
import { isSshServerSettings } from '@/entities/databases/model/SshServerSettings';

// SQLite and Files databases are read over SSH and have no users of their own, so the server never
// offers them a limited user and their settings stay as they are.
export const applyLimitedUserCredentials = (
  settings: DatabaseSettings,
  limitedUser: LimitedUser,
): DatabaseSettings =>
  isSshServerSettings(settings)
    ? settings
    : { ...settings, username: limitedUser.username, password: limitedUser.password };
