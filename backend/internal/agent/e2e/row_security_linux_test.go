package e2e_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

const accountsTable = `CREATE TABLE accounts (id int PRIMARY KEY);
INSERT INTO accounts VALUES (1),(2);
COMMENT ON TABLE accounts IS 'all accounts';
ALTER TABLE accounts ENABLE ROW LEVEL SECURITY;`

const protectedAccounts = accountsTable + `CREATE ROLE account_reader;
GRANT SELECT ON accounts TO account_reader;
CREATE POLICY visible ON accounts FOR SELECT TO account_reader USING (id = 1);
COMMENT ON POLICY visible ON accounts IS 'first account';`

const auditHistory = `CREATE TABLE "audit POLICY history" (id int);
INSERT INTO "audit POLICY history" VALUES (3),(4);
COMMENT ON TABLE "audit POLICY history" IS 'history';`

const accountsCheck = `(SELECT array_agg(id ORDER BY id) = ARRAY[1,2] FROM accounts)
 AND NOT EXISTS (SELECT FROM pg_roles WHERE rolname='account_reader')
 AND NOT (SELECT relrowsecurity FROM pg_class WHERE oid='public.accounts'::regclass)
 AND NOT EXISTS (SELECT FROM pg_policies WHERE schemaname='public' AND tablename='accounts')`

const auditCheck = `(SELECT array_agg(id ORDER BY id) = ARRAY[3,4] FROM "audit POLICY history")
 AND NOT (SELECT relrowsecurity FROM pg_class WHERE oid='public."audit POLICY history"'::regclass)
 AND NOT EXISTS (SELECT FROM pg_policies WHERE schemaname='public' AND tablename='audit POLICY history')`

const noComments = ` AND NOT EXISTS (SELECT FROM pg_class WHERE relnamespace='public'::regnamespace
 AND relkind='r' AND obj_description(oid,'pg_class') IS NOT NULL)`

type securityScenario struct {
	name                 string
	major                string
	statements           string
	checks               string
	isAutomatic          bool
	hasMissingRoleData   bool
	isSingleAccountTable bool
}

func TestVerifyLogicalBackupWithRowSecurity(t *testing.T) {
	t.Parallel()
	for _, major := range []string{"12", "17", "19"} {
		t.Run("completes when a policy names an absent role on postgres "+major, func(t *testing.T) {
			t.Parallel()
			verifyRowSecurity(
				t,
				securityScenario{
					major:                major,
					statements:           protectedAccounts,
					checks:               accountsCheck + noComments,
					isSingleAccountTable: true,
				},
			)
		})
	}

	for _, scenario := range []securityScenario{
		{
			name:        "completes automatically with a public policy and another table without policies",
			major:       "17",
			isAutomatic: true,
			statements: accountsTable + auditHistory + `
 CREATE POLICY visible ON accounts FOR SELECT TO PUBLIC USING (id = 1);
 ALTER TABLE "audit POLICY history" ENABLE ROW LEVEL SECURITY;`,
			checks: accountsCheck + " AND " + auditCheck + noComments,
		},
		{
			name:       "omits comments when only row security activation is present",
			major:      "17",
			statements: auditHistory + `ALTER TABLE "audit POLICY history" ENABLE ROW LEVEL SECURITY;`,
			checks:     auditCheck + noComments,
		},
		{
			name:       "retains comments when only a table name mentions policy",
			major:      "17",
			statements: auditHistory,
			checks:     auditCheck + ` AND obj_description('public."audit POLICY history"'::regclass,'pg_class')='history'`,
		},
		{
			name:               "rejects the backup when a stored role reference cannot load",
			major:              "17",
			hasMissingRoleData: true,
			statements: protectedAccounts + `CREATE TABLE members (member regrole);
 INSERT INTO members VALUES ('account_reader');`,
		},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			verifyRowSecurity(t, scenario)
		})
	}
}

