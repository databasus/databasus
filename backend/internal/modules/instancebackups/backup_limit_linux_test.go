package instancebackups_test

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestEncryptedSpoolWriteFailure(t *testing.T) {
	t.Parallel()
	if !slices.Contains(os.Args, "--limit-spool") {
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
		defer cancel()
		command := exec.CommandContext(
			ctx,
			os.Args[0],
			"-test.run=^TestEncryptedSpoolWriteFailure$",
			"--",
			"--limit-spool",
		)
		output, err := command.CombinedOutput()
		require.NoError(t, err, string(output))
		return
	}
	owner := newInstanceOwner(t)
	owner.selectDestinations(t, owner.createLocalStorage(t, "Archive"))
	started := owner.startBackup(t)
	// Limit only the child so other concurrent tests can still write their files.
	signal.Ignore(syscall.SIGXFSZ)
	var limit syscall.Rlimit
	require.NoError(t, syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit))
	small := limit
	small.Cur = 1024
	require.NoError(t, syscall.Setrlimit(syscall.RLIMIT_FSIZE, &small))
	err := owner.App.RunJobPassWithContext(t.Context(), productionJob)
	require.NoError(t, syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit))
	require.NoError(t, err)
	owner.App.RunJobPass(t, deliveryJob)
	backup := owner.getBackup(t, started.Id)
	require.Equal(t, apiclient.InstanceBackupStatusValueFAILED, backup.Status)
	require.NotNil(t, backup.FailureReason)
	require.Contains(t, *backup.FailureReason, "file too large")
	require.Empty(t, backup.Copies)
	require.Empty(t, owner.getSpoolFileNames(t))
}
