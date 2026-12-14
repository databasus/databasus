package process

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"databasus-backend/internal/lib/testwait"
)

func TestStopSignal(t *testing.T) {
	t.Parallel()
	t.Run("lets the tool exit with its own status when it handles the stop signal", func(t *testing.T) {
		t.Parallel()
		toolOutput := &lockedBuffer{}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		running, err := Start(ctx, Spec{
			Path:       "sh",
			Args:       []string{"-c", `trap 'echo stopped; exit 7' INT; echo ready; while true; do sleep 0.1; done`},
			Stdout:     toolOutput,
			StopSignal: syscall.SIGINT,
			KillAfter:  time.Minute,
		})
		require.NoError(t, err)

		waitForOutput(t, toolOutput, "ready")
		cancel()
		waitErr := running.Wait()

		require.ErrorIs(t, waitErr, context.Canceled)
		var exitErr *exec.ExitError
		require.ErrorAs(t, waitErr, &exitErr)
		assert.Equal(t, 7, exitErr.ExitCode())
		assert.Contains(t, toolOutput.String(), "stopped")
	})

	t.Run("kills the tool after the grace period when it ignores the stop signal", func(t *testing.T) {
		t.Parallel()
		toolOutput := &lockedBuffer{}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		running, err := Start(ctx, Spec{
			Path:       "sh",
			Args:       []string{"-c", `trap '' INT; echo ready; while true; do sleep 0.1; done`},
			Stdout:     toolOutput,
			StopSignal: syscall.SIGINT,
			KillAfter:  200 * time.Millisecond,
		})
		require.NoError(t, err)

		waitForOutput(t, toolOutput, "ready")
		cancel()
		waitErr := running.Wait()

		require.ErrorIs(t, waitErr, context.Canceled)
		var exitErr *exec.ExitError
		require.ErrorAs(t, waitErr, &exitErr)
		waitStatus, isWaitStatus := exitErr.Sys().(syscall.WaitStatus)
		require.True(t, isWaitStatus)
		assert.Equal(t, syscall.SIGKILL, waitStatus.Signal())
	})
}

func TestDetachedOutput(t *testing.T) {
	t.Parallel()
	t.Run("stops waiting for a descendant that holds the pipe after cancellation", func(t *testing.T) {
		t.Parallel()
		toolOutput := &lockedBuffer{}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		running, err := Start(ctx, Spec{
			Path:      "sh",
			Args:      []string{"-c", `setsid sh -c 'echo $$; exec sleep 600' & wait`},
			Stdout:    toolOutput,
			KillAfter: 200 * time.Millisecond,
		})
		require.NoError(t, err)

		killDescendantAfterTest(t, toolOutput)
		cancel()
		waitErr := running.Wait()

		require.ErrorIs(t, waitErr, context.Canceled)
	})
}

func waitForOutput(t *testing.T, output *lockedBuffer, line string) {
	t.Helper()

	testwait.Until(t, "tool prints "+line, func(context.Context) error {
		if !strings.Contains(output.String(), line) {
			return errors.New("not printed yet")
		}

		return nil
	})
}

// The descendant starts a new session, so stopping the tool's group cannot reach it.
func killDescendantAfterTest(t *testing.T, toolOutput *lockedBuffer) {
	t.Helper()

	var descendantPid int

	testwait.Until(t, "tool prints the descendant's pid", func(context.Context) error {
		var err error
		descendantPid, err = strconv.Atoi(strings.TrimSpace(toolOutput.String()))

		return err
	})
	t.Cleanup(func() { _ = syscall.Kill(descendantPid, syscall.SIGKILL) })
}

func parentDeathRoles() []string { return []string{"alone"} }

func observeExit(t *testing.T, pid int) func() bool {
	t.Helper()
	fd, err := unix.PidfdOpen(pid, 0)
	if errors.Is(err, unix.ESRCH) {
		return func() bool { return true }
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = unix.Close(fd) })
	return func() bool {
		for {
			n, err := unix.Poll([]unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}, 0)
			if errors.Is(err, unix.EINTR) {
				continue
			}
			require.NoError(t, err)
			return n > 0
		}
	}
}
func configureSupervisor(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func TestWaitForGroup(t *testing.T) {
	t.Parallel()
	if !isolated(t) {
		return
	}
	t.Run("blocks replacement while a group member remains unreaped", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		other, err := Start(t.Context(), fixture("alone", t.TempDir()))
		require.NoError(t, err)
		defer func() { other.group.force(); _ = other.Wait() }()
		otherExited := observeExit(t, other.cmd.Process.Pid)
		running, err := Start(ctx, fixture("alone", t.TempDir()))
		require.NoError(t, err)
		pid := running.cmd.Process.Pid
		member := exec.CommandContext(t.Context(), os.Args[0], toolArgs("alone", t.TempDir())...)
		member.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: pid, Pdeathsig: syscall.SIGKILL}
		require.NoError(t, member.Start())
		t.Cleanup(func() { _ = member.Process.Kill(); _ = member.Wait() })
		exited := observeExit(t, member.Process.Pid)
		done := make(chan error, 1)
		go func() { done <- running.WaitForGroup(func(err error) { t.Error(err) }) }()
		cancel()
		requireExit(t, exited)
		testwait.Until(t, "leader reaped", func(context.Context) error {
			if errors.Is(unix.Kill(pid, 0), unix.ESRCH) {
				return nil
			}
			return errors.New("leader still present")
		})
		require.NoError(t, unix.Kill(-pid, 0))
		select {
		case err := <-done:
			t.Fatalf("returned before group disappeared: %v", err)
		default:
		}
		require.Error(t, member.Wait())
		select {
		case err := <-done:
			require.ErrorIs(t, err, context.Canceled)
		case <-time.After(testwait.DefaultLimit):
			t.Fatal("group wait stuck")
		}
		require.False(t, otherExited())
	})

	t.Run("keeps probing after repeated errors during cancellation", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		running, err := Start(ctx, fixture("alone", t.TempDir()))
		require.NoError(t, err)
		cancel()
		release := make(chan struct{})
		unblock := sync.OnceFunc(func() { close(release) })
		defer unblock()
		reached := make(chan struct{})
		diagnostic := make(chan error, 4)
		done := make(chan error, 1)
		launched := make(chan error, 1)
		attempts := 0
		go func() {
			done <- running.waitForGroup(func() error {
				attempts++
				switch attempts {
				case 1, 2:
					return unix.EPERM
				case 3:
					return nil
				default:
					close(reached)
					<-release
					return unix.ESRCH
				}
			}, func(err error) { diagnostic <- err })
			launched <- Run(t.Context(), fixture("both"))
		}()
		select {
		case <-reached:
		case err := <-done:
			t.Fatalf("probe error allowed restart: %v", err)
		case <-time.After(testwait.DefaultLimit):
			t.Fatal("probe stalled")
		}
		require.Len(t, diagnostic, 1)
		require.ErrorIs(t, <-diagnostic, unix.EPERM)
		require.Empty(t, done)
		require.Empty(t, launched)
		unblock()
		require.ErrorIs(t, <-done, context.Canceled)
		require.NoError(t, <-launched)
	})
}