func verifyRowSecurity(t *testing.T, scenario securityScenario) {
	t.Helper()
	major := scenario.major
	team := enginetest.NewTeam(t, apptest.WithAgentBinariesDir(currentBinaryDirectory))
	endpoint := containers.StartPostgres(t, "postgres:"+major)
	settings := seedSourceWithStatements(t, endpoint, scenario.statements)
	database := team.CreateDatabase(t, settings)
	if scenario.isAutomatic {
		config, err := team.Owner.Client.UpdateVerificationConfigWithResponse(
			t.Context(),
			database.Id,
			apiclient.VerificationConfigInput{
				IsAutomaticVerificationEnabled: true,
				ScheduleType:                   apiclient.VerificationScheduleTypeAFTERBACKUP,
				Schedule: apiclient.Schedule{
					Type:      apiclient.ScheduleTypeDAILY,
					TimeOfDay: new("10:00"),
				},
				AfterBackupKinds:     []apiclient.PhysicalBackupKind{},
				NotificationTriggers: []apiclient.VerificationNotificationTrigger{},
			},
		)
		require.NoError(t, err)
		require.NotNil(t, config.JSON200, string(config.Body))
	}
	backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionENCRYPTED)
	credentials := team.App.CreateVerificationAgent(t, team.Admin)
	engine := newEngine(t, credentials.Agent.ID)
	agent := newAgentProcess(t, currentBinaryDirectory)
	agent.provideVerificationImage(t, engine, major)

	var verificationID uuid.UUID
	if scenario.isAutomatic {
		response, err := team.Owner.Client.ListVerificationsWithResponse(
			t.Context(),
			&apiclient.ListVerificationsParams{DatabaseId: database.Id},
		)
		require.NoError(t, err)
		require.NotNil(t, response.JSON200)
		require.Len(t, response.JSON200.Items, 1)
		automatic := response.JSON200.Items[0]
		require.Equal(t, apiclient.VerificationTriggerAFTERBACKUP, automatic.Trigger)
		verificationID = automatic.Id
	} else {
		verificationID = team.App.EnqueueVerification(t, team.Owner, backup.Id)
	}

	release := make(chan struct{})
	gate := newGateway(t, team.App.URL, gatewayOptions{holdReportUntil: release})
	agent.start(t, gate.url, credentials)
	testwait.Until(t, "agent submits its report", func(context.Context) error {
		if gate.report.Load() == nil {
			return errors.New("waiting for report")
		}
		return nil
	})

	if !scenario.hasMissingRoleData {
		running, err := engine.ContainerList(
			t.Context(),
			client.ContainerListOptions{Filters: agentFilter(credentials.Agent.ID)},
		)
		require.NoError(t, err)
		require.Len(t, running.Items, 1)
		query := "SELECT " + scenario.checks
		output := runInContainer(
			t,
			engine,
			running.Items[0].ID,
			"psql",
			"-XAt",
			"-U",
			"postgres",
			"-v",
			"ON_ERROR_STOP=1",
			"-c",
			query,
		)
		require.Equal(t, "t\n", output, query)
	}
	close(release)
	verification := waitForVerification(t, team.App, team.Owner, verificationID)
	requireNoLeftovers(t, engine, credentials.Agent.ID)

	if scenario.hasMissingRoleData {
		require.Equal(t, "FAILED", verification.Status)
		report := gate.report.Load()
		require.NotNil(t, report.PgRestoreExitCode)
		require.Equal(t, 1, *report.PgRestoreExitCode)
		details, err := team.Owner.Client.GetVerificationWithResponse(t.Context(), verificationID)
		require.NoError(t, err)
		require.NotNil(t, details.JSON200)
		require.NotNil(t, details.JSON200.FailureDiagnostic)
		diagnostic := details.JSON200.FailureDiagnostic.Output
		require.Contains(t, diagnostic, `role "account_reader" does not exist`)
		require.Contains(t, diagnostic, "COPY")
		require.NotContains(t, diagnostic, "CONTEXT:")
		require.Contains(t, diagnostic, "sensitive diagnostic section")
		return
	}

	requireCompleted(t, verification)
	if scenario.isSingleAccountTable {
		require.Len(t, verification.TableStats, 1)
		require.Equal(t, int64(2), verification.TableStats[0].RowCount)
	}
	if scenario.isSingleAccountTable && major == "17" {
		target := seedSourceWithStatements(t, endpoint, "SELECT 1")
		var destination apiclient.RestoreTarget
		require.NoError(t, destination.FromPostgresqlRestoreTarget(apiclient.PostgresqlRestoreTarget{
			Type:                apiclient.PostgresqlRestoreTargetTypePOSTGRESLOGICAL,
			Host:                target.Host,
			Port:                target.Port,
			Username:            target.Username,
			Password:            target.Password,
			Database:            *target.Database,
			SslMode:             target.SslMode,
			SshTunnel:           target.SshTunnel,
			CpuCount:            2,
			IsExcludeExtensions: true,
		}))
		team.Restore(t, backup.Id, destination)
		for _, databaseName := range []string{*settings.Database, *target.Database} {
			connection := connectPostgres(t, endpoint, databaseName)
			var isIntact bool
			err := connection.QueryRow(t.Context(), `SELECT c.relrowsecurity
 AND obj_description(c.oid,'pg_class')='all accounts'
 AND obj_description(p.oid,'pg_policy')='first account'
 AND p.polroles=ARRAY['account_reader'::regrole::oid]
 FROM pg_policy p JOIN pg_class c ON c.oid=p.polrelid
 WHERE c.oid='public.accounts'::regclass AND p.polname='visible'`).Scan(&isIntact)
			require.NoError(t, err)
			require.True(t, isIntact, databaseName)
		}
	}
}
