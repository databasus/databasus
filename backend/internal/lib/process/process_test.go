package process

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/testwait"
)

func TestStart(t *testing.T) {
	t.Parallel()

	t.Run("kills three generations when cancelled", func(t *testing.T) {
		t.Parallel()
		cancelTree(t, t.TempDir())
	})
	t.Run("adds Env to the environment the backend runs with", func(t *testing.T) {
		t.Parallel()

		toolOutput, err := CombinedOutput(t.Context(), Spec{
			Path: os.Args[0], Args: toolArgs("env"),
			Env: []string{"DATABASUS_PROCESS_TEST=added", "LC_ALL=C"},
		})

		require.NoError(t, err)
		assert.Equal(t, "inherited|added|C\n", string(toolOutput))
	})
}

func TestWait(t *testing.T) {
	t.Parallel()

	t.Run("returns the exit error without a cancellation when the tool fails", func(t *testing.T) {
		t.Parallel()

		waitErr := Run(t.Context(), Spec{Path: os.Args[0], Args: toolArgs("failure")})

		require.Error(t, waitErr)
		require.NotErrorIs(t, waitErr, context.Canceled)
		var exitErr *exec.ExitError
		require.ErrorAs(t, waitErr, &exitErr)
		assert.Equal(t, 3, exitErr.ExitCode())
	})

	t.Run("returns nil when the tool succeeds", func(t *testing.T) {
		t.Parallel()

		toolOutput, err := CombinedOutput(t.Context(), Spec{Path: os.Args[0], Args: toolArgs("both")})

		require.NoError(t, err)
		assert.Equal(t, "out\nerr\n", string(toolOutput))
	})
}

func TestRun(t *testing.T) {
	t.Parallel()

	t.Run("waits for a slow stdout writer after the tool exits", func(t *testing.T) {
		t.Parallel()
		slowOutput := &holdingWriter{hold: time.Second}

		err := Run(t.Context(), Spec{
			Path: os.Args[0], Args: toolArgs("dump"),
			Stdout:    slowOutput,
			KillAfter: 200 * time.Millisecond,
		})

		require.NoError(t, err)
		assert.Equal(t, "dump-output", slowOutput.String())
	})

	t.Run("returns the exit error when the tool fails while the writer is slow", func(t *testing.T) {
		t.Parallel()
		slowOutput := &holdingWriter{hold: time.Second}

		err := Run(t.Context(), Spec{
			Path: os.Args[0], Args: toolArgs("dumpFailure"),
			Stdout:    slowOutput,
			KillAfter: 200 * time.Millisecond,
		})

		var exitErr *exec.ExitError
		require.ErrorAs(t, err, &exitErr)
		assert.Equal(t, 3, exitErr.ExitCode())
		assert.Equal(t, "dump-output", slowOutput.String())
	})

	t.Run("returns the cancellation only after a blocked writer has returned", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		blockedOutput := &contextBlockedWriter{ctx: ctx, hasEntered: make(chan struct{})}

		running, err := Start(ctx, Spec{
			Path: os.Args[0], Args: toolArgs("dump"),
			Stdout:    blockedOutput,
			KillAfter: 200 * time.Millisecond,
		})
		require.NoError(t, err)

		testwait.Until(t, "writer receives the output", func(context.Context) error {
			select {
			case <-blockedOutput.hasEntered:
				return nil
			default:
				return errors.New("writer is not called yet")
			}
		})

		cancel()
		waitErr := running.Wait()

		assert.True(t, blockedOutput.hasReturned.Load())
		require.ErrorIs(t, waitErr, context.Canceled)
		require.NotErrorIs(t, waitErr, errWriterFailed)
	})

	t.Run("stops the tool when the writer fails", func(t *testing.T) {
		t.Parallel()

		err := Run(t.Context(), Spec{
			Path: os.Args[0], Args: toolArgs("flood"),
			Stdout:    failingWriter{},
			KillAfter: time.Minute,
		})

		var exitErr *exec.ExitError
		require.ErrorAs(t, err, &exitErr)
	})

	t.Run("returns the writer error when the tool succeeds", func(t *testing.T) {
		t.Parallel()

		err := Run(t.Context(), Spec{
			Path: os.Args[0], Args: toolArgs("dump"),
			Stdout:    failingWriter{},
			KillAfter: time.Minute,
		})

		require.ErrorIs(t, err, errWriterFailed)
	})

	t.Run("keeps the order of stdout and stderr when both use one writer", func(t *testing.T) {
		t.Parallel()
		var toolOutput bytes.Buffer

		err := Run(t.Context(), Spec{
			Path: os.Args[0], Args: toolArgs("ordered"),
			Stdout: &toolOutput,
			Stderr: &toolOutput,
		})

		require.NoError(t, err)
		assert.Equal(t, "first\nsecond\nthird\nfourth\n", toolOutput.String())
	})

	t.Run("waits for a slow writer with a zero limit", func(t *testing.T) {
		t.Parallel()
		slowOutput := &holdingWriter{hold: 300 * time.Millisecond}

		err := Run(t.Context(), Spec{Path: os.Args[0], Args: toolArgs("dump"), Stdout: slowOutput})

		require.NoError(t, err)
		assert.Equal(t, "dump-output", slowOutput.String())
	})

	t.Run("runs the tool with writers of an uncomparable type", func(t *testing.T) {
		t.Parallel()
		toolOutput := uncomparableWriter{sink: &lockedBuffer{}, tags: []string{"output"}}

		err := Run(t.Context(), Spec{
			Path: os.Args[0], Args: toolArgs("dump"),
			Stdout: toolOutput,
			Stderr: toolOutput,
		})

		require.NoError(t, err)
		assert.Equal(t, "dump-output", toolOutput.sink.String())
	})

	t.Run("returns the start error when the tool cannot start with a stdout writer", func(t *testing.T) {
		t.Parallel()

		_, err := Start(t.Context(), Spec{Path: filepath.Join(t.TempDir(), "missing"), Stdout: &lockedBuffer{}})

		require.Error(t, err)
	})
}

