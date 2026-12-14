package walstreaming_test

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/crypto"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestPhysicalTimelineHistoryConcurrency(t *testing.T) {
	t.Parallel()

	t.Run("publishes one encrypted history when full completion races the receiver", func(t *testing.T) {
		t.Parallel()

		_, standby := containers.StartPhysicalPrimaryWithStandby(t, "postgres:17")
		observer := historyObserver{Handler: slog.DiscardHandler, events: make(chan string, 1024)}
		team := newWalTeam(t, walTeamSpec{SourceEndpoint: &standby, LogSink: observer})
		source := team.openSource(t)

		var isPromoted bool
		require.NoError(t, source.QueryRow(t.Context(), "SELECT pg_promote()").Scan(&isPromoted))
		require.True(t, isPromoted)

		engineTeam := enginetest.Team{App: team.App, Owner: team.Owner}
		user := engineTeam.CreateLimitedUser(t, team.Database)
		settings, err := team.Database.Settings.AsPostgresqlPhysicalSettings()
		require.NoError(t, err)
		settings.Username = user.Username
		settings.Password = &user.Password
		team.Database = engineTeam.UpdateDatabaseSettings(t, team.Database, settings)

		barrier := team.App.HoldLocalWrites(t, apptest.AfterRegistration, "-HIST-")
		historyPath := team.App.GetWalQueueFilePath(team.Database.Id, "00000002.history")
		require.NoError(t, os.MkdirAll(filepath.Dir(historyPath), 0o700))
		require.NoError(t, os.WriteFile(historyPath, []byte("notification only\n"), 0o600))

		engineTeam.EnableBackups(t, team.Database.Id, team.StorageID, apiclient.BackupEncryptionENCRYPTED)
		attempts := []string{barrier.Wait(t), barrier.Wait(t)}
		barrier.Release()
		team.App.WaitForPhysicalBackups(t)
		testwait.Until(t, "the receiver acknowledges the concurrent history winner", func(context.Context) error {
			if _, err := os.Stat(historyPath); !os.IsNotExist(err) {
				return fmt.Errorf("notification is still present")
			}

			return nil
		})

		observer.RequireNoFailures(t)

		histories := team.getPublishedHistory(t)
		require.Len(t, histories, 1)

		require.NotEqual(t, attempts[0], attempts[1])
		assert.Contains(t, attempts, histories[0].FileName)

		storedHistory, err := os.ReadFile(team.App.GetLocalStorageFilePath(histories[0].FileName))
		require.NoError(t, err)
		assert.True(t, crypto.IsEncryptedStreamStart(storedHistory))

		rotateWal(t, source)
		rotateWal(t, source)
		testwait.Until(t, "archived WAL extends the promoted full", func(context.Context) error {
			var hasReplay bool
			team.App.QuerySQL(
				t,
				&hasReplay,
				`SELECT EXISTS(SELECT 1 FROM backups_physical b JOIN backups_physical_wal_segments w
    ON w.database_id=b.database_id AND w.timeline_id=b.timeline_id WHERE b.database_id=? AND b.status='COMPLETED'
    AND w.start_lsn<=b.stop_lsn AND w.end_lsn>b.stop_lsn AND w.committed_at IS NOT NULL)`,
				team.Database.Id,
			)
			if !hasReplay {
				return fmt.Errorf("no committed WAL beyond the full")
			}

			return nil
		})

		var token struct {
			Token string `json:"token"`
		}
		team.call(t, apptest.PhysicalPitrTokenRequest(team.Database.Id, nil), http.StatusCreated, &token)

		status, bundle := team.App.CallPhysicalAPI(t, apptest.Session{}, apptest.PhysicalDownloadRequest(token.Token))
		require.Equal(t, http.StatusOK, status, "%s", bundle)

		reader := tar.NewReader(bytes.NewReader(bundle))
		var historyBody []byte

		for {
			header, err := reader.Next()
			if errors.Is(err, io.EOF) {
				break
			}

			require.NoError(t, err)

			if header.Name == "wal/00000002.history" {
				historyBody, err = io.ReadAll(reader)
				require.NoError(t, err)
			}
		}

		var sourceHistory []byte
		require.NoError(
			t,
			source.QueryRow(t.Context(), "SELECT pg_read_binary_file('pg_wal/00000002.history')").Scan(&sourceHistory),
		)
		require.Equal(t, sourceHistory, historyBody)

		for _, attempt := range attempts {
			if attempt == histories[0].FileName {
				continue
			}

			testwait.Until(t, "cleanup removes the losing history artifact", func(context.Context) error {
				team.App.RunJobPass(t, "storage_file_deletion")

				if _, err := os.Stat(team.App.GetLocalStorageFilePath(attempt)); !os.IsNotExist(err) {
					return fmt.Errorf("losing file remains: %s", attempt)
				}

				return nil
			})
		}

		assert.Equal(t, []string{histories[0].FileName},
			team.App.ListLocalStorageFiles(t, team.Database.Id.String()+"-HIST-"))
	})
}
