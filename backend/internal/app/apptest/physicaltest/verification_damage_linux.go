package physicaltest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

const (
	pageSize       = 8192
	pageHeaderSize = 24
)

// DamageDatabaseCatalog overwrites the page header of the database's pg_class in the stored backup
// and records the damaged file in the manifest, so the backup passes its manifest check and the
// restored cluster refuses connections to that database.
func (source *VerificationSource) DamageDatabaseCatalog(t *testing.T, backupID uuid.UUID, databaseName string) {
	t.Helper()

	var databaseOID uint32
	require.NoError(t, source.conn.QueryRow(
		t.Context(),
		`SELECT oid FROM pg_database WHERE datname = $1`,
		databaseName,
	).Scan(&databaseOID))

	var catalogFileNode uint32
	require.NoError(t, source.conn.QueryRow(t.Context(), `SELECT pg_relation_filenode('pg_class')`).
		Scan(&catalogFileNode))

	source.damageBackupFile(t, backupID, fmt.Sprintf("base/%d/%d", databaseOID, catalogFileNode), func(file []byte) {
		for index := range pageHeaderSize {
			file[index] = 0xFF
		}
	})
}

// DamageTablePage flips a byte in the tuple data of the table's first page in the stored backup and
// records the damaged file in the manifest. The page header stays valid, so only page checksums
// notice the damage.
func (source *VerificationSource) DamageTablePage(t *testing.T, backupID uuid.UUID, table string) {
	t.Helper()

	var tablePath string
	require.NoError(t, source.conn.QueryRow(t.Context(), `SELECT pg_relation_filepath($1)`, table).Scan(&tablePath))

	source.damageBackupFile(t, backupID, tablePath, func(file []byte) {
		require.GreaterOrEqual(t, len(file), pageSize, "the table %s has no full page", table)
		file[pageSize-1024] ^= 0xFF
	})
}

// DamageIncrementalFile flips a byte in one incremental relation file of the stored INCREMENTAL and
// leaves its manifest as it is.
func (source *VerificationSource) DamageIncrementalFile(t *testing.T, backupID uuid.UUID) {
	t.Helper()

	isDamaged := false
	source.rewriteStoredBackup(t, backupID, func(path string, content []byte) ([]byte, bool) {
		isIncrementalFile := strings.HasPrefix(path, "base/") && strings.Contains(path, "/INCREMENTAL.")
		if isDamaged || !isIncrementalFile || len(content) == 0 {
			return nil, false
		}

		isDamaged = true
		damaged := append([]byte(nil), content...)
		damaged[len(damaged)/2] ^= 0xFF

		return damaged, true
	})
}

// DamageMiddleWalSegment streams more WAL after the chain's tip and breaks the page header of a
// stored segment there, with stored segments on both sides of it.
func (source *VerificationSource) DamageMiddleWalSegment(t *testing.T) {
	t.Helper()

	source.streamPostFullSegments(t, source.conn, walArchiveSpec{Chain: source.chain, Count: 4})
	tip := source.chain[len(source.chain)-1]
	var segmentIDs []uuid.UUID
	source.App.QuerySQL(
		t,
		&segmentIDs,
		`SELECT id FROM backups_physical_wal_segments
		WHERE database_id = ? AND timeline_id = ? AND start_lsn >= ?::pg_lsn AND committed_at IS NOT NULL
		ORDER BY start_lsn`,
		source.Database.Id,
		tip.TimelineID,
		tip.StopLSN,
	)
	require.GreaterOrEqual(t, len(segmentIDs), 3, "too few WAL segments after the chain's tip")

	source.rewriteStoredWalSegment(t, segmentIDs[len(segmentIDs)/2], func(segment []byte) []byte {
		damaged := append([]byte(nil), segment...)
		clear(damaged[:2])

		return damaged
	})
}

func (source *VerificationSource) damageBackupFile(t *testing.T, backupID uuid.UUID, path string, damage func([]byte)) {
	t.Helper()

	rewrittenEntries := source.rewriteStoredBackup(t, backupID, func(entryPath string, content []byte) ([]byte, bool) {
		if entryPath != path {
			return nil, false
		}

		damaged := append([]byte(nil), content...)
		damage(damaged)

		return damaged, true
	})
	source.rewriteStoredManifest(t, backupID, rewrittenEntries)
}
