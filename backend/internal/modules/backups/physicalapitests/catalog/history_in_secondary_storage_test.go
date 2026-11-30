package catalog_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
)

func TestPhysicalHistoryInSecondaryStorage(t *testing.T) {
	t.Parallel()

	t.Run("issues a token for a timeline 2 target when its history and wal lie only in the second storage",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			secondary := catalog.withSecondStorage(t)
			catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 1, Offset: 0x28, Age: 2 * time.Hour})
			secondary.seedPromotionHistory(t, promotionHistorySpec{})
			for _, segment := range []int{1, 2} {
				catalog.seedCascadeWal(t, cascadeWalSpec{Segment: segment, Age: time.Hour})
			}
			for _, segment := range []int{3, 4} {
				wal := secondary.seedCascadeWal(
					t,
					cascadeWalSpec{Segment: segment, TimelineID: 2, Age: 10 * time.Minute},
				)
				catalog.App.ExecuteSQL(
					t,
					"UPDATE backups_physical_wal_segments SET last_transaction_at=received_at WHERE id=?",
					wal.ID,
				)
			}

			response := catalog.call(t, catalogCall{
				Request: apptest.PhysicalPitrTokenRequest(
					catalog.DatabaseID,
					new(time.Now().UTC().Add(-30*time.Minute)),
				),
				Authorization: "Bearer " + catalog.Owner.Token,
				StatusCode:    http.StatusCreated,
			})

			require.Contains(t, string(response.Body), `"token"`)
		})
}

// withSecondStorage lists a second storage after the catalog's one and returns the catalog that seeds
// its artifacts there.
func (catalog *catalogFixture) withSecondStorage(t *testing.T) *catalogFixture {
	t.Helper()

	secondary := *catalog
	secondary.StorageID = catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
	catalog.saveStorageList(t, catalog.StorageID, secondary.StorageID)

	return &secondary
}
