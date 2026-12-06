package catalog_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"databasus-backend/internal/app/apptest"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/testwait"
	physicalcatalog "databasus-backend/internal/modules/backups/internal/physical/catalog"
)

func TestPhysicalSourceClusterCatalog(t *testing.T) {
	t.Parallel()

	t.Run("keeps WAL and history of two source clusters at one position and splits the ranges", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		receivedAt := time.Now().UTC().Add(-time.Hour)
		closedSourceClusterID := catalog.App.GetCurrentPhysicalSourceClusterID(t, catalog.DatabaseID)
		catalog.insertContiguousWal(t, contiguousWalSpec{
			TimelineID: 1, FirstSegmentNo: 2, Count: 2, FirstReceivedAt: receivedAt,
		})
		catalog.App.InsertPhysicalWalHistoryFile(t, apptest.PhysicalWalHistoryFileSeed{
			DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, TimelineID: 2,
			FileName: "closed.history.zst", HistoryFilename: "00000002.history",
		})
		currentSourceClusterID := catalog.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
			DatabaseID: catalog.DatabaseID, PostgresqlVersion: "18", AdoptedAt: receivedAt.Add(5 * time.Minute),
		})

		catalog.insertContiguousWal(t, contiguousWalSpec{
			TimelineID: 1, FirstSegmentNo: 2, Count: 3, FirstReceivedAt: receivedAt.Add(10 * time.Minute),
		})
		catalog.App.InsertPhysicalWalHistoryFile(t, apptest.PhysicalWalHistoryFileSeed{
			DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, TimelineID: 2,
			FileName: "current.history.zst", HistoryFilename: "00000002.history",
		})

		page := getBackups(t, catalog, "?type=WAL")
		require.Len(t, page.Backups, 2)
		closedRange, currentRange := page.Backups[1], page.Backups[0]
		assert.Equal(t, fixtureLSN(2*segmentBytes).String(), closedRange.StartLSN)
		assert.Equal(t, fixtureLSN(4*segmentBytes).String(), closedRange.StopLSN)
		assert.Equal(t, 2, *closedRange.WalSegmentsCount)
		assert.Equal(t, fixtureLSN(2*segmentBytes).String(), currentRange.StartLSN)
		assert.Equal(t, fixtureLSN(5*segmentBytes).String(), currentRange.StopLSN)
		assert.Equal(t, 3, *currentRange.WalSegmentsCount)
		assert.False(t, currentRange.HasGapBefore, "a new source cluster does not follow a gap")
		var historySourceClusterIDs []uuid.UUID
		catalog.App.QuerySQL(t, &historySourceClusterIDs, `SELECT source_cluster_id
			FROM backups_physical_wal_history_files WHERE database_id = ? AND timeline_id = 2`, catalog.DatabaseID)
		assert.ElementsMatch(t, []uuid.UUID{closedSourceClusterID, currentSourceClusterID}, historySourceClusterIDs)
	})

	t.Run("splits the WAL ranges at an upgrade when the new cluster continues at the same position",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			receivedAt := time.Now().UTC().Add(-time.Hour)
			catalog.insertContiguousWal(t, contiguousWalSpec{
				TimelineID: 1, FirstSegmentNo: 2, Count: 2, FirstReceivedAt: receivedAt,
			})
			catalog.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
				DatabaseID: catalog.DatabaseID, PostgresqlVersion: "18", AdoptedAt: receivedAt.Add(5 * time.Minute),
			})

			catalog.insertContiguousWal(t, contiguousWalSpec{
				TimelineID: 1, FirstSegmentNo: 4, Count: 2, FirstReceivedAt: receivedAt.Add(10 * time.Minute),
			})

			page := getBackups(t, catalog, "?type=WAL")
			require.Len(t, page.Backups, 2)
			closedRange, currentRange := page.Backups[1], page.Backups[0]
			assert.Equal(t, fixtureLSN(4*segmentBytes).String(), closedRange.StopLSN)
			assert.Equal(t, 2, *closedRange.WalSegmentsCount)
			assert.Equal(t, fixtureLSN(4*segmentBytes).String(), currentRange.StartLSN)
			assert.Equal(t, 2, *currentRange.WalSegmentsCount)
			assert.False(t, currentRange.HasGapBefore, "a new source cluster does not follow a gap")
		})

	t.Run("adds a new range and keeps the closed range when the new cluster commits its first segment",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			receivedAt := time.Now().UTC().Add(-time.Hour)
			catalog.insertContiguousWal(t, contiguousWalSpec{
				TimelineID: 1, FirstSegmentNo: 2, Count: 2, FirstReceivedAt: receivedAt,
			})
			catalog.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
				DatabaseID: catalog.DatabaseID, PostgresqlVersion: "18", AdoptedAt: receivedAt.Add(5 * time.Minute),
			})
			pageBeforeCommit := getBackups(t, catalog, "?type=WAL")
			require.Len(t, pageBeforeCommit.Backups, 1)
			closedRangeBeforeCommit := pageBeforeCommit.Backups[0]

			catalog.insertContiguousWal(t, contiguousWalSpec{
				TimelineID: 1, FirstSegmentNo: 4, Count: 1, FirstReceivedAt: receivedAt.Add(10 * time.Minute),
			})

			pageAfterCommit := getBackups(t, catalog, "?type=WAL")
			require.Len(t, pageAfterCommit.Backups, 2)
			closedRangeAfterCommit, currentRange := pageAfterCommit.Backups[1], pageAfterCommit.Backups[0]
			assert.Equal(t, closedRangeBeforeCommit.ID, closedRangeAfterCommit.ID)
			assert.Equal(t, 2, *closedRangeBeforeCommit.WalSegmentsCount)
			assert.Equal(t, 2, *closedRangeAfterCommit.WalSegmentsCount)
			assert.Equal(t, closedRangeBeforeCommit.StopLSN, closedRangeAfterCommit.StopLSN)
			assert.Equal(t, fixtureLSN(4*segmentBytes).String(), currentRange.StartLSN)
			assert.Equal(t, 1, *currentRange.WalSegmentsCount)
		})

	t.Run("creates one first source cluster when two requests need it at once", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		databaseIDs := make([]uuid.UUID, 0, 20)
		for range cap(databaseIDs) {
			databaseIDs = append(databaseIDs, catalog.App.InsertPhysicalDatabase(t, catalog.WorkspaceID))
		}

		createdSourceClusterIDs := createFirstSourceClustersAtOnce(t, catalog.App, databaseIDs)

		for _, databaseID := range databaseIDs {
			bothSourceClusterIDs := createdSourceClusterIDs[databaseID]
			assert.Equal(t, bothSourceClusterIDs[0], bothSourceClusterIDs[1])
			var storedSourceClusterIDs []uuid.UUID
			catalog.App.QuerySQL(t, &storedSourceClusterIDs,
				`SELECT id FROM backups_physical_source_clusters WHERE database_id = ?`, databaseID)
			assert.Equal(t, []uuid.UUID{bothSourceClusterIDs[0]}, storedSourceClusterIDs)
		}
	})

	t.Run("removes the expired chain and WAL of the closed source cluster and keeps the new cluster's",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCleanerCatalog(t)
			configureRetentionSchedule(&catalog.Config)
			catalog.Config.Retention.ChainsCount = 1
			closedFull := catalog.seedChainFull(t, chainFullSpec{StartSegment: 0, AgeHours: 12})
			closedWal := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 1, Age: 60 * time.Hour})
			catalog.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
				DatabaseID: catalog.DatabaseID, PostgresqlVersion: "18",
			})
			currentOlderFull := catalog.seedChainFull(t, chainFullSpec{StartSegment: 0, AgeHours: 3})
			currentWal := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 1, Age: 50 * time.Hour})
			currentActiveFull := catalog.seedChainFull(t, chainFullSpec{StartSegment: 4, AgeHours: 0})

			catalog.clean(t, "CHAINS")

			assert.False(t, catalog.fullExists(t, closedFull.ID))
			catalog.assertWalGone(t, closedWal.ID)
			assert.True(t, catalog.fullExists(t, currentOlderFull.ID))
			assert.True(t, catalog.fullExists(t, currentActiveFull.ID))
			catalog.assertWalPresent(t, currentWal.ID)
		})

	t.Run("has no extendable chain while the newest completed full belongs to the closed source cluster",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			catalog.seedCascadeFull(t, cascadeFullSpec{})
			catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 1})

			catalog.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
				DatabaseID: catalog.DatabaseID, PostgresqlVersion: "18",
			})

			catalog.triggerIncremental(t, http.StatusConflict)
		})
}

