package privatefiles

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"

	"databasus-backend/internal/lib/testwait"
)

const readerSelector = "-test.run=^TestPrivateFileAccess$"

// Only the supervisor creates the account. The worker inherits a token, never its password.
func startReaderCheck(t *testing.T) windows.Token {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)
	if index := slices.Index(os.Args, "--"); index >= 0 && len(os.Args) >= index+3 {
		handle, err := strconv.ParseUint(os.Args[index+2], 10, 64)
		require.NoError(t, err)
		switch os.Args[index+1] {
		case "reader":
			token := windows.Token(handle)
			t.Cleanup(func() { require.NoError(t, token.Close()) })
			return token
		case "supervisor":
			superviseReader(t, executable, uint32(handle), os.Args[index+3:])
			return 0
		}
	}
	require.NoError(
		t,
		runReaderCheck(executable, func(path string) (windows.Handle, error) { return startSupervisor(t, path) }),
	)
	return 0
}

func runReaderCheck(executable string, elevate func(string) (windows.Handle, error)) error {
	process, err := elevate(executable)
	if err != nil {
		return fmt.Errorf("preparation failed: reader access test requires elevation: %w", err)
	}
	defer windows.CloseHandle(process)
	status, err := windows.WaitForSingleObject(process, windows.INFINITE)
	if err != nil {
		return err
	}
	if status != uint32(windows.WAIT_OBJECT_0) {
		return fmt.Errorf("reader supervisor wait status %d", status)
	}
	var code uint32
	if err := windows.GetExitCodeProcess(process, &code); err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("elevated reader check failed or account cleanup was not confirmed: exit %d", code)
	}
	return nil
}

func superviseReader(t *testing.T, executable string, controllerPID uint32, reports []string) {
	t.Helper()
	require.True(t, windows.GetCurrentProcessToken().IsElevated(), "preparation failed: elevation refused")
	controller, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_DUP_HANDLE, false, controllerPID)
	require.NoError(t, err)
	defer windows.CloseHandle(controller)
	cleanup := &readerCleanup{}
	if len(reports) > 0 {
		cleanup.attach(t, controller, reports[0])
	}
	status, err := windows.WaitForSingleObject(controller, 0)
	require.NoError(t, err)
	require.Equal(t, uint32(windows.WAIT_TIMEOUT), status)
	if len(reports) == 2 {
		cleanup.hasFailure = reports[1] == "fail-confirmation"
		createReader(t, cleanup)
		_, err := cleanup.report.WriteString("created " + cleanup.account + "\n")
		require.NoError(t, err)
		stopped, err := windows.WaitForSingleObject(controller, 60000)
		require.NoError(t, err)
		require.Equal(t, uint32(windows.WAIT_OBJECT_0), stopped)
		return
	}
	var root string
	t.Run("removes the account even when the worker is killed", func(t *testing.T) {
		root = t.TempDir()
		worker := startReaderWorker(t, executable, cleanup, root)
		testwait.Within(30*time.Second).Until(t, "worker to create key files", func(context.Context) error {
			_, err := os.Stat(filepath.Join(root, "ready"))
			return err
		})
		require.NoError(t, worker.Process.Kill())
		require.Error(t, worker.Wait())
	})

	require.NoDirExists(t, root)
	worker := startReaderWorker(t, executable, cleanup, "")
	finished := make(chan error, 1)
	go func() { finished <- worker.Wait() }()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-finished:
			require.NoError(t, err)
			return
		case <-ticker.C:
			status, err := windows.WaitForSingleObject(controller, 0)
			if err != nil || status != uint32(windows.WAIT_TIMEOUT) {
				_ = worker.Process.Kill()
				<-finished
				t.Fatalf("reader controller disconnected: status %d, %v", status, err)
			}
		}
	}
}

func startReaderWorker(t *testing.T, executable string, cleanup *readerCleanup, probeRoot string) *exec.Cmd {
	t.Helper()
	token := createReader(t, cleanup)
	handle := windows.Handle(token)
	require.NoError(t, windows.SetHandleInformation(handle, windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT))
	worker := exec.CommandContext(
		t.Context(),
		executable,
		readerSelector,
		"--",
		"reader",
		strconv.FormatUint(uint64(handle), 10),
	)
	root := probeRoot
	if root == "" {
		root = t.TempDir()
	} else {
		worker.Args = append(worker.Args, "pause")
	}
	worker.Env = append(os.Environ(), "TMP="+root, "TEMP="+root)
	t.Cleanup(func() {
		if err := os.RemoveAll(root); err != nil {
			cleanup.hasFailure = true
			t.Errorf("remove reader files: %v", err)
		}
	})
	worker.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: []syscall.Handle{syscall.Handle(handle)}}
	worker.Stdout, worker.Stderr = os.Stdout, os.Stderr
	require.NoError(t, worker.Start())
	return worker
}

