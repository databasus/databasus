package process

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/testwait"
)

func toolArgs(args ...string) []string { return append([]string{"process-tool"}, args...) }

//nolint:forbidigo // The test executable doubles as the external tool and must return its exact exit code.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == "process-tool" {
		os.Exit(runFixture(context.Background(), os.Args[2:]))
	}
	m.Run()
}

//nolint:forbidigo // The child reads only the environment keys under test and writes the tool output.
func runFixture(ctx context.Context, args []string) int {
	switch args[0] {
	case "late":
		child := exec.CommandContext(ctx, os.Args[0], toolArgs("tail", args[1])...)
		child.Stdout = os.Stdout
		if child.Start() != nil {
			return 14
		}
	case "tail":
		dir := filepath.Dir(args[1])
		if err := os.WriteFile(filepath.Join(dir, "tail"), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
			return 15
		}
		for {
			if _, err := os.Stat(dir); err != nil {
				return 16
			}
			if _, err := os.Stat(args[1]); err == nil {
				break
			}
			<-time.After(10 * time.Millisecond)
		}
		_, _ = fmt.Fprint(os.Stdout, "remaining")
	case "binary":
		_, _ = fmt.Fprint(os.Stdout, "v1\x00\xff")
		_, _ = fmt.Fprint(os.Stderr, "diagnostic")
		if args[1] == "failure" {
			_, _ = fmt.Fprint(os.Stdout, "tail")
			_, _ = fmt.Fprint(os.Stderr, "end")
			return 13
		}
	case "failure":
		return 3
	case "both":
		_, _ = fmt.Fprintln(os.Stdout, "out")
		_, _ = fmt.Fprintln(os.Stderr, "err")
	case "ordered":
		_, _ = fmt.Fprintln(os.Stdout, "first")
		_, _ = fmt.Fprintln(os.Stderr, "second")
		_, _ = fmt.Fprintln(os.Stdout, "third")
		_, _ = fmt.Fprintln(os.Stderr, "fourth")
	case "dump", "dumpFailure":
		_, _ = fmt.Fprint(os.Stdout, "dump-output")
		if args[0] == "dumpFailure" {
			return 3
		}
	case "flood":
		for {
			if _, err := fmt.Fprint(os.Stdout, "dump-output"); err != nil {
				return 3
			}
		}
	case "env":
		if os.Getenv("PATH") != "" {
			_, _ = fmt.Fprint(os.Stdout, "inherited")
		}
		_, _ = fmt.Fprintf(os.Stdout, "|%s|%s\n", os.Getenv("DATABASUS_PROCESS_TEST"), os.Getenv("LC_ALL"))
	case "settings":
		for _, key := range []string{"PGHOSTADDR", "PGSERVICE", "PGSERVICEFILE", "PGAPPNAME"} {
			if value, ok := os.LookupEnv(key); ok {
				_, _ = fmt.Fprintln(os.Stdout, key+"="+value)
			}
		}
	case "echo":
		dir, err := os.Getwd()
		if err != nil || dir != args[1] {
			return 4
		}
		_, _ = fmt.Fprintf(os.Stdout, "%q", args[2:])
		if _, err := io.Copy(os.Stdout, os.Stdin); err != nil {
			return 5
		}
	case "parent":
		if err := Run(ctx, fixture(args[1:]...)); err != nil {
			return 6
		}
	case "tree", "branch", "leave":
		mode := "leaf"
		if args[0] == "tree" {
			mode = "branch"
		}
		child := exec.CommandContext(ctx, os.Args[0], toolArgs(mode, args[1])...)
		if args[0] == "leave" {
			if args[2] == "both" || args[2] == "stdout" {
				child.Stdout = os.Stdout
			}
			if args[2] == "both" || args[2] == "stderr" {
				child.Stderr = os.Stderr
			}
		}
		if err := child.Start(); err != nil {
			return 7
		}
		if args[0] == "leave" {
			if args[3] == "fail" {
				return 9
			}
			return 0
		}
		fallthrough
	case "leaf", "alone", "peer":
		if args[0] == "branch" || args[0] == "leaf" || args[0] == "tree" {
			// Once the outer test retires the directory, late workers must exit.
			if err := os.Mkdir(filepath.Join(args[1], args[0]+"."+strconv.Itoa(os.Getpid())), 0o700); err != nil {
				return 8
			}
		}
		if args[0] == "peer" {
			if len(args) > 3 && !hasPrivateOutput(args[3]) {
				return 17
			}
			if _, err := io.WriteString(os.Stdout, args[2][:1]); err != nil {
				return 18
			}
		}

		if err := os.WriteFile(filepath.Join(args[1], args[0]), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
			return 8
		}
		if args[0] == "peer" {
			for {
				if _, err := os.Stat(filepath.Join(args[1], "finish")); err == nil {
					_, _ = fmt.Fprint(os.Stdout, args[2][1:])
					return 0
				}
				<-time.After(10 * time.Millisecond)
			}
		}
		<-time.After(5 * time.Minute)
		return 10
	default:
		return 11
	}
	return 0
}

