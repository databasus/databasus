package pipeline

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	filesengine "databasus-backend/internal/engines/files"
	"databasus-backend/internal/lib/sshclient"
	"databasus-backend/internal/modules/backups/internal/runcontext"
	"databasus-backend/internal/modules/databases"
)

func TestFilesBackupDuringSshHandshake(t *testing.T) {
	t.Parallel()

	t.Run("fails with the time limit message at once while the SSH server does not answer", func(t *testing.T) {
		t.Parallel()

		backupPipeline := newTestPipeline(t, newDiscardingStorage())
		backupPipeline.engines = map[databases.Type]logicalEngine{
			databases.TypeFiles: &filesEngine{databases: silentFilesDatabase{silentServerPort: startSilentServer(t)}},
		}
		backupSpec := newTestBackupSpec()
		backupSpec.DatabaseType = databases.TypeFiles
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

// silentFilesDatabase is a Files database whose SSH server accepts the connection and never
// answers. The engine reads only the Files settings.
type silentFilesDatabase struct {
	sourceDatabases

	silentServerPort int
}

func (d silentFilesDatabase) GetFilesConnectionSettings(
	_ context.Context,
	databaseID uuid.UUID,
) (databases.FilesConnectionSettings, error) {
	return databases.FilesConnectionSettings{
		DatabaseID: databaseID,
		Engine: filesengine.Settings{
			SSH: sshclient.Settings{
				Host:                 "127.0.0.1",
				Port:                 d.silentServerPort,
				Username:             "owner",
				AuthType:             sshclient.AuthTypePassword,
				Password:             "password",
				PrivateKey:           "",
				PrivateKeyPassphrase: "",
			},
			Paths:             []string{"/srv/app"},
			ExclusionPatterns: []string{},
		},
	}, nil
}
