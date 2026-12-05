package restoring_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
)

func TestPhysicalSourceClusterRestore(t *testing.T) {
	t.Parallel()

	t.Run("restores a target inside the closed source cluster from that cluster only", func(t *testing.T) {
		t.Parallel()
		upgraded := seedUpgradedCatalog(t)

		entries := upgraded.catalog.downloadRestore(t, restoreRequest{TargetTime: new(upgraded.timeline.at(8))})

		assert.Equal(t, upgraded.closedFull.ID.String(), entries["full/backup_manifest"])
		requireWalOfSourceCluster(t, entries, upgraded.closedSourceClusterID)
	})

	t.Run("restores a target after the new cluster's first full from the new cluster only", func(t *testing.T) {
		t.Parallel()
		upgraded := seedUpgradedCatalog(t)

		entries := upgraded.catalog.downloadRestore(t, restoreRequest{TargetTime: new(upgraded.timeline.at(37))})

		assert.Equal(t, upgraded.currentFull.ID.String(), entries["full/backup_manifest"])
		requireWalOfSourceCluster(t, entries, upgraded.currentSourceClusterID)
	})

	t.Run("restores a target equal to the end of the new cluster's first full", func(t *testing.T) {
		t.Parallel()
		upgraded := seedUpgradedCatalog(t)

		entries := upgraded.catalog.downloadRestore(t, restoreRequest{TargetTime: new(upgraded.timeline.at(30))})

		assert.Equal(t, upgraded.currentFull.ID.String(), entries["full/backup_manifest"])
		requireWalOfSourceCluster(t, entries, upgraded.currentSourceClusterID)
	})

	t.Run("refuses a target in the window between source clusters with target_time_unreachable", func(t *testing.T) {
		t.Parallel()
		upgraded := seedUpgradedCatalog(t)

		response := upgraded.catalog.call(t, catalogCall{
			Request: apptest.PhysicalPitrTokenRequest(
				upgraded.catalog.DatabaseID,
				new(upgraded.timeline.at(25)),
			),
			Authorization: "Bearer " + upgraded.catalog.Owner.Token,
			StatusCode:    http.StatusConflict,
		})

		assert.Contains(t, string(response.Body), `"code":"target_time_unreachable"`)
	})

	t.Run("ends the latest restore with the closed cluster's last WAL before the new cluster has a full",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			timeline := newRestoreTimeline()
			closedSourceClusterID := catalog.App.GetCurrentPhysicalSourceClusterID(t, catalog.DatabaseID)
			closedFull := catalog.seedRestoreFull(t, restoreFullSpec{StopLSN: lsnAt(1), CompletedAt: timeline.at(0)})
			for _, segment := range []int{1, 2, 3} {
				catalog.seedRestoreWal(t, restoreWalSpec{
					Segment: segment, ReceivedAt: timeline.at(5 * segment), SourceClusterID: closedSourceClusterID,
				})
			}
			catalog.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
				DatabaseID: catalog.DatabaseID, PostgresqlVersion: "18", AdoptedAt: timeline.at(20),
			})

			entries := catalog.downloadRestore(t, restoreRequest{})

			assertRestoreArtifacts(t, entries, closedFull.ID, nil, 1, 2, 3)
			requireWalOfSourceCluster(t, entries, closedSourceClusterID)
		})
}

type upgradedCatalog struct {
	catalog                *catalogFixture
	timeline               *restoreTimeline
	closedSourceClusterID  uuid.UUID
	currentSourceClusterID uuid.UUID
	closedFull             *apptest.PhysicalFullBackupSeed
	currentFull            *apptest.PhysicalFullBackupSeed
}

// seedUpgradedCatalog seeds a database whose closed source cluster has a full and WAL up to minute 15,
// and whose current source cluster, adopted at minute 20 after a dump and reload, restarts at the same
// WAL positions with a full at minute 30 and WAL after it.
func seedUpgradedCatalog(t *testing.T) upgradedCatalog {
	t.Helper()

	catalog := newCatalog(t)
	timeline := newRestoreTimeline()
	closedSourceClusterID := catalog.App.GetCurrentPhysicalSourceClusterID(t, catalog.DatabaseID)
	closedFull := catalog.seedRestoreFull(t, restoreFullSpec{StopLSN: lsnAt(1), CompletedAt: timeline.at(0)})
	for _, segment := range []int{1, 2, 3} {
		catalog.seedRestoreWal(t, restoreWalSpec{
			Segment: segment, ReceivedAt: timeline.at(5 * segment), SourceClusterID: closedSourceClusterID,
		})
	}

	currentSourceClusterID := catalog.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
		DatabaseID: catalog.DatabaseID, PostgresqlVersion: "18", AdoptedAt: timeline.at(20),
	})
	currentFull := catalog.seedRestoreFull(t, restoreFullSpec{StopLSN: lsnAt(1), CompletedAt: timeline.at(30)})
	for index, segment := range []int{1, 2} {
		catalog.seedRestoreWal(t, restoreWalSpec{
			Segment: segment, ReceivedAt: timeline.at(35 + 5*index), SourceClusterID: currentSourceClusterID,
		})
	}

	return upgradedCatalog{
		catalog: catalog, timeline: timeline,
		closedSourceClusterID: closedSourceClusterID, currentSourceClusterID: currentSourceClusterID,
		closedFull: closedFull, currentFull: currentFull,
	}
}

func requireWalOfSourceCluster(t *testing.T, entries map[string]string, sourceClusterID uuid.UUID) {
	t.Helper()

	walEntryCount := 0
	for name, content := range entries {
		if !strings.HasPrefix(name, "wal/") {
			continue
		}

		walEntryCount++
		require.True(t, strings.HasSuffix(content, " of "+sourceClusterID.String()), "%s holds %q", name, content)
	}
	require.Positive(t, walEntryCount)
}