func TestReaderSupervisor(t *testing.T) {
	t.Run("reports refused elevation", func(t *testing.T) {
		err := runReaderCheck("", func(string) (windows.Handle, error) { return 0, windows.ERROR_CANCELLED })
		require.ErrorIs(t, err, windows.ERROR_CANCELLED)
		require.ErrorContains(t, err, "preparation failed")
	})
	t.Run("rejects unsuccessful cleanup", func(t *testing.T) {
		require.ErrorContains(
			t,
			checkReaderDeletion(uintptr(windows.ERROR_ACCESS_DENIED), 2221),
			"delete temporary reader",
		)
		require.ErrorContains(t, checkReaderDeletion(0, 0), "still present")
		require.NoError(t, checkReaderDeletion(0, 2221))
	})
}

// ShellExecuteExW with SEE_MASK_NOCLOSEPROCESS returns the completion handle even after UAC.
type shellExecuteInfo struct {
	size, mask                        uint32
	window                            windows.Handle
	verb, file, parameters, directory *uint16
	show                              int32
	instance                          windows.Handle
	idList                            uintptr
	class                             *uint16
	key                               windows.Handle
	hotKey                            uint32
	icon, process                     windows.Handle
}

// The supervisor retains the open report even if the managed runner kills the
// controller. Its cleanup runs after both account deletion checks.
type readerCleanup struct {
	hasFailure bool
	report     *os.File
	account    string
}

func (cleanup *readerCleanup) attach(t *testing.T, controller windows.Handle, value string) {
	t.Helper()
	handle, err := strconv.ParseUint(value, 10, 64)
	require.NoError(t, err)
	var duplicate windows.Handle
	require.NoError(
		t,
		windows.DuplicateHandle(
			controller,
			windows.Handle(handle),
			windows.CurrentProcess(),
			&duplicate,
			0,
			false,
			windows.DUPLICATE_SAME_ACCESS,
		),
	)
	report := os.NewFile(uintptr(duplicate), "reader cleanup")
	cleanup.report = report
	t.Cleanup(func() {
		defer report.Close()
		result := "done"
		if cleanup.hasFailure || t.Failed() {
			result = "failed"
		}
		_, err := report.WriteString(result)
		require.NoError(t, err)
	})
}

func startSupervisor(t *testing.T, executable string) (windows.Handle, error) {
	args := fmt.Sprintf("%s -- supervisor %d", readerSelector, os.Getpid())
	hasStarted := false
	if directory := os.Getenv("DATABASUS_READER_REPORTS"); directory != "" {
		report, err := os.CreateTemp(directory, "reader-*.status")
		if err != nil {
			return 0, err
		}
		t.Cleanup(func() { require.NoError(t, report.Close()) })
		defer func() {
			if !hasStarted {
				_, _ = report.WriteString("done")
			}
		}()
		args += fmt.Sprintf(" %d", report.Fd())
		if probe := os.Getenv(
			"DATABASUS_READER_INTERRUPT_PROBE",
		); probe == "interrupt" ||
			probe == "fail-confirmation" {
			args += " " + probe
		}
	}
	info := shellExecuteInfo{
		mask:       0x40 | 0x100 | 0x400,
		verb:       windows.StringToUTF16Ptr("runas"),
		file:       windows.StringToUTF16Ptr(executable),
		parameters: windows.StringToUTF16Ptr(args),
	}
	info.size = uint32(unsafe.Sizeof(info))
	success, _, err := windows.NewLazySystemDLL("shell32.dll").
		NewProc("ShellExecuteExW").
		Call(uintptr(unsafe.Pointer(&info)))
	if success == 0 {
		return 0, err
	}
	if info.process == 0 {
		return 0, windows.ERROR_INVALID_HANDLE
	}
	hasStarted = true
	return info.process, nil
}
