package backups_test

import (
	"archive/tar"
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/modules/storages"
)

// holdRestoreStream starts the download of a restore set of a FULL too large to fit the connection's
// buffers and never reads it, so the stream stays running until the test ends.
func (physical physicalStorageList) holdRestoreStream(t *testing.T) {
	t.Helper()

	largeHeap := make([]byte, 32*1024*1024)
	_, err := rand.Read(largeHeap)
	require.NoError(t, err)

	archive := compressTar(t, map[string][]byte{"PG_VERSION": []byte("17\n"), "base/1/1259": largeHeap})
	full := physical.tm.app.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
		DatabaseID: physical.DatabaseID, StorageID: physical.StorageID, TimelineID: 1, Status: "COMPLETED",
		FileName: new("streamed-full-" + uuid.NewString()),
		StartLSN: new(physicalSegmentLSN(0)), StopLSN: new(physicalSegmentLSN(1)),
		BackupSizeMb: new(float64(len(archive)) / (1024 * 1024)),
	})
	physical.tm.app.PublishStorageFile(t,
		storages.StoredFileReference{StorageID: physical.StorageID, FileName: *full.FileName},
		bytes.NewReader(archive))
	physical.tm.app.PublishStorageFile(t,
		storages.StoredFileReference{StorageID: physical.StorageID, FileName: *full.FileName + ".manifest"},
		bytes.NewReader([]byte(`{"PostgreSQL-Backup-Manifest-Version":2}`)))

	statusCode, body := physical.tm.app.CallPhysicalAPI(
		t,
		physical.tm.owner,
		apptest.PhysicalBackupTokenRequest(full.ID),
	)
	require.Equal(t, http.StatusCreated, statusCode, "%s", body)
	var issuedToken struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(body, &issuedToken))

	response := physical.tm.app.OpenPhysicalAPI(
		t,
		apptest.Session{},
		apptest.PhysicalDownloadRequest(issuedToken.Token),
	)
	t.Cleanup(func() { _ = response.Body.Close() })
	require.Equal(t, http.StatusOK, response.StatusCode)
}

func compressTar(t *testing.T, files map[string][]byte) []byte {
	t.Helper()

	var rawTar bytes.Buffer
	tarWriter := tar.NewWriter(&rawTar)
	for name, content := range files {
		require.NoError(t, tarWriter.WriteHeader(&tar.Header{
			Name: name, Mode: 0o600, Size: int64(len(content)), Typeflag: tar.TypeReg,
		}))
		_, err := tarWriter.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, tarWriter.Close())

	var compressed bytes.Buffer
	encoder, err := zstd.NewWriter(&compressed)
	require.NoError(t, err)
	_, err = encoder.Write(rawTar.Bytes())
	require.NoError(t, err)
	require.NoError(t, encoder.Close())

	return compressed.Bytes()
}
