package runner

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/restore"
	"databasus-backend/internal/lib/agentclient"
)

type archiveContainer struct {
	*fakeContainer
	listing         containerexec.Result
	listingErr      error
	stageExitCode   int
	restoreExitCode int
	listingCount    int
	ownerCommand    []string
	listCommand     []string
	selection       string
	restoreCommand  []string
	onRestore       func()
}

func (c *archiveContainer) Exec(
	_ context.Context,
	cmd []string,
	stdin io.Reader,
	_ []string,
) (containerexec.Result, error) {
	switch {
	case cmd[0] == "pg_restore" && cmd[1] == "-l":
		c.listingCount++
		return c.listing, c.listingErr
	case cmd[0] == "dd" && strings.HasSuffix(cmd[1], ".list"):
		c.listCommand = cmd
		contents, err := io.ReadAll(stdin)
		c.selection = string(contents)
		return containerexec.Result{ExitCode: c.stageExitCode}, err
	case cmd[0] == "psql":
		c.ownerCommand = cmd
	case cmd[0] == "pg_restore":
		c.restoreCommand = cmd
		if c.onRestore != nil {
			c.onRestore()
		}
		if c.restoreExitCode != 0 {
			return containerexec.Result{
				ExitCode: c.restoreExitCode,
				Stderr:   "pg_restore: error: role reader does not exist\nCommand was: CREATE POLICY visible ON accounts TO reader;",
			}, nil
		}
	}
	return containerexec.Result{}, nil
}

func TestArchivePreparation(t *testing.T) {
	t.Parallel()
	const table = "1; 1259 42 TABLE public accounts app\n"
	const policy = "2; 3256 43 POLICY public accounts visible app\n"
	restorer := restore.NewRestorer(slog.New(slog.DiscardHandler))
	for _, scenario := range []struct {
		name           string
		listing        string
		listingErr     error
		listingExit    int
		stageExit      int
		restoreExit    int
		hasSelection   bool
		isSetupFailure bool
	}{
		{name: "uses one listing for owners and selection with a policy", listing: table + policy, hasSelection: true},
		{name: "keeps the original command without policies", listing: table},
		{name: "accepts a successful restore after an incomplete listing", listing: table + policy, listingExit: 1},
		{name: "reports a policy failure after an incomplete listing", listing: table + policy, listingExit: 1, restoreExit: 1},
		{name: "reports setup failure when listing cannot start", listingErr: errors.New("attach failed"), isSetupFailure: true},
		{name: "reports setup failure when staging fails", listing: table + policy, stageExit: 1, isSetupFailure: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			apiClient := &fakeAPI{downloadBody: []byte("archive")}
			container := &archiveContainer{
				fakeContainer:   fakeContainerWith(testConn()),
				listing:         containerexec.Result{Stdout: scenario.listing, ExitCode: scenario.listingExit},
				listingErr:      scenario.listingErr,
				stageExitCode:   scenario.stageExit,
				restoreExitCode: scenario.restoreExit,
			}
			runner := newTestRunner(
				t,
				apiClient,
				&fakeSpawner{container: container},
				restorer,
				&fakeStats{},
				newFakeRegistrar(),
			)
			job := postgresJob()
			runner.executeJob(t.Context(), job)

			report, ok := apiClient.lastReport()
			require.True(t, ok)
			assert.Equal(t, 1, container.listingCount)
			if scenario.isSetupFailure {
				assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
				assert.Nil(t, report.PgRestoreExitCode)
				assert.Empty(t, container.restoreCommand)
				return
			}
			require.NotNil(t, report.PgRestoreExitCode)
			assert.Equal(t, scenario.restoreExit, *report.PgRestoreExitCode)
			if scenario.restoreExit != 0 {
				assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
			} else {
				assert.Equal(t, agentclient.VerificationReportStatusCOMPLETED, report.Status)
			}
			if scenario.listingExit != 0 {
				assert.Empty(t, container.ownerCommand)
			} else {
				assert.Contains(t, strings.Join(container.ownerCommand, " "), `CREATE ROLE "app"`)
			}
			command := strings.Join(container.restoreCommand, " ")
			assert.Contains(t, command, "-j 2")
			if scenario.hasSelection {
				path := inContainerArchiveDir + "/" + job.VerificationID.String() + ".dump"
				assert.Contains(t, container.listCommand, "of="+path+".list")
				assert.Equal(t, table, container.selection)
				assert.Contains(t, command, "--no-comments -L "+path+".list "+path)
			} else {
				assert.Empty(t, container.listCommand)
				assert.NotContains(t, command, "-L")
				assert.NotContains(t, command, "--no-comments")
			}
		})
	}
}
