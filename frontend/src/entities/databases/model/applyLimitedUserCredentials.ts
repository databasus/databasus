import type { DatabaseSettings } from '@/entities/databases/model/DatabaseSettings';
import { DatabaseType } from '@/entities/databases/model/DatabaseType';
import type { LimitedUser } from '@/entities/databases/model/LimitedUser';

// A SQLite database is read over SSH and has no users of its own, so the server never offers it a
// limited user and its settings stay as they are.
export const applyLimitedUserCredentials = (
  settings: DatabaseSettings,
  limitedUser: LimitedUser,
): DatabaseSettings =>
  settings.type === DatabaseType.SQLITE
    ? settings
    : { ...settings, username: limitedUser.username, password: limitedUser.password };
