package pipeline

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sqliteengine "databasus-backend/internal/engines/sqlite"
	"databasus-backend/internal/lib/sshclient"
	"databasus-backend/internal/modules/backups/internal/runcontext"
	"databasus-backend/internal/modules/databases"
)

func TestSqliteBackupDuringSshHandshake(t *testing.T) {
	t.Parallel()

	t.Run("fails with the time limit message at once while the SSH server does not answer", func(t *testing.T) {
		t.Parallel()

		backupPipeline := newTestPipeline(t, newDiscardingStorage())
		backupPipeline.engines = map[databases.Type]logicalEngine{
			databases.TypeSqlite: &sqliteEngine{
				databases:    silentSqliteDatabase{silentServerPort: startSilentServer(t)},
				readerBuilds: sqliteengine.ReaderBuilds{Dir: t.TempDir()},
			},
		}
		backupSpec := newTestBackupSpec()
		backupSpec.DatabaseType = databases.TypeSqlite
		runCtx, _, release := runcontext.New(t.Context(), runcontext.Limits{
			Shutdown:  runcontext.ErrBackupShutdown,
			Timeout:   runcontext.ErrBackupTimeout,
			TimeLimit: 500 * time.Millisecond,
		})
		defer release()
		startedAt := time.Now()

		_, err := backupPipeline.RunBackup(runCtx, backupSpec)

		require.Error(t, err)
		assert.Equal(t, "backup exceeded the time limit of 23 hours", err.Error())
		assert.Less(t, time.Since(startedAt), 10*time.Second)
	})
}

// silentSqliteDatabase is a SQLite database whose SSH server accepts the connection and never
// answers. The engine reads only the SQLite settings.
type silentSqliteDatabase struct {
	connectionSettingsReader

	silentServerPort int
}

func (d silentSqliteDatabase) GetSqliteConnectionSettings(
	_ context.Context,
	databaseID uuid.UUID,
) (databases.SqliteConnectionSettings, error) {
	return databases.SqliteConnectionSettings{
		DatabaseID: databaseID,
		Engine: sqliteengine.Settings{
			SSH: sshclient.Settings{
				Host:                 "127.0.0.1",
				Port:                 d.silentServerPort,
				Username:             "owner",
				AuthType:             sshclient.AuthTypePassword,
				Password:             "password",
				PrivateKey:           "",
				PrivateKeyPassphrase: "",
			},
			FilePath: "/srv/app.db",
		},
	}, nil
}

// startSilentServer accepts TCP connections and never answers, as an SSH server that hangs after the
// connection, and returns its port.
func startSilentServer(t *testing.T) int {
	t.Helper()

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		for {
			connection, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}

			t.Cleanup(func() { _ = connection.Close() })
		}
	}()

	listenerAddress, isTCPAddress := listener.Addr().(*net.TCPAddr)
	require.True(t, isTCPAddress)

	return listenerAddress.Port
}
