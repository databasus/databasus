package sshexec

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/sshclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestStart(t *testing.T) {
	t.Parallel()

	t.Run("exchanges stdin stdout and stderr with the remote command", func(t *testing.T) {
		t.Parallel()
		server := containers.StartSSHBastion(t)

		session := startSession(t, serverSettings(server), `IFS= read -r line; echo "got:$line"; echo warning >&2`)

		_, err := session.Stdin.Write([]byte("hello world\n"))
		require.NoError(t, err)

		answer, err := bufio.NewReader(session.Stdout).ReadString('\n')
		require.NoError(t, err)
		require.NoError(t, session.Wait())
		assert.Equal(t, "got:hello world\n", answer)
		assert.Equal(t, "warning\n", session.GetStderr())
	})

	t.Run("returns the exit code and stderr of a failed command", func(t *testing.T) {
		t.Parallel()
		server := containers.StartSSHBastion(t)

		session := startSession(t, serverSettings(server), "echo broken >&2; exit 7")

		var exitErr *ExitError
		require.ErrorAs(t, session.Wait(), &exitErr)
		assert.Equal(t, 7, exitErr.Code)
		assert.Equal(t, "broken\n", exitErr.Stderr)
	})

	t.Run("closes the session when the context ends so the remote command reads EOF", func(t *testing.T) {
		t.Parallel()
		server := containers.StartSSHBastion(t)
		settings := serverSettings(server)
		markerName := ".eof-seen-" + time.Now().Format("150405.000000000")

		ctx, cancel := context.WithCancel(t.Context())
		session, err := Start(ctx, StartSpec{
			Settings: settings,
			Command:  `cat > /dev/null; touch "$HOME/` + markerName + `"`,
			Logger:   slog.New(slog.DiscardHandler),
		})
		require.NoError(t, err)

		cancel()

		require.ErrorIs(t, session.Wait(), context.Canceled)
		testwait.Until(t, "the remote command read EOF and finished", func(ctx context.Context) error {
			return runCommand(ctx, settings, `test -f "$HOME/`+markerName+`"`)
		})
	})

	t.Run("fails without hanging when the network goes silent", func(t *testing.T) {
		t.Parallel()
		server := containers.StartSSHBastion(t)
		proxy, isStalled := containers.StartStallableProxy(t, server)

		session, err := Start(t.Context(), StartSpec{
			Settings:          serverSettings(proxy),
			Command:           "cat",
			Logger:            slog.New(slog.DiscardHandler),
			KeepaliveInterval: 500 * time.Millisecond,
			KeepaliveTimeout:  500 * time.Millisecond,
		})
		require.NoError(t, err)

		isStalled.Store(true)

		require.ErrorIs(t, session.Wait(), ErrConnectionLost)
	})

	t.Run("refuses a wrong password", func(t *testing.T) {
		t.Parallel()
		server := containers.StartSSHBastion(t)
		settings := serverSettings(server)
		settings.Password = "wrong-password"

		_, err := Start(
			t.Context(),
			StartSpec{Settings: settings, Command: "true", Logger: slog.New(slog.DiscardHandler)},
		)

		require.ErrorIs(t, err, sshclient.ErrCredentialsRefused)
	})
}

func startSession(t *testing.T, settings sshclient.Settings, command string) *Session {
	t.Helper()

	session, err := Start(
		t.Context(),
		StartSpec{Settings: settings, Command: command, Logger: slog.New(slog.DiscardHandler)},
	)
	require.NoError(t, err)
	t.Cleanup(session.Close)

	return session
}

func runCommand(ctx context.Context, settings sshclient.Settings, command string) error {
	session, err := Start(ctx, StartSpec{Settings: settings, Command: command, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		return err
	}

	if err := session.Wait(); err != nil {
		return errors.Join(errors.New("the command failed"), err)
	}

	return nil
}

func serverSettings(server containers.Endpoint) sshclient.Settings {
	return sshclient.Settings{
		Host:     server.Host,
		Port:     server.Port,
		Username: containers.SSHBastionUsername,
		AuthType: sshclient.AuthTypePassword,
		Password: containers.SSHBastionPassword,
	}
}
