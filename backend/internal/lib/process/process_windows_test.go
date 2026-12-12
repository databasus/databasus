package process

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"

	"databasus-backend/internal/lib/testwait"
)

// Windows closes the supervisor's last job handle when the supervisor dies.
func cleanupSupervisorTree(*testing.T, string) {}
func configureSupervisor(*exec.Cmd)            {}
func parentDeathRoles() []string               { return []string{"tree", "branch", "leaf"} }
func observeExit(t *testing.T, pid int) func() bool {
	t.Helper()
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return func() bool { return true }
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = windows.CloseHandle(handle) })
	return func() bool {
		state, err := windows.WaitForSingleObject(handle, 0)
		if err != nil {
			t.Errorf("check process %d exit: %v", pid, err)
			return false
		}
		return state == windows.WAIT_OBJECT_0
	}
}

func TestWindowsJob(t *testing.T) {
	t.Parallel()
	if !isolated(t) {
		return
	}
	t.Run("owns the suspended tool before its first worker starts", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		run := &Running{}
		run.group.assign = func(job, process windows.Handle) error {
			require.NoFileExists(t, filepath.Join(dir, "tree"))
			err := windows.AssignProcessToJobObject(job, process)
			if err == nil {
				requireMembership(t, job, process)
			}
			return err
		}
		running, err := start(ctx, fixture("tree", dir), run)
		require.NoError(t, err)
		for _, role := range parentDeathRoles() {
			pid := waitForPidFile(t, filepath.Join(dir, role))
			track(t, pid)
			handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
			require.NoError(t, err)
			defer func() { _ = windows.CloseHandle(handle) }()
			requireMembership(t, running.group.job, handle)
		}
		cancel()
		require.ErrorIs(t, running.Wait(), context.Canceled)
	})
	for _, stage := range []string{"before assignment", "before resume", "assignment denied", "resume denied"} {
		t.Run("leaves no work after "+stage, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			reader, writer := io.Pipe()
			defer func() { _ = writer.Close() }()
			defer func() { _ = reader.Close() }()
			spec := fixture("alone", dir)
			spec.Stdin = reader
			spec.Stdout = &bytes.Buffer{}
			spec.Stderr = &bytes.Buffer{}
			for range 4 {
				ctx, cancel := context.WithCancel(t.Context())
				run := &Running{}
				run.group.assign = func(job, process windows.Handle) error {
					switch stage {
					case "before assignment":
						cancel()
						state, err := windows.WaitForSingleObject(process, 10000)
						require.NoError(t, err)
						require.Equal(t, uint32(windows.WAIT_OBJECT_0), state)
						return context.Canceled
					case "before resume":
						err := windows.AssignProcessToJobObject(job, process)
						cancel()
						return err
					case "assignment denied":
						pid, err := windows.GetProcessId(process)
						require.NoError(t, err)
						handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
						require.NoError(t, err)
						defer func() { _ = windows.CloseHandle(handle) }()
						return windows.AssignProcessToJobObject(job, handle)
					default:
						return windows.AssignProcessToJobObject(job, process)
					}
				}
				if stage == "resume denied" {
					run.group.resume = func(thread windows.Handle) (uint32, error) {
						var restricted windows.Handle
						current := windows.CurrentProcess()
						err := windows.DuplicateHandle(
							current,
							thread,
							current,
							&restricted,
							windows.THREAD_QUERY_LIMITED_INFORMATION,
							false,
							0,
						)
						require.NoError(t, err)
						defer func() { _ = windows.CloseHandle(restricted) }()
						return windows.ResumeThread(restricted)
					}
				}
				_, err := start(ctx, spec, run)
				cancel()
				require.Error(t, err)
				if strings.HasPrefix(stage, "before") {
					require.ErrorIs(t, err, context.Canceled)
				} else {
					require.ErrorIs(t, err, windows.ERROR_ACCESS_DENIED)
				}
				require.NotNil(t, run.cmd.ProcessState)
				require.Zero(t, run.group.job)
				require.NoFileExists(t, filepath.Join(dir, "alone"))
			}
			require.NoError(t, Run(t.Context(), fixture("both")))
		})
	}
	for _, code := range []uint32{0, 259} {
		t.Run(fmt.Sprintf("preserves status %d after exit before assignment", code), func(t *testing.T) {
			t.Parallel()
			run := &Running{}
			var stdout, stderr bytes.Buffer
			spec := fixture("both")
			spec.Stdout = &stdout
			spec.Stderr = &stderr
			run.group.assign = func(_, process windows.Handle) error {
				_, err := run.drains[0].toolEnd.WriteString("version\x00\xff")
				require.NoError(t, err)
				_, err = run.drains[1].toolEnd.WriteString("diagnostic\r\n")
				require.NoError(t, err)
				require.NoError(t, windows.TerminateProcess(process, code))
				state, err := windows.WaitForSingleObject(process, 10000)
				require.NoError(t, err)
				require.Equal(t, uint32(windows.WAIT_OBJECT_0), state)
				return windows.ERROR_ACCESS_DENIED
			}
			running, err := start(t.Context(), spec, run)
			require.NoError(t, err)
			err = running.Wait()
			require.Equal(t, "version\x00\xff", stdout.String())
			require.Equal(t, "diagnostic\r\n", stderr.String())
			if code == 0 {
				require.NoError(t, err)
			} else {
				var exit *exec.ExitError
				require.ErrorAs(t, err, &exit)
				require.Equal(t, int(code), exit.ExitCode())
			}
		})
	}
}

