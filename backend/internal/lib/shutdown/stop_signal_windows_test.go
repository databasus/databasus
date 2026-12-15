package shutdown

import (
	"context"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestListenForStopSignal(t *testing.T) {
	t.Parallel()
	//nolint:forbidigo // Only the child leads a private console group.
	if os.Getenv("DATABASUS_STOP_SIGNAL_CHILD") != "1" {
		executable, err := os.Executable()
		require.NoError(t, err)
		child := exec.CommandContext(t.Context(), executable, "-test.run=^TestListenForStopSignal$")
		child.Env = append(child.Environ(), "DATABASUS_STOP_SIGNAL_CHILD=1")
		child.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
		output, err := child.CombinedOutput()
		require.NoError(t, err, "%s", output)
		return
	}
	ctx, stop := ListenForStopSignal(t.Context())
	defer stop()
	for range 2 {
		delivered, release := ListenForStopSignal(t.Context())
		require.NoError(t, windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(os.Getpid())))
		select {
		case <-delivered.Done():
		case <-time.After(3 * time.Second):
			t.Fatal("the console break did not reach the child")
		}
		release()
		select {
		case <-ctx.Done():
		case <-time.After(3 * time.Second):
			t.Fatal("the stop signal did not cancel the original context")
		}
		require.ErrorIs(t, ctx.Err(), context.Canceled)
	}
}