func TestStoppedWorker(t *testing.T) {
	t.Parallel()
	t.Run("kills a stopped worker after normal exit", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		run, err := Start(t.Context(), fixture("leave", dir, "closed", "success"))
		require.NoError(t, err)
		pid := waitForPidFile(t, filepath.Join(dir, "leaf"))
		exited := track(t, pid)
		// Stopping the worker before its parent exits can deliver SIGHUP and SIGCONT
		// when the process group becomes orphaned.
		requireExit(t, observeExit(t, run.cmd.Process.Pid))
		require.NoError(t, unix.Kill(pid, unix.SIGSTOP))
		testwait.Until(t, "worker stops", func(context.Context) error {
			status, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
			if err != nil {
				return err
			}
			if !bytes.Contains(status, []byte("State:\tT")) {
				return errors.New("worker running")
			}
			return nil
		})
		require.NoError(t, run.Wait())
		requireExit(t, exited)
	})
}

func TestSupervisorCleanup(t *testing.T) {
	t.Parallel()
	t.Run("stops orphaned descendants when the supervisor dies", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "workers")
		require.NoError(t, os.Mkdir(dir, 0o700))
		parent := exec.CommandContext(t.Context(), os.Args[0], toolArgs("parent", "tree", dir)...)
		configureSupervisor(parent)
		require.NoError(t, parent.Start())
		t.Cleanup(func() { _ = parent.Process.Kill(); _ = parent.Wait() })
		branch := worker(t, dir, "branch")
		leaf := worker(t, dir, "leaf")
		require.NoError(t, parent.Process.Kill())
		require.Error(t, parent.Wait())
		cleanupSupervisorTree(t, dir)
		requireExit(t, branch)
		requireExit(t, leaf)
	})
}

func cleanupSupervisorTree(t *testing.T, dir string) {
	t.Helper()
	retired := dir + ".retired"
	require.NoError(t, os.Rename(dir, retired))
	markers, err := os.ReadDir(retired)
	require.NoError(t, err)
	var cleanupErr error
	for _, marker := range markers {
		if !marker.IsDir() {
			continue
		}
		role, value, ok := strings.Cut(marker.Name(), ".")
		if !ok {
			continue
		}
		pid, err := strconv.Atoi(value)
		if err != nil || pid <= 0 {
			continue
		}
		cleanupErr = errors.Join(cleanupErr, stopOrphan(orphan{pid: pid, role: role, dir: dir}))
	}
	require.NoError(t, cleanupErr)
}

type orphan struct {
	pid  int
	role string
	dir  string
}

func stopOrphan(worker orphan) error {
	fd, openErr := unix.PidfdOpen(worker.pid, 0)
	if openErr == nil {
		defer func() { _ = unix.Close(fd) }()
	}

	// The recorded PID may now belong to another tool.
	command, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", worker.pid))
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, unix.ESRCH) {
		return nil
	}
	if err != nil {
		return err
	}
	identity := strings.Join(append([]string{os.Args[0]}, toolArgs(worker.role, worker.dir)...), "\x00") + "\x00"
	if string(command) != identity {
		return nil
	}
	if openErr != nil {
		return openErr
	}

	err = unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0)
	if errors.Is(err, unix.ESRCH) {
		return nil
	}
	return err
}

func hasPrivateOutput(otherPID string) bool {
	// Both ends of a Linux pipe share the same inode. The runner can also pass unrelated descriptors.
	other, err := os.Readlink(filepath.Join("/proc", otherPID, "fd", "1"))
	if err != nil || !strings.HasPrefix(other, "pipe:") {
		return false
	}
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return false
	}
	hasStdout := false
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join("/proc/self/fd", entry.Name()))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || target == other {
			return false
		}
		if entry.Name() == "1" {
			hasStdout = strings.HasPrefix(target, "pipe:")
		}
	}
	return hasStdout
}
