package restoring_test

import (
	"crypto/rand"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestRemovePhysicalBackupStorage(t *testing.T) {
	t.Parallel()

	t.Run("returns 409 in_use to a removal while a restore set of the database downloads", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, catalog.StorageID, secondStorageID)
		catalog.holdRestoreStream(t)

		response := catalog.trySaveStorageList(t, secondStorageID)

		require.Equal(t, http.StatusConflict, response.StatusCode(), "%s", response.Body)
		require.NotNil(t, response.ApplicationproblemJSON409)
		assert.Equal(t, apiclient.ProblemCodeInUse, response.ApplicationproblemJSON409.Code)
		assert.Equal(t, []uuid.UUID{catalog.StorageID, secondStorageID},
			apptest.GetStorageIDs(apptest.GetBackupConfig(t, catalog.Owner, catalog.DatabaseID)))
	})

	t.Run("lets a removal through and serves no removed full when a restore token was issued but no stream started",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
			catalog.saveStorageList(t, catalog.StorageID, secondStorageID)
			full := createStreamableFullBackup(t, catalog)
			token := catalog.issueBackupToken(t, full.ID)

			catalog.saveStorageList(t, secondStorageID)

			stream := catalog.downloadRestoreSet(t, token)
			require.NoError(t, stream.Err)
			assert.Equal(t, http.StatusNotFound, stream.StatusCode, "%s", stream.Body)
			assert.NotContains(t, string(stream.Body), "heap-bytes")
		})

	t.Run("refuses the removal and streams the full set, or saves it and serves no full kept only in B, "+
		"when both start at once", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, catalog.StorageID, secondStorageID)
		largeHeap := make([]byte, 32*1024*1024)
		_, err := rand.Read(largeHeap)
		require.NoError(t, err)
		fullOnlyInB := catalog.insertStreamableFull(t, secondStorageID,
			map[string]string{"PG_VERSION": "17\n", "base/1/1259": string(largeHeap)})
		token := catalog.issueBackupToken(t, fullOnlyInB.ID)
		removalOfB := catalog.newStorageListInput(t, catalog.StorageID)

		var waitGroup sync.WaitGroup
		var stream restoreSetStream
		waitGroup.Go(func() {
			stream = catalog.downloadRestoreSet(t, token)
		})
		saved := catalog.sendStorageList(t, removalOfB)
		saveAnsweredAt := time.Now()
		waitGroup.Wait()

		require.NoError(t, stream.Err)
		require.Contains(t, []int{http.StatusOK, http.StatusConflict}, saved.StatusCode(), "%s", saved.Body)
		if saved.StatusCode() == http.StatusConflict {
			require.NotNil(t, saved.ApplicationproblemJSON409)
			assert.Equal(t, apiclient.ProblemCodeInUse, saved.ApplicationproblemJSON409.Code)
			require.Equal(t, http.StatusOK, stream.StatusCode, "%s", stream.Body)
			entries := readTarEntries(t, stream.Body)
			assert.Contains(
				t,
				entries["MANIFEST.sha256"],
				sha256Hex(entries["full/base.tar.zst"])+"  full/base.tar.zst",
			)
			assert.Equal(t, `{"PostgreSQL-Backup-Manifest-Version":2}`, entries["full/backup_manifest"])

			return
		}

		// A running stream refuses the removal, so a saved removal and a served full mean the server
		// finished the stream before the save. Its headers then arrived before the save's answer;
		// the client may still drain the body after it.
		if stream.StatusCode == http.StatusOK {
			assert.True(t, stream.RespondedAt.Before(saveAnsweredAt),
				"the stream served the full kept only in B while the removal of B was saved")

			return
		}

		assert.Equal(t, http.StatusNotFound, stream.StatusCode, "%s", stream.Body)
		assert.NotContains(t, string(stream.Body), "full/base.tar.zst")
	})
}

// restoreSetStream is what a download of a restore set returned: its status and the whole body, or
// the error that ended the request, and when its headers arrived.
type restoreSetStream struct {
	StatusCode  int
	Body        []byte
	Err         error
	RespondedAt time.Time
}

func (catalog *catalogFixture) downloadRestoreSet(t *testing.T, token string) restoreSetStream {
	t.Helper()

	response, err := apptest.PhysicalDownloadRequest(token)(t.Context(), catalog.App.NewSessionClient(t, ""))
	if err != nil {
		return restoreSetStream{StatusCode: 0, Body: nil, Err: err, RespondedAt: time.Now()}
	}
	respondedAt := time.Now()
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)

	return restoreSetStream{StatusCode: response.StatusCode, Body: body, Err: err, RespondedAt: respondedAt}
}

func (catalog *catalogFixture) issueBackupToken(t *testing.T, backupID uuid.UUID) string {
	t.Helper()

	var token restoreTokenResponse
	catalog.call(t, catalogCall{
		Request:       apptest.PhysicalBackupTokenRequest(backupID),
		Authorization: "Bearer " + catalog.Owner.Token,
		StatusCode:    http.StatusCreated,
		Destination:   &token,
	})

	return token.Token
}
