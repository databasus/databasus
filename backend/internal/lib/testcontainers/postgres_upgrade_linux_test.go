package containers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type postgresClusterIdentity struct {
	SystemIdentifier int64
	TimelineID       int32
	WalPosition      string
	ServerVersion    int
	WalLevel         string
	SummarizeWal     string
}

func TestPostgresqlUpgradeFixture(t *testing.T) {
	t.Parallel()

	t.Run("serves a new PostgreSQL 18 cluster on the same endpoint after the upgrade", func(t *testing.T) {
		t.Parallel()
		upgradablePostgres := StartUpgradablePostgres(t)
		postgres17Identity := getPostgresClusterIdentity(t, upgradablePostgres)

		upgradablePostgres.UpgradeToPostgres18(t)

		postgres18Identity := getPostgresClusterIdentity(t, upgradablePostgres)
		var isWalAfterUpgradeAhead bool
		require.NoError(t, upgradablePostgres.Connect(t).
			QueryRow(t.Context(), "SELECT $1::pg_lsn > $2::pg_lsn",
				postgres18Identity.WalPosition, postgres17Identity.WalPosition).
			Scan(&isWalAfterUpgradeAhead))
		t.Logf("upgraded PostgreSQL %d to %d", postgres17Identity.ServerVersion, postgres18Identity.ServerVersion)
		assert.Equal(t, 17, postgres17Identity.ServerVersion/10000)
		assert.Equal(t, 18, postgres18Identity.ServerVersion/10000)
		assert.Equal(t, "logical", postgres18Identity.WalLevel)
		assert.Equal(t, "on", postgres18Identity.SummarizeWal)
		assert.NotEqual(t, postgres17Identity.SystemIdentifier, postgres18Identity.SystemIdentifier)
		assert.Equal(t, int32(1), postgres18Identity.TimelineID)
		assert.True(
			t,
			isWalAfterUpgradeAhead,
			"WAL position %s after the upgrade is not after %s",
			postgres18Identity.WalPosition,
			postgres17Identity.WalPosition,
		)
	})
}

func getPostgresClusterIdentity(t *testing.T, upgradablePostgres *UpgradablePostgres) postgresClusterIdentity {
	t.Helper()

	var identity postgresClusterIdentity
	require.NoError(t, upgradablePostgres.Connect(t).QueryRow(
		t.Context(),
		"SELECT (SELECT system_identifier FROM pg_control_system()), "+
			"(SELECT timeline_id FROM pg_control_checkpoint()), pg_current_wal_lsn()::text, "+
			"current_setting('server_version_num')::int, current_setting('wal_level'), "+
			"current_setting('summarize_wal')",
	).Scan(
		&identity.SystemIdentifier,
		&identity.TimelineID,
		&identity.WalPosition,
		&identity.ServerVersion,
		&identity.WalLevel,
		&identity.SummarizeWal,
	))

	return identity
}
