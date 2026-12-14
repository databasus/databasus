package backups_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func requireRestoreWorkers(t *testing.T, _ restoreServer, _ string, pids []string) {
	t.Helper()
	require.GreaterOrEqual(t, len(pids), 3)
}

// listRestoreToolProcesses lists the running pg_restore processes that restore into the database. The
// server's own backends for the database are not among them, because their first argument is not
// pg_restore.
func listRestoreToolProcesses(t *testing.T, databaseName string) []string {
	t.Helper()

	processDirs, err := filepath.Glob("/proc/[0-9]*")
	require.NoError(t, err)

	var restoreToolPIDs []string

	for _, processDir := range processDirs {
		commandLine, err := os.ReadFile(filepath.Join(processDir, "cmdline"))
		if err != nil {
			continue
		}

		args := strings.Split(strings.TrimRight(string(commandLine), "\x00"), "\x00")
		if filepath.Base(args[0]) == "pg_restore" && slices.Contains(args, databaseName) {
			restoreToolPIDs = append(restoreToolPIDs, filepath.Base(processDir))
		}
	}

	return restoreToolPIDs
}
