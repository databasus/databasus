package backups_test

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/shirou/gopsutil/v4/process"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func listRestoreToolProcesses(t *testing.T, databaseName string) []string {
	t.Helper()
	processes, err := process.ProcessesWithContext(t.Context())
	require.NoError(t, err)
	var pids []string
	for _, candidate := range processes {
		name, err := candidate.NameWithContext(t.Context())
		if err != nil || !strings.EqualFold(name, "pg_restore.exe") {
			continue
		}
		args, err := candidate.CmdlineSliceWithContext(t.Context())
		if err == nil && slices.Contains(args, databaseName) {
			pids = append(pids, strconv.Itoa(int(candidate.Pid)))
		}
	}
	return pids
}

// The Windows client runs parallel jobs as threads in a single process.
func requireRestoreWorkers(t *testing.T, server restoreServer, databaseName string, pids []string) {
	t.Helper()
	require.Len(t, pids, 1)
	admin := server.connect(t, containers.PostgresDatabase)
	testwait.Until(t, "both parallel workers have connected", func(ctx context.Context) error {
		var count int
		if err := admin.QueryRow(ctx, "SELECT COUNT(*) FROM pg_stat_activity WHERE datname = $1 AND application_name = 'pg_restore'", databaseName).
			Scan(&count); err != nil {
			return err
		}
		if count < 2 {
			return fmt.Errorf("only %d restore sessions", count)
		}
		return nil
	})
}
