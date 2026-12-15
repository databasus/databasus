package databases_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/lib/testplatform"
	"databasus-backend/internal/modules/databases"
)

func TestGetPostgresqlPhysicalVerificationSettings(t *testing.T) {
	testplatform.Require(t, "internal/modules/databases")
	t.Parallel()

	t.Run(
		"returns version, username and WAL segment size without decrypting when IDs include logical databases",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			detectedID := tm.app.InsertPhysicalDatabase(t, tm.workspace.Id)
			undetectedID := tm.app.InsertPhysicalDatabase(t, tm.workspace.Id)
			logicalID := tm.app.InsertDatabase(t, tm.workspace.Id)
			tm.app.ExecuteSQL(
				t,
				`UPDATE databases_postgresql_physical
				SET version = '18', username = 'replicator', wal_segment_size_bytes = ?, password = 'unreadable-ciphertext'
				WHERE database_id = ?`,
				int64(64*1024*1024),
				detectedID,
			)

			settings := tm.app.GetPostgresqlPhysicalVerificationSettings(
				t,
				[]uuid.UUID{detectedID, undetectedID, logicalID, uuid.New()},
			)

			assert.Equal(t, map[uuid.UUID]databases.PostgresqlPhysicalVerificationSettings{
				detectedID: {
					Version:             pgshared.Version("18"),
					Username:            "replicator",
					WalSegmentSizeBytes: new(int64(64 * 1024 * 1024)),
				},
				undetectedID: {Version: pgshared.Version("17"), Username: "postgres", WalSegmentSizeBytes: nil},
			}, settings)
			assert.Empty(t, tm.app.GetPostgresqlPhysicalVerificationSettings(t, nil))
		},
	)
}