func fixture(args ...string) Spec { return Spec{Path: os.Args[0], Args: toolArgs(args...)} }

func track(t *testing.T, pid int) func() bool {
	t.Helper()
	exited := observeExit(t, pid)
	process, err := os.FindProcess(pid)
	require.NoError(t, err)
	t.Cleanup(func() {
		if !exited() {
			_ = process.Kill()
		}
		_ = process.Release()
	})
	return exited
}

func worker(t *testing.T, dir, role string) func() bool {
	t.Helper()
	return track(t, waitForPidFile(t, filepath.Join(dir, role)))
}

func requireExit(t *testing.T, exited func() bool) {
	t.Helper()
	testwait.Until(t, "worker exits", func(context.Context) error {
		if !exited() {
			return fmt.Errorf("worker still alive")
		}
		return nil
	})
}

func cancelTree(t *testing.T, dir string) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	running, err := Start(ctx, fixture("tree", dir))
	require.NoError(t, err)
	leader := track(t, running.cmd.Process.Pid)
	branch := worker(t, dir, "branch")
	leaf := worker(t, dir, "leaf")
	cancel()
	require.ErrorIs(t, running.Wait(), context.Canceled)
	for _, exited := range []func() bool{leader, branch, leaf} {
		requireExit(t, exited)
	}
}

func TestParentDeath(t *testing.T) {
	t.Parallel()
	t.Run("stops owned processes when the backend dies", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		roles := parentDeathRoles()
		parent := exec.CommandContext(t.Context(), os.Args[0], toolArgs("parent", roles[0], dir)...)
		require.NoError(t, parent.Start())
		t.Cleanup(func() { _ = parent.Process.Kill(); _ = parent.Wait() })
		var checks []func() bool
		for _, role := range roles {
			checks = append(checks, worker(t, dir, role))
		}
		require.NoError(t, parent.Process.Kill())
		require.Error(t, parent.Wait())
		for _, exited := range checks {
			requireExit(t, exited)
		}
	})
}

func isolated(t *testing.T) bool {
	t.Helper()
	if os.Args[len(os.Args)-1] == "isolated" {
		return true
	}
	ctx, cancel := context.WithTimeout(t.Context(), testwait.DefaultLimit)
	defer cancel()
	dir := filepath.Join(t.TempDir(), "workers")
	require.NoError(t, os.Mkdir(dir, 0o700))
	t.Cleanup(func() { cleanupSupervisorTree(t, dir) })
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", dir, "isolated")
	configureSupervisor(cmd)
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", output)
	require.Contains(t, string(output), "PASS")
	return false
}

