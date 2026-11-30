package catalog_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/testwait"
)

var errCopyFailureNotLogged = errors.New("the copy failure is not logged yet")

func TestPhysicalBackupCopyErrors(t *testing.T) {
	t.Parallel()

	t.Run("keeps the access key and the signed address of a refusal out of the list and the log", func(t *testing.T) {
		t.Parallel()
		const accessKey = "AKIACOPYACCESSKEY"
		const signature = "physicalCopySignatureValue"

		catalog := newCopyDeliveryCatalog(t)
		signingProvider := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			response.Header().Set("Content-Type", "application/xml")
			response.WriteHeader(http.StatusForbidden)
			_, _ = response.Write([]byte(`<Error><Code>AccessDenied</Code><Message>denied ` +
				`https://bucket.example.com/backup?X-Amz-Credential=` + accessKey +
				`%2F20261128%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Signature=` + signature + `</Message></Error>`))
		}))
		t.Cleanup(signingProvider.Close)
		catalog.Second.SetEndpoint(t, catalog.Owner, signingProvider.URL)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive refused by the provider"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})

		failedCopy := catalog.deliverCopyUntil(t, full.Copies, catalog.Second.StorageID, "FAILING")

		assert.NotEmpty(t, failedCopy.LastError)
		assert.NotContains(t, failedCopy.LastError, accessKey)
		assert.NotContains(t, failedCopy.LastError, signature)
		listed := catalog.call(t, catalogCall{
			Request:       apptest.PhysicalListRequest(catalog.DatabaseID, ""),
			Authorization: "Bearer " + catalog.Owner.Token,
			StatusCode:    http.StatusOK,
			Destination:   nil,
		})
		assert.NotContains(t, string(listed.Body), accessKey)
		assert.NotContains(t, string(listed.Body), signature)
		assert.Equal(t, "FAILING", catalog.getListedCopyStatus(t, full.Copies.ArtifactID, catalog.Second.StorageID))
		testwait.Until(t, "the copy failure is logged", func(context.Context) error {
			if !strings.Contains(catalog.readApplicationLogs(t), "physical backup copy failed") {
				return errCopyFailureNotLogged
			}

			return nil
		})
		applicationLogs := catalog.readApplicationLogs(t)
		assert.Contains(t, applicationLogs, "Access Denied")
		assert.NotContains(t, applicationLogs, accessKey)
		assert.NotContains(t, applicationLogs, signature)
	})
}
