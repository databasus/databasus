package healthcheck_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	"databasus-backend/internal/engines/sqlite/sqlitetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestHealthcheckProbeSqlite(t *testing.T) {
	t.Parallel()

	t.Run("records available for a readable file and unavailable once the file is removed", func(t *testing.T) {
		t.Parallel()

		const databasePath = "/srv/app.db"

		host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
			Distribution:       containers.SqliteHostDebian,
			IsSqlite3Installed: false,
			ReportedPlatform:   "",
			IsOwnerHomeNoexec:  false,
		})
		builds := sqlitetest.BuildReaderBuilds(t, host)
		host.PutFile(t, sqlitetest.CreateDatabaseContent(t, 10), databasePath, containers.SqliteHostOwner, 0o640)
		team := enginetest.NewTeam(t, apptest.WithSqliteReaderBuildsDir(builds.Dir))
		checkedTeam := healthcheckTeam{Team: team, Database: team.CreateDatabase(t, apiclient.SqliteSettings{
			SshConnection: apiclient.SshConnectionSettings{
				Host:                 host.Endpoint.Host,
				Port:                 host.Endpoint.Port,
				Username:             containers.SqliteHostOwner,
				AuthType:             apiclient.SshAuthTypePASSWORD,
				Password:             new(containers.SqliteHostPassword),
				PrivateKey:           nil,
				PrivateKeyPassphrase: nil,
			},
			FilePath: databasePath,
		})}

		checkedTeam.pass(t)
		host.RunAsRoot(t, "rm "+databasePath)
		checkedTeam.App.Clock.Advance(time.Minute)
		checkedTeam.pass(t)

		attempts := checkedTeam.getAttempts(t)
		require.Len(t, attempts, 2)
		assert.Equal(t, apiclient.DatabaseHealthStatusUNAVAILABLE, *attempts[0].Status)
		assert.Equal(t, apiclient.DatabaseHealthStatusAVAILABLE, *attempts[1].Status)
	})
}
