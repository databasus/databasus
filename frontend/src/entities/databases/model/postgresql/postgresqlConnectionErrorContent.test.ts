import { describe, expect, it } from 'vitest';

import { ConnectionErrorCode } from '@/entities/databases/model/postgresql/ConnectionErrorCode';
import { postgresqlConnectionErrorContent } from '@/entities/databases/model/postgresql/postgresqlConnectionErrorContent';

describe('postgresqlConnectionErrorContent', () => {
  it('quotes a generated replication role in the WAL switch grant command', () => {
    const buildSteps =
      postgresqlConnectionErrorContent[ConnectionErrorCode.NoWalSwitchPrivilege].buildSteps;

    expect(buildSteps?.({ username: 'databasus-ab12cd34' })).toContainEqual({
      type: 'command',
      command: 'GRANT EXECUTE ON FUNCTION pg_switch_wal() TO "databasus-ab12cd34";',
    });
  });
});