func TestStartWhileContextEnds(t *testing.T) {
	t.Parallel()
	if !isolated(t) {
		return
	}
	t.Run("leaves the caller alive when cancellation races creation", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err := Start(ctx, fixture("alone", t.TempDir()))
		require.ErrorIs(t, err, context.Canceled)
		starts := 0
		for index := range 40 {
			ctx, cancel := context.WithCancel(t.Context())
			spec := fixture("alone", t.TempDir())
			timer := time.AfterFunc(time.Millisecond<<(index%11), cancel)
			running, err := Start(ctx, spec)
			if err == nil {
				starts++
				cancel()
				err = running.Wait()
			}
			timer.Stop()
			cancel()
			require.ErrorIs(t, err, context.Canceled)
		}
		require.Positive(t, starts)
		require.NoError(t, Run(t.Context(), fixture("both")))
	})
	t.Run("preserves the other invocation when a tree is cancelled", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var output bytes.Buffer
		spec := fixture("peer", dir, "private")
		spec.Stdout = &output
		peer, err := Start(ctx, spec)
		require.NoError(t, err)
		exited := worker(t, dir, "peer")
		cancelTree(t, os.Args[len(os.Args)-2])
		require.False(t, exited())
		require.NoError(t, os.WriteFile(filepath.Join(dir, "finish"), nil, 0o600))
		require.NoError(t, peer.Wait())
		require.Equal(t, "private", output.String())
		require.NoError(t, Run(t.Context(), fixture("both")))
	})
}

func TestCancelAfterExit(t *testing.T) {
	t.Parallel()
	t.Run("stops a worker after leader exit with no read limit", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		spec := fixture("leave", dir, "stdout", "success")
		spec.Stdout = io.Discard
		running, err := Start(ctx, spec)
		require.NoError(t, err)
		leader := observeExit(t, running.cmd.Process.Pid)
		leaf := worker(t, dir, "leaf")
		waited := make(chan error, 1)
		go func() { waited <- running.Wait() }()
		requireExit(t, leader)
		cancel()
		select {
		case err := <-waited:
			require.ErrorIs(t, err, context.Canceled)
		case <-time.After(testwait.DefaultLimit):
			t.Fatal("worker retained output")
		}
		requireExit(t, leaf)
	})
}

func TestProcessCleanup(t *testing.T) {
	t.Parallel()
	for _, streams := range []string{"closed", "stdout", "stderr", "both"} {
		for _, status := range []string{"success", "fail"} {
			t.Run("stops worker with "+streams+" after "+status, func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				ctx, cancel := context.WithTimeout(t.Context(), testwait.DefaultLimit)
				defer cancel()
				otherDir := t.TempDir()
				other, err := Start(ctx, fixture("alone", otherDir))
				require.NoError(t, err)
				defer func() { cancel(); _ = other.Wait() }()
				unrelated := worker(t, otherDir, "alone")
				spec := fixture("leave", dir, streams, status)
				spec.Stdout = &bytes.Buffer{}
				spec.Stderr = &bytes.Buffer{}
				spec.KillAfter = time.Second
				running, err := Start(ctx, spec)
				require.NoError(t, err)
				leader := observeExit(t, running.cmd.Process.Pid)
				leaf := worker(t, dir, "leaf")
				requireExit(t, leader)
				started := time.Now()
				err = running.Wait()
				hasExited := leaf()
				elapsed := time.Since(started)
				switch {
				case status == "fail":
					var exit *exec.ExitError
					require.ErrorAs(t, err, &exit)
					require.Equal(t, 9, exit.ExitCode())
				case streams == "closed":
					require.NoError(t, err)
				default:
					require.ErrorIs(t, err, exec.ErrWaitDelay)
				}
				if streams != "closed" {
					require.GreaterOrEqual(t, elapsed, spec.KillAfter*9/10)
					assert.Less(t, elapsed, 2*spec.KillAfter)
				}
				require.False(t, unrelated())
				if runtime.GOOS == "windows" {
					require.True(t, hasExited)
				} else {
					requireExit(t, leaf)
				}
			})
		}
	}
}
