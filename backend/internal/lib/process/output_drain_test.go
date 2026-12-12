package process

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/testwait"
)

func TestOutputDrain(t *testing.T) {
	t.Parallel()
	t.Run("closes the first pipe when creating the second fails", func(t *testing.T) {
		t.Parallel()
		run := &Running{cmd: &exec.Cmd{}}
		failure := errors.New("second pipe failed")
		var read, write *os.File
		err := run.attachOutput(
			Spec{Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}},
			func() (*os.File, *os.File, error) {
				if read != nil {
					return nil, nil, failure
				}
				var err error
				read, write, err = os.Pipe()
				return read, write, err
			},
		)
		require.ErrorIs(t, err, failure)
		for _, file := range []*os.File{read, write} {
			err := file.Close()
			require.ErrorIs(t, err, os.ErrClosed)
		}
	})
	t.Run("preserves late bytes when the destination outlasts the idle limit", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithTimeout(t.Context(), testwait.DefaultLimit)
		defer cancel()
		gate := filepath.Join(t.TempDir(), "write")
		spec := fixture("late", gate)
		output := &holdingWriter{hold: 2 * time.Second}
		spec.Stdout = output
		spec.KillAfter = time.Second
		run, err := Start(ctx, spec)
		require.NoError(t, err)
		leader := observeExit(t, run.cmd.Process.Pid)
		tail := worker(t, filepath.Dir(gate), "tail")
		done := make(chan error, 1)
		go func() { done <- run.Wait() }()
		requireExit(t, leader)
		require.NoError(t, os.WriteFile(gate, nil, 0o600))
		require.NoError(t, <-done)
		require.Equal(t, "remaining", output.String())
		requireExit(t, tail)
	})
	t.Run("isolates output when another tool stays alive", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithTimeout(t.Context(), testwait.DefaultLimit)
		defer cancel()
		payloads := [2]string{"first archive", "second diagnostics"}
		var exits [2]func() bool
		var outputs [2]bytes.Buffer
		var runs [2]*Running
		var dirs [2]string
		for index := range runs {
			dirs[index] = t.TempDir()
			spec := fixture("peer", dirs[index], payloads[index])
			if index == 1 {
				spec.Args = append(spec.Args, strconv.Itoa(runs[0].cmd.Process.Pid))
			}
			spec.Stdout = &outputs[index]
			spec.KillAfter = time.Second
			var err error
			runs[index], err = Start(ctx, spec)
			require.NoError(t, err)
			exits[index] = worker(t, dirs[index], "peer")
		}
		for index, run := range runs {
			require.NoError(t, os.WriteFile(filepath.Join(dirs[index], "finish"), nil, 0o600))
			require.NoError(t, run.Wait())
			require.Equal(t, payloads[index], outputs[index].String())
			if index == 0 {
				require.False(t, exits[1]())
			}
		}
	})
}

func TestLateWorker(t *testing.T) {
	t.Parallel()
	t.Run("exits when the fixture directory disappears before release", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		cmd := exec.CommandContext(t.Context(), os.Args[0], toolArgs("tail", filepath.Join(dir, "write"))...)
		require.NoError(t, cmd.Start())
		t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
		exited := track(t, cmd.Process.Pid)
		require.Equal(t, cmd.Process.Pid, waitForPidFile(t, filepath.Join(dir, "tail")))
		require.NoError(t, os.RemoveAll(dir))
		requireExit(t, exited)
		require.Error(t, cmd.Wait())
	})
}
