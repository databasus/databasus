package verification_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
)

func TestPhysicalVerificationSourceCluster(t *testing.T) {
	t.Parallel()

	t.Run("claims major 17 for a manual verification of a backup of the closed 17 cluster", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		closedSourceClusterID := catalog.App.GetCurrentPhysicalSourceClusterID(t, catalog.Database.Id)
		closedFull := catalog.seedFull(t, catalog.at(0))
		catalog.seedSourceClusterWal(t, closedSourceClusterID, physicalWalSpec{
			Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4)),
		})
		catalog.adoptSourceCluster(t, "18", catalog.at(20))
		catalog.seedFull(t, catalog.at(30))
		catalog.startBackupVerification(t, closedFull.ID)

		agent, assignment := catalog.claimPhysical(t)

		require.NotNil(t, assignment.Database.PostgresqlPhysical)
		assert.Equal(t, "17", assignment.Database.PostgresqlPhysical.Version)
		requireStreamedSet(
			t,
			agent.streamVerification(assignment.VerificationID),
			restoreSetContent{FullID: closedFull.ID, IncrementalIDs: nil, WalSegments: nil},
		)
	})

	t.Run("claims major 18 and streams only the 18 set when the 18 cluster completed its first full",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			closedSourceClusterID := catalog.App.GetCurrentPhysicalSourceClusterID(t, catalog.Database.Id)
			catalog.seedFull(t, catalog.at(0))
			for _, segment := range []int{1, 2} {
				catalog.seedSourceClusterWal(t, closedSourceClusterID, physicalWalSpec{
					Segment:           segment,
					ReceivedAt:        catalog.at(5 * segment),
					LastTransactionAt: new(catalog.at(4 * segment)),
				})
			}
			currentSourceClusterID := catalog.adoptSourceCluster(t, "18", catalog.at(20))
			currentFull := catalog.seedFull(t, catalog.at(30))
			catalog.seedSourceClusterWal(t, currentSourceClusterID, physicalWalSpec{
				Segment: 1, ReceivedAt: catalog.at(35), LastTransactionAt: new(catalog.at(34)),
			})
			catalog.insertAutomaticVerification(t)

			agent, assignment := catalog.claimPhysical(t)
			stream := agent.streamVerification(assignment.VerificationID)

			require.NotNil(t, assignment.Database.PostgresqlPhysical)
			assert.Equal(t, "18", assignment.Database.PostgresqlPhysical.Version)
			requireStreamedSet(t, stream, restoreSetContent{
				FullID:         currentFull.ID,
				IncrementalIDs: nil,
				WalSegments:    []int{1},
			})
			requireWalOfSourceCluster(t, readTarEntries(t, stream.Body), currentSourceClusterID)
		})

	t.Run("streams the 17 set claimed with major 17 when the 18 cluster completes a full before the stream",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			closedSourceClusterID := catalog.App.GetCurrentPhysicalSourceClusterID(t, catalog.Database.Id)
			closedFull := catalog.seedFull(t, catalog.at(0))
			for _, segment := range []int{1, 2} {
				catalog.seedSourceClusterWal(t, closedSourceClusterID, physicalWalSpec{
					Segment:           segment,
					ReceivedAt:        catalog.at(5 * segment),
					LastTransactionAt: new(catalog.at(4 * segment)),
				})
			}
			currentSourceClusterID := catalog.adoptSourceCluster(t, "18", catalog.at(20))
			catalog.insertAutomaticVerification(t)
			agent, assignment := catalog.claimPhysical(t)
			catalog.seedFull(t, catalog.at(30))
			catalog.seedSourceClusterWal(t, currentSourceClusterID, physicalWalSpec{
				Segment: 1, ReceivedAt: catalog.at(35), LastTransactionAt: new(catalog.at(34)),
			})

			stream := agent.streamVerification(assignment.VerificationID)

			require.NotNil(t, assignment.Database.PostgresqlPhysical)
			assert.Equal(t, "17", assignment.Database.PostgresqlPhysical.Version)
			requireStreamedSet(t, stream, restoreSetContent{
				FullID:         closedFull.ID,
				IncrementalIDs: nil,
				WalSegments:    []int{1, 2},
			})
			requireWalOfSourceCluster(t, readTarEntries(t, stream.Body), closedSourceClusterID)
		})

	t.Run("streams only the second 17 cluster's set when the database moved from 17 to 18 and back to 17",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			firstSourceClusterID := catalog.App.GetCurrentPhysicalSourceClusterID(t, catalog.Database.Id)
			catalog.seedFull(t, catalog.at(0))
			for _, segment := range []int{1, 2} {
				catalog.seedSourceClusterWal(t, firstSourceClusterID, physicalWalSpec{
					Segment:           segment,
					ReceivedAt:        catalog.at(5 * segment),
					LastTransactionAt: new(catalog.at(4 * segment)),
				})
			}
			upgradedSourceClusterID := catalog.adoptSourceCluster(t, "18", catalog.at(20))
			catalog.seedFull(t, catalog.at(30))
			catalog.seedSourceClusterWal(t, upgradedSourceClusterID, physicalWalSpec{
				Segment: 1, ReceivedAt: catalog.at(35), LastTransactionAt: new(catalog.at(34)),
			})
			secondSourceClusterID := catalog.adoptSourceCluster(t, "17", catalog.at(40))
			secondFull := catalog.seedFull(t, catalog.at(50))
			for index, segment := range []int{1, 2} {
				catalog.seedSourceClusterWal(t, secondSourceClusterID, physicalWalSpec{
					Segment:           segment,
					ReceivedAt:        catalog.at(55 + 5*index),
					LastTransactionAt: new(catalog.at(54 + 5*index)),
				})
			}
			catalog.insertAutomaticVerification(t)

			agent, assignment := catalog.claimPhysical(t)
			stream := agent.streamVerification(assignment.VerificationID)

			require.NotNil(t, assignment.Database.PostgresqlPhysical)
			assert.Equal(t, "17", assignment.Database.PostgresqlPhysical.Version)
			requireStreamedSet(t, stream, restoreSetContent{
				FullID:         secondFull.ID,
				IncrementalIDs: nil,
				WalSegments:    []int{1, 2},
			})
			requireWalOfSourceCluster(t, readTarEntries(t, stream.Body), secondSourceClusterID)
		})
}