func requireMembership(t *testing.T, job, process windows.Handle) {
	t.Helper()
	var member int32
	ok, _, err := windows.NewLazySystemDLL("kernel32.dll").
		NewProc("IsProcessInJob").
		Call(uintptr(process), uintptr(job), uintptr(unsafe.Pointer(&member)))
	require.NotZero(t, ok, "%v", err)
	require.NotZero(t, member)
}

func TestJobHandles(t *testing.T) {
	t.Parallel()
	if !isolated(t) {
		return
	}
	t.Run("releases handles after repeated startup failures", func(t *testing.T) {
		t.Parallel()
		for range 16 {
			checkFailedLaunchHandles(t)
		}
	})
}

// The Go runtime can create more threads during a launch, so the process-wide handle count varies.
func checkFailedLaunchHandles(t *testing.T) {
	t.Helper()
	run := &Running{}
	compare := windows.NewLazySystemDLL("kernelbase.dll").NewProc("CompareObjectHandles")
	var owned []windows.Handle
	run.group.assign = func(job, process windows.Handle) error {
		owned = append(owned, job, process)
		return windows.AssignProcessToJobObject(job, process)
	}
	var copies []windows.Handle
	defer func() {
		for _, copyHandle := range copies {
			_ = windows.CloseHandle(copyHandle)
		}
	}()
	run.group.resume = func(thread windows.Handle) (uint32, error) {
		owned = append(owned, thread)
		for _, drain := range run.drains {
			owned = append(owned, windows.Handle(drain.reader.Fd()), windows.Handle(drain.toolEnd.Fd()))
		}
		current := windows.CurrentProcess()
		for _, handle := range owned {
			var copyHandle windows.Handle
			err := windows.DuplicateHandle(
				current,
				handle,
				current,
				&copyHandle,
				0,
				false,
				windows.DUPLICATE_SAME_ACCESS,
			)
			if err != nil {
				return 0, err
			}
			copies = append(copies, copyHandle)
			same, _, compareErr := compare.Call(uintptr(handle), uintptr(copyHandle))
			if same == 0 {
				return 0, fmt.Errorf("compare duplicate handle: %w", compareErr)
			}
		}
		return 0, windows.ERROR_ACCESS_DENIED
	}

	spec := fixture("both")
	spec.Stdout = &bytes.Buffer{}
	spec.Stderr = &bytes.Buffer{}
	_, err := start(t.Context(), spec, run)
	require.ErrorIs(t, err, windows.ERROR_ACCESS_DENIED)
	require.NotNil(t, run.cmd.ProcessState)
	require.Len(t, copies, 7)

	for index, handle := range owned {
		same, _, _ := compare.Call(uintptr(handle), uintptr(copies[index]))
		require.Zero(t, same, "failed launch retained handle %d", handle)
	}
}

