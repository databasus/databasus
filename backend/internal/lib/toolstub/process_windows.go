package toolstub

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"

	"databasus-backend/internal/lib/testwait"
)

type Process struct {
	PID    int
	handle windows.Handle
}

func TrackProcess(t *testing.T, pid int) Process {
	t.Helper()
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, uint32(pid))
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return Process{PID: pid}
	}
	require.NoError(t, err)
	process := Process{PID: pid, handle: handle}
	t.Cleanup(func() {
		if !process.HasExited() {
			_ = windows.TerminateProcess(handle, 1)
		}
		_ = windows.CloseHandle(handle)
	})
	return process
}

func (p Process) HasExited() bool {
	if p.handle == 0 {
		return true
	}
	state, err := windows.WaitForSingleObject(p.handle, 0)
	return err == nil && state == windows.WAIT_OBJECT_0
}

func (p Process) WaitForExit(t *testing.T) {
	t.Helper()
	testwait.Until(t, "process exits", func(context.Context) error {
		if !p.HasExited() {
			return fmt.Errorf("process %d still alive", p.PID)
		}
		return nil
	})
}
