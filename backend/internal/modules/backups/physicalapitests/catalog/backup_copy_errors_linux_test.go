package catalog_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/app/apptest"
)

func TestPhysicalBackupCopyErrors(t *testing.T) {
	t.Parallel()

	t.Run("keeps the access key and the signed address of a refusal out of the list and the log", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		catalog.Second.SetEndpoint(t, catalog.Owner, apptest.StartSignedRefusal(t))
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive refused by the provider"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})

		failedCopy := catalog.deliverCopyUntil(t, full.Copies, catalog.Second.StorageID, "FAILING")

		assert.NotEmpty(t, failedCopy.LastError)
		listed := catalog.call(t, catalogCall{
			Request:      apptest.PhysicalListRequest(catalog.DatabaseID, ""),
			SessionToken: catalog.Owner.Token,
			StatusCode:   http.StatusOK,
			Destination:  nil,
		})
		assert.Equal(t, "FAILING", catalog.getListedCopyStatus(t, full.Copies.ArtifactID, catalog.Second.StorageID))

		apptest.CheckCopyFailure(t, apptest.CopyFailure{
			Operation: "physical backup copy failed", ID: full.Copies.ArtifactID.String(),
			LastError: failedCopy.LastError, Response: listed.Body,
			ReadLogs: func() string { return catalog.readApplicationLogs(t) },
		})
	})
}