func TestWindowsWorkerCreation(t *testing.T) {
	t.Parallel()
	if len(os.Args) >= 3 {
		dir := os.Args[len(os.Args)-1]
		switch os.Args[len(os.Args)-2] {
		case "leader":
			worker := exec.CommandContext(
				t.Context(),
				os.Args[0],
				"-test.run=^TestWindowsWorkerCreation$",
				"worker",
				dir,
			)
			require.NoError(t, worker.Run())
			return
		case "worker":
			require.NoError(t, os.WriteFile(filepath.Join(dir, "ready"), nil, 0o600))
			require.NoError(t, waitForMarker(t, filepath.Join(dir, "spawn")))

			child := exec.CommandContext(t.Context(), os.Args[0], toolArgs("leaf", dir)...)
			if err := child.Start(); err != nil {
				require.NoError(t, os.WriteFile(filepath.Join(dir, "denied"), []byte(err.Error()), 0o600))
			}
			require.NoError(t, os.WriteFile(filepath.Join(dir, "attempted"), nil, 0o600))
			<-t.Context().Done()
			return
		}
	}

	t.Run("prevents new descendants after taking the termination snapshot", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		ctx, cancel := context.WithTimeout(t.Context(), testwait.DefaultLimit)
		defer cancel()

		run := &Running{}
		run.group.terminateJob = func(job windows.Handle, code uint32) error {
			err := os.WriteFile(filepath.Join(dir, "spawn"), nil, 0o600)
			if err == nil {
				err = waitForMarker(t, filepath.Join(dir, "attempted"))
			}
			return errors.Join(err, windows.TerminateJobObject(job, code))
		}
		spec := Spec{Path: os.Args[0], Args: []string{"-test.run=^TestWindowsWorkerCreation$", "leader", dir}}
		running, err := start(ctx, spec, run)
		require.NoError(t, err)
		require.NoError(t, waitForMarker(t, filepath.Join(dir, "ready")))

		cancel()
		require.ErrorIs(t, running.Wait(), context.Canceled)
		require.NoError(t, run.group.stopErr)
		require.FileExists(t, filepath.Join(dir, "denied"))
		require.NoFileExists(t, filepath.Join(dir, "leaf"))
	})
}

func waitForMarker(t *testing.T, path string) error {
	t.Helper()
	return testwait.Poll(t, "worker marker", func(context.Context) error { _, err := os.Stat(path); return err })
}

func TestWindowsJobTermination(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"silent stdout", "closed streams", "running tree"} {
		t.Run("stops "+mode+" when job termination fails", func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			run := &Running{}
			run.group.terminateJob = func(windows.Handle, uint32) error { return windows.ERROR_ACCESS_DENIED }

			spec := fixture("leave", dir, "closed", "success")
			switch mode {
			case "silent stdout":
				spec = fixture("leave", dir, "stdout", "success")
				spec.Stdout = io.Discard
				spec.KillAfter = 200 * time.Millisecond
			case "running tree":
				spec = fixture("tree", dir)
			}
			running, err := start(ctx, spec, run)
			require.NoError(t, err)
			var checks []func() bool
			if mode == "running tree" {
				checks = append(checks, worker(t, dir, "tree"), worker(t, dir, "branch"))
			}
			checks = append(checks, worker(t, dir, "leaf"))
			if mode == "running tree" {
				cancel()
			}

			type completion struct {
				err    error
				exited []bool
			}
			completed := make(chan completion, 1)
			go func() {
				states := make([]bool, len(checks))
				waitErr := running.Wait()
				for index, exited := range checks {
					states[index] = exited()
				}
				completed <- completion{err: waitErr, exited: states}
			}()
			select {
			case finished := <-completed:
				err = finished.err
				for _, exited := range finished.exited {
					require.True(t, exited)
				}
			case <-time.After(testwait.DefaultLimit):
				t.Fatal("worker still blocks completion")
			}
			require.ErrorIs(t, err, windows.ERROR_ACCESS_DENIED)
			switch mode {
			case "silent stdout":
				require.ErrorIs(t, err, exec.ErrWaitDelay)
			case "running tree":
				require.ErrorIs(t, err, context.Canceled)
			}

			require.Zero(t, run.group.job)
			require.Empty(t, run.group.members)
		})
	}
}

// A peer has null stdin and stderr. Any pipe other than stdout would let it read or inject bytes.
func hasPrivateOutput(_ string) bool {
	// PROCESS_HANDLE_SNAPSHOT_INFORMATION and its entries have pointer-sized counts.
	type handleEntry struct {
		handle                                   windows.Handle
		handles, pointers                        uintptr
		access, objectType, attributes, reserved uint32
	}
	var snapshot struct {
		count, reserved uintptr
		entries         [1024]handleEntry
	}
	err := windows.NtQueryInformationProcess(
		windows.CurrentProcess(),
		windows.ProcessHandleInformation,
		unsafe.Pointer(&snapshot),
		uint32(unsafe.Sizeof(snapshot)),
		nil,
	)
	if err != nil {
		return false
	}
	hasStdout := false
	for _, entry := range snapshot.entries[:snapshot.count] {
		kind, err := windows.GetFileType(entry.handle)
		if err == nil && kind == windows.FILE_TYPE_PIPE {
			if entry.handle != windows.Handle(os.Stdout.Fd()) {
				return false
			}
			hasStdout = true
		}
	}
	return hasStdout
}
