package physicaltest

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/testwait"
)

const physicalCopyDeliveryJobName = "backups_physical_copy_delivery"

// useTwoStorageList makes the next backup config save list an S3 storage as the primary storage and
// the team's local storage as the secondary one. The S3 storage is returned, so the test can make it
// unavailable while the local copies stay readable.
func (team *Team) useTwoStorageList(t *testing.T) apptest.StorageNamespace {
	t.Helper()

	primary := apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id)
	team.StorageList = []uuid.UUID{primary.StorageID, team.StorageID}
	return primary
}

func (team Team) waitForCopiesInEveryListedStorage(t *testing.T) {
	t.Helper()

	testwait.Until(t, "every backup and WAL range is stored in each listed storage", func(ctx context.Context) error {
		if err := team.App.RunJobPassWithContext(ctx, physicalCopyDeliveryJobName); err != nil {
			return err
		}

		for _, row := range slices.Concat(team.listChain(t), team.listBackups(t, "WAL")) {
			if row.Type != "WAL" && row.Status != "COMPLETED" {
				continue
			}
			for _, storageID := range team.getStorageList() {
				if !row.isStoredIn(storageID) {
					return fmt.Errorf("%s %s is not stored in %s: %+v", row.Type, row.ID, storageID, row.Copies)
				}
			}
		}
		return nil
	})
}

func (row backupRow) isStoredIn(storageID uuid.UUID) bool {
	return slices.Contains(row.Copies, backupCopy{StorageID: storageID, Status: "STORED"})
}
