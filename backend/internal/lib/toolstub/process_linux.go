package toolstub

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"databasus-backend/internal/lib/testwait"
)

type Process struct {
	PID int
	fd  int
}

func WaitForProcess(t *testing.T, path string) Process {
	t.Helper()
	var pid int
	testwait.Until(t, "tool records process", func(context.Context) error {
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		pid, err = strconv.Atoi(strings.TrimSpace(string(content)))
		return err
	})
	return TrackProcess(t, pid)
}

func TrackProcess(t *testing.T, pid int) Process {
	t.Helper()
	fd, err := unix.PidfdOpen(pid, 0)
	require.NoError(t, err)
	t.Cleanup(func() { _ = unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0); _ = unix.Close(fd) })
	return Process{PID: pid, fd: fd}
}

func (p Process) WaitForExit(t *testing.T) {
	t.Helper()
	testwait.Until(t, "process exits", func(context.Context) error {
		n, err := unix.Poll([]unix.PollFd{{Fd: int32(p.fd), Events: unix.POLLIN}}, 0)
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("process %d still alive", p.PID)
		}
		return nil
	})
}
