package healthcheck_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestHealthcheckProbeFiles(t *testing.T) {
	t.Parallel()

	t.Run("records available while every path exists and unavailable once one is deleted", func(t *testing.T) {
		t.Parallel()

		host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
			Distribution:       containers.SqliteHostDebian,
			IsSqlite3Installed: false,
			ReportedPlatform:   "",
			IsOwnerHomeNoexec:  false,
		})
		host.RunAsRoot(t, "mkdir -p /srv/app/uploads && printf 'c' > /srv/app/config.json")
		team := enginetest.NewTeam(t)
		checkedTeam := healthcheckTeam{Team: team, Database: team.CreateDatabase(t, apiclient.FilesSettings{
			SshConnection: apiclient.SshConnectionSettings{
				Host:                 host.Endpoint.Host,
				Port:                 host.Endpoint.Port,
				Username:             containers.SqliteHostOwner,
				AuthType:             apiclient.SshAuthTypePASSWORD,
				Password:             new(containers.SqliteHostPassword),
				PrivateKey:           nil,
				PrivateKeyPassphrase: nil,
			},
			Paths:             []string{"/srv/app/uploads", "/srv/app/config.json"},
			ExclusionPatterns: []string{},
		})}

		checkedTeam.pass(t)
		host.RunAsRoot(t, "rm /srv/app/config.json")
		checkedTeam.App.Clock.Advance(time.Minute)
		checkedTeam.pass(t)

		attempts := checkedTeam.getAttempts(t)
		require.Len(t, attempts, 2)
		assert.Equal(t, apiclient.DatabaseHealthStatusUNAVAILABLE, *attempts[0].Status)
		assert.Equal(t, apiclient.DatabaseHealthStatusAVAILABLE, *attempts[1].Status)
	})
}