// createFirstSourceClustersAtOnce asks for the current source cluster of each database, which has none,
// from a first backup and from a first WAL session at once. The backup locks the database row inside
// its start transaction before it creates the cluster, as BackupLifecycle.Start does. The WAL session
// goes through SourceClusters.GetCurrent and starts while the backup holds that lock, so the backup
// creates its cluster only after the WAL session waits on the database.
func createFirstSourceClustersAtOnce(
	t *testing.T,
	testApp *apptest.App,
	databaseIDs []uuid.UUID,
) map[uuid.UUID][2]uuid.UUID {
	t.Helper()

	createdSourceClusterIDs := make(map[uuid.UUID][2]uuid.UUID, len(databaseIDs))
	testApp.RunOnDatabase(t, func(ctx context.Context, db *gorm.DB) error {
		repository := physicalcatalog.NewSourceClusterRepository(db)
		transactor := database.NewTransactor(db)
		sourceClusters := physicalcatalog.NewSourceClusters(physicalcatalog.SourceClustersDeps{
			Repository: repository,
			Databases:  testApp.GetDatabasesModule(),
			Transactor: transactor,
			Clock:      clock.NewSystem(),
		})

		for _, databaseID := range databaseIDs {
			identity := physicalcatalog.SourceClusterIdentity{
				DatabaseID: databaseID, SystemIdentifier: nil, PostgresqlVersion: pgshared.Version17,
				WalSegmentSizeBytes: nil,
			}

			var sourceClusterIDs [2]uuid.UUID
			walSessionError := make(chan error, 1)
			backupError := transactor.Transaction(ctx, func(backupCtx context.Context) error {
				var backupConnectionID int
				if err := database.Conn(backupCtx, db).
					Raw(`SELECT pg_backend_pid()`).
					Scan(&backupConnectionID).
					Error; err != nil {
					return err
				}

				if err := database.Conn(backupCtx, db).Exec(
					`SELECT id FROM databases WHERE id = ? FOR UPDATE`, databaseID,
				).Error; err != nil {
					return err
				}

				go func() {
					sourceCluster, err := sourceClusters.GetCurrent(ctx, databaseID)
					if err == nil {
						sourceClusterIDs[1] = sourceCluster.ID
					}

					walSessionError <- err
				}()

				testwait.Until(t, "the WAL session waits for the locked database", func(ctx context.Context) error {
					var waitingConnectionsCount int
					if err := db.WithContext(ctx).Raw(
						`SELECT count(*) FROM pg_stat_activity WHERE ? = ANY(pg_blocking_pids(pid))`,
						backupConnectionID,
					).Scan(&waitingConnectionsCount).Error; err != nil {
						return err
					}

					if waitingConnectionsCount == 0 {
						return errors.New("no connection waits for the backup yet")
					}

					return nil
				})

				sourceCluster, err := repository.GetOrCreateCurrent(backupCtx, identity, time.Now().UTC())
				if err != nil {
					return err
				}

				sourceClusterIDs[0] = sourceCluster.ID

				return nil
			})
			if backupError != nil {
				return backupError
			}

			if err := <-walSessionError; err != nil {
				return err
			}

			createdSourceClusterIDs[databaseID] = sourceClusterIDs
		}

		return nil
	})

	return createdSourceClusterIDs
}
