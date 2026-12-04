package restoring_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"testing"

	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/engines/postgresql/physical/recoveryscript"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestDownloadPhysicalRestoreSet(t *testing.T) {
	t.Parallel()

	t.Run("streams the 17 set of a latest token when the adopted 18 cluster completes a full before the download",
		func(t *testing.T) {
			t.Parallel()

			catalog := newCatalog(t)
			timeline := newRestoreTimeline()
			closedSourceClusterID := catalog.App.GetCurrentPhysicalSourceClusterID(t, catalog.DatabaseID)
			closedFull := catalog.seedRestoreFull(t, restoreFullSpec{StopLSN: lsnAt(1), CompletedAt: timeline.at(0)})
			catalog.seedRestoreWal(t, restoreWalSpec{
				Segment: 1, ReceivedAt: timeline.at(5), SourceClusterID: closedSourceClusterID,
			})
			catalog.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
				DatabaseID: catalog.DatabaseID, PostgresqlVersion: "18", AdoptedAt: timeline.at(10),
			})
			var token restoreTokenResponse
			catalog.call(t, catalogCall{
				Request:       apptest.PhysicalPitrTokenRequest(catalog.DatabaseID, nil),
				Authorization: "Bearer " + catalog.Owner.Token,
				StatusCode:    http.StatusCreated,
				Destination:   &token,
			})
			assert.Equal(t, apiclient.PostgresqlVersionN17, token.PostgresqlVersion)

			catalog.seedRestoreFull(t, restoreFullSpec{StopLSN: lsnAt(1), CompletedAt: timeline.at(20)})
			response := catalog.call(t, catalogCall{
				Request: apptest.PhysicalDownloadRequest(token.Token), StatusCode: http.StatusOK,
			})

			entries := readTarEntries(t, response.Body)
			assertRestoreArtifacts(t, entries, closedFull.ID, nil, 1)
			requireWalOfSourceCluster(t, entries, closedSourceClusterID)
		})

	t.Run("does not compress the restore stream when the client accepts gzip", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		full := createStreamableFullBackup(t, catalog)
		var token restoreTokenResponse
		catalog.call(t, catalogCall{
			Request:       apptest.PhysicalBackupTokenRequest(full.ID),
			Authorization: "Bearer " + catalog.Owner.Token,
			StatusCode:    http.StatusCreated,
			Destination:   &token,
		})

		response, err := catalog.App.NewClient(t).DownloadPhysicalRestoreSetWithResponse(
			t.Context(), &apiclient.DownloadPhysicalRestoreSetParams{Token: token.Token},
			apptest.WithAcceptEncoding("gzip"),
		)
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, response.StatusCode())
		assert.False(t, response.HTTPResponse.Uncompressed)
		require.Empty(t, response.HTTPResponse.Header.Get("Content-Encoding"))
		assert.Equal(t, "application/x-tar", response.HTTPResponse.Header.Get("Content-Type"))
		assert.Contains(
			t,
			response.HTTPResponse.Header.Get("Content-Disposition"),
			"restore-"+catalog.DatabaseID.String()+".tar",
		)

		entries := readTarEntries(t, response.Body)
		require.Contains(t, entries, "full/base.tar.zst")
		assert.Equal(t, `{"PostgreSQL-Backup-Manifest-Version":2}`, entries["full/backup_manifest"])
		assert.Contains(t, entries["MANIFEST.sha256"], sha256Hex(entries["full/base.tar.zst"])+"  full/base.tar.zst")

		decoder, err := zstd.NewReader(nil)
		require.NoError(t, err)
		defer decoder.Close()
		backupArchive, err := decoder.DecodeAll([]byte(entries["full/base.tar.zst"]), nil)
		require.NoError(t, err)

		assert.Equal(
			t,
			map[string]string{"PG_VERSION": "17\n", "base/1/1259": "heap-bytes"},
			readTarEntries(t, backupArchive),
		)
	})
}

func TestGetRecoveryScript(t *testing.T) {
	t.Parallel()

	t.Run("serves the engine's recovery script byte for byte", func(t *testing.T) {
		t.Parallel()

		client := apptest.New(t).NewClient(t)

		scriptResponse, err := client.GetRecoveryScriptWithResponse(
			t.Context(),
			apptest.WithAcceptEncoding("identity"),
		)
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, scriptResponse.StatusCode())
		assert.Equal(t, recoveryscript.GetRecoveryScript(), string(scriptResponse.Body))
	})

	t.Run("compresses the script when the client accepts gzip", func(t *testing.T) {
		t.Parallel()

		client := apptest.New(t).NewClient(t)

		identityResponse, err := client.GetRecoveryScriptWithResponse(
			t.Context(),
			apptest.WithAcceptEncoding("identity"),
		)
		require.NoError(t, err)
		gzipResponse, err := client.GetRecoveryScriptWithResponse(t.Context(), apptest.WithAcceptEncoding("gzip"))
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, identityResponse.StatusCode())
		require.Empty(t, identityResponse.HTTPResponse.Header.Get("Content-Encoding"))
		require.NotEmpty(t, identityResponse.Body)
		require.Equal(t, http.StatusOK, gzipResponse.StatusCode())
		require.Equal(t, "gzip", gzipResponse.HTTPResponse.Header.Get("Content-Encoding"))
		assert.Contains(t, gzipResponse.HTTPResponse.Header.Values("Vary"), "Accept-Encoding")

		decoder, err := gzip.NewReader(bytes.NewReader(gzipResponse.Body))
		require.NoError(t, err)
		decompressedScript, err := io.ReadAll(decoder)
		require.NoError(t, err)

		assert.Equal(t, identityResponse.Body, decompressedScript)
	})
}
