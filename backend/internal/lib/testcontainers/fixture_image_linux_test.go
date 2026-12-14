package containers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/testwait"
)

func TestFixtureImageLock(t *testing.T) {
	t.Parallel()
	if strings.Contains(strings.Join(os.Args, " "), "--fixture-builder") {
		buildFixtureImage(t, fixtureImage{Fixture: "patroni", Repository: "fixture", PostgresImage: "postgres:17"})
		return
	}
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("API-Version", "1.48")
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/build") {
			_, _ = io.Copy(io.Discard, r.Body)
			started <- struct{}{}
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		_, _ = io.WriteString(w, "{}\n")
	}))
	defer server.Close()
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	ctx, cancel := context.WithTimeout(t.Context(), testwait.DefaultLimit)
	defer cancel()
	directory := t.TempDir()
	executable, err := os.Executable()
	require.NoError(t, err)
	type builder struct {
		command *exec.Cmd
		output  bytes.Buffer
		exited  chan struct{}
		err     error
	}
	launch := func() *builder {
		cmd := exec.CommandContext(
			ctx,
			executable,
			"-test.run=^TestFixtureImageLock$",
			"--",
			"--fixture-builder",
		)
		cmd.Env = append(
			cmd.Environ(),
			"XDG_CACHE_HOME="+directory,
			"DOCKER_HOST=tcp://"+server.Listener.Addr().String(),
			"DOCKER_TLS_VERIFY=",
			"DOCKER_CONTEXT=",
		)
		child := &builder{command: cmd, exited: make(chan struct{})}
		cmd.Stdout = &child.output
		cmd.Stderr = &child.output
		require.NoError(t, cmd.Start())
		go func() {
			child.err = cmd.Wait()
			close(child.exited)
		}()
		t.Cleanup(func() {
			_ = cmd.Process.Kill()
			<-child.exited
		})
		return child
	}
	awaitBuild := func(child *builder) {
		t.Helper()
		select {
		case <-child.exited:
			t.Fatalf("builder exited before Docker request: %v %s", child.err, child.output.String())
		case <-started:
		case <-ctx.Done():
			t.Fatal("build did not start")
		}
	}
	owner := launch()
	awaitBuild(owner)
	contender := launch()
	testwait.Until(t, "second builder waits for the first", func(context.Context) error {
		select {
		case <-contender.exited:
			t.Fatalf("contender exited before waiting: %v %s", contender.err, contender.output.String())
		case <-started:
			t.Fatal("concurrent build reached Docker")
		default:
		}
		locks, err := os.ReadFile("/proc/locks")
		require.NoError(t, err)
		if !bytes.Contains(locks, fmt.Appendf(nil, "-> FLOCK  ADVISORY  WRITE %d ", contender.command.Process.Pid)) {
			return fmt.Errorf("builder %d has not blocked", contender.command.Process.Pid)
		}
		return nil
	})
	require.NoError(t, owner.command.Process.Kill())
	<-owner.exited
	require.Error(t, owner.err)
	awaitBuild(contender)
	unblock()
	<-contender.exited
	require.NoError(t, contender.err, contender.output.String())
}