func waitForPidFile(t *testing.T, path string) int {
	t.Helper()

	var pid int

	testwait.Until(t, "tool writes the child's pid", func(context.Context) error {
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		pid, err = strconv.Atoi(strings.TrimSpace(string(content)))

		return err
	})

	return pid
}

// holdingWriter holds its first write for a set time, the way a busy storage blocks the dump.
type holdingWriter struct {
	hold   time.Duration
	isHeld atomic.Bool
	output lockedBuffer
}

func (w *holdingWriter) Write(p []byte) (int, error) {
	if w.isHeld.CompareAndSwap(false, true) {
		<-time.After(w.hold)
	}

	return w.output.Write(p)
}

func (w *holdingWriter) String() string {
	return w.output.String()
}

// contextBlockedWriter blocks until its context ends and takes a moment more to return, so a Wait
// that stopped waiting for it would return first.
type contextBlockedWriter struct {
	ctx         context.Context
	hasEntered  chan struct{}
	hasReturned atomic.Bool
}

func (w *contextBlockedWriter) Write([]byte) (int, error) {
	close(w.hasEntered)
	<-w.ctx.Done()
	<-time.After(200 * time.Millisecond)
	w.hasReturned.Store(true)

	return 0, errWriterFailed
}

var errWriterFailed = errors.New("writer failed")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errWriterFailed
}

// uncomparableWriter panics when two values of it are compared, because of its slice field.
type uncomparableWriter struct {
	sink *lockedBuffer
	tags []string
}

func (w uncomparableWriter) Write(p []byte) (int, error) {
	return w.sink.Write(p)
}

type lockedBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buffer.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buffer.String()
}

func TestProcessEnvironment(t *testing.T) {
	t.Run("removes inherited connection overrides before adding explicit child settings", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Setenv("pGhOsTaDdR", "foreign.example.com")
		} else {
			t.Setenv("PGHOSTADDR", "foreign.example.com")
		}
		t.Setenv("PGSERVICE", "foreign_service")
		t.Setenv("PGSERVICEFILE", "/foreign/service.conf")
		var output bytes.Buffer
		err := Run(
			t.Context(),
			Spec{
				Path: os.Args[0], Args: toolArgs("settings"),
				UnsetEnv: []string{"PGHOSTADDR", "PGSERVICE", "PGSERVICEFILE"},
				Env:      []string{"PGAPPNAME=verified_receiver"},
				Stdout:   &output,
			},
		)
		require.NoError(t, err)
		require.NotContains(t, output.String(), "PGHOSTADDR=")
		require.NotContains(t, output.String(), "PGSERVICE=")
		require.NotContains(t, output.String(), "PGSERVICEFILE=")
		require.Contains(t, output.String(), "PGAPPNAME=verified_receiver")
	})
}

func TestShortCommand(t *testing.T) {
	t.Parallel()
	t.Run("preserves arguments and stdin when the directory contains spaces", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "work dir")
		require.NoError(t, os.Mkdir(dir, 0o700))
		spec := fixture("echo", dir, "two words", "", "a\"b", "path\\")
		spec.Dir = dir
		spec.Stdin = strings.NewReader("\x00input")
		file, err := os.CreateTemp(t.TempDir(), "out")
		require.NoError(t, err)
		defer func() { _ = file.Close() }()
		spec.Stdout = file
		require.NoError(t, Run(t.Context(), spec))
		content, err := os.ReadFile(file.Name())
		require.NoError(t, err)
		require.Equal(t, "[\"two words\" \"\" \"a\\\"b\" \"path\\\\\"]\x00input", string(content))
	})
	for _, mode := range []string{"success", "failure"} {
		t.Run("keeps binary output after immediate "+mode, func(t *testing.T) {
			t.Parallel()
			for range 5 {
				var stdout, stderr bytes.Buffer
				spec := fixture("binary", mode)
				spec.Stdout = &stdout
				spec.Stderr = &stderr
				err := Run(t.Context(), spec)
				if mode == "failure" {
					var exit *exec.ExitError
					require.ErrorAs(t, err, &exit)
					require.Equal(t, 13, exit.ExitCode())
				} else {
					require.NoError(t, err)
				}
				binary, diagnostics, combined := "v1\x00\xff", "diagnostic", "v1\x00\xffdiagnostic"
				if mode == "failure" {
					binary += "tail"
					diagnostics += "end"
					combined += "tailend"
				}
				require.Equal(t, binary, stdout.String())
				require.Equal(t, diagnostics, stderr.String())
				output, err := CombinedOutput(t.Context(), spec)
				require.Equal(t, combined, string(output))
				if mode == "failure" {
					var exit *exec.ExitError
					require.ErrorAs(t, err, &exit)
					require.Equal(t, 13, exit.ExitCode())
				} else {
					require.NoError(t, err)
				}
			}
		})
	}
}