// adoptSourceCluster makes a new source cluster of postgresqlVersion current and records that major on
// the database, as an adoption does, so the assignment's major can only come from the set's cluster.
func (catalog physicalCatalog) adoptSourceCluster(
	t *testing.T,
	postgresqlVersion string,
	adoptedAt time.Time,
) uuid.UUID {
	t.Helper()
	sourceClusterID := catalog.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
		DatabaseID:        catalog.Database.Id,
		SystemIdentifier:  nil,
		PostgresqlVersion: postgresqlVersion,
		AdoptedAt:         adoptedAt,
	})
	catalog.App.ExecuteSQL(
		t,
		"UPDATE databases_postgresql_physical SET version = ? WHERE database_id = ?",
		postgresqlVersion,
		catalog.Database.Id,
	)

	return sourceClusterID
}

// seedSourceClusterWal stores a WAL segment whose content names its source cluster, because clusters
// of a dump and reload reuse the same WAL file names.
func (catalog physicalCatalog) seedSourceClusterWal(
	t *testing.T,
	sourceClusterID uuid.UUID,
	spec physicalWalSpec,
) apptest.PhysicalWalSegmentSeed {
	t.Helper()
	fileName := uuid.NewString() + ".zst"
	walFilename := fmt.Sprintf("0000000100000000%08X", spec.Segment)
	catalog.publish(t, fileName, []byte("stored WAL "+walFilename+" of "+sourceClusterID.String()))

	return catalog.App.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
		SourceClusterID:   sourceClusterID,
		DatabaseID:        catalog.Database.Id,
		StorageID:         catalog.StorageID,
		TimelineID:        1,
		FileName:          &fileName,
		WalFilename:       walFilename,
		StartLSN:          lsnAt(spec.Segment),
		EndLSN:            lsnAt(spec.Segment + 1),
		CompressedSizeMb:  16,
		ReceivedAt:        spec.ReceivedAt,
		LastTransactionAt: spec.LastTransactionAt,
	})
}

func requireWalOfSourceCluster(t *testing.T, entries map[string]string, sourceClusterID uuid.UUID) {
	t.Helper()
	for name, content := range entries {
		if !strings.HasPrefix(name, "wal/") {
			continue
		}

		require.True(t, strings.HasSuffix(content, " of "+sourceClusterID.String()), "%s holds %q", name, content)
	}
}
