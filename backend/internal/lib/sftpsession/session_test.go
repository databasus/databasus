package sftpsession

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"

	"databasus-backend/internal/lib/sshclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

var errReadPending = errors.New("the read has not returned yet")

func TestOpen(t *testing.T) {
	t.Parallel()

	t.Run("reads a file after the session opens", func(t *testing.T) {
		t.Parallel()
		host := startHost(t)
		host.PutFile(t, []byte("hello over sftp"), "/srv/app/greeting.txt", containers.SqliteHostOwner, 0o640)

		session := openSession(t, hostSettings(host.Endpoint), 0)

		content := readFile(t, session, "/srv/app/greeting.txt")
		assert.Equal(t, "hello over sftp", content)
	})

	t.Run("returns ErrSubsystemRefused when the server has no sftp subsystem", func(t *testing.T) {
		t.Parallel()
		host := containers.StartSqliteHostWithoutSftp(t)

		_, err := Open(t.Context(), OpenSpec{
			Settings:          hostSettings(host.Endpoint),
			Logger:            slog.New(slog.DiscardHandler),
			KeepaliveInterval: 0,
			KeepaliveTimeout:  0,
		})

		require.ErrorIs(t, err, ErrSubsystemRefused)
	})

	t.Run("returns the cause at once when the context ends while the server stays silent on the SFTP start",
		func(t *testing.T) {
			t.Parallel()
			settings, subsystemRequested := startSilentSftpServer(t)
			errStopped := errors.New("the backup was stopped")

			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			go func() {
				<-subsystemRequested
				cancel(errStopped)
			}()

			_, err := Open(ctx, OpenSpec{
				Settings:          settings,
				Logger:            slog.New(slog.DiscardHandler),
				KeepaliveInterval: 0,
				KeepaliveTimeout:  0,
			})

			require.ErrorIs(t, err, errStopped)
		})

	t.Run("returns a pending read at once when the context ends", func(t *testing.T) {
		t.Parallel()
		host := startHost(t)
		host.PutFile(t, []byte("held"), "/srv/app/held.txt", containers.SqliteHostOwner, 0o640)
		proxy, isStalled := containers.StartStallableProxy(t, host.Endpoint)

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		session, err := Open(ctx, OpenSpec{
			Settings:          hostSettings(proxy),
			Logger:            slog.New(slog.DiscardHandler),
			KeepaliveInterval: 0,
			KeepaliveTimeout:  0,
		})
		require.NoError(t, err)
		t.Cleanup(session.Close)
		isStalled.Store(true)

		readErr := make(chan error, 1)
		go func() {
			_, err := session.GetClient().Stat("/srv/app/held.txt")
			readErr <- err
		}()

		cancel()

		var pendingReadErr error
		testwait.Until(t, "the pending read returned after the context ended", func(context.Context) error {
			select {
			case pendingReadErr = <-readErr:
				return nil
			default:
				return errReadPending
			}
		})
		require.Error(t, pendingReadErr)

		require.ErrorIs(t, session.ExplainFailure(errors.New("the read failed")), context.Canceled)
	})

	t.Run("ends the session through keepalive when the network goes silent", func(t *testing.T) {
		t.Parallel()
		host := startHost(t)
		proxy, isStalled := containers.StartStallableProxy(t, host.Endpoint)

		session := openSession(t, hostSettings(proxy), 500*time.Millisecond)
		isStalled.Store(true)

		_, err := session.GetClient().Stat("/etc/hostname")

		require.Error(t, err)
		require.ErrorIs(t, session.ExplainFailure(err), ErrConnectionLost)
	})
}

func startHost(t *testing.T) containers.SqliteHost {
	t.Helper()

	return containers.StartSqliteHost(t, containers.SqliteHostSpec{
		Distribution:       containers.SqliteHostDebian,
		IsSqlite3Installed: false,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})
}

func openSession(t *testing.T, settings sshclient.Settings, keepalive time.Duration) *Session {
	t.Helper()

	session, err := Open(t.Context(), OpenSpec{
		Settings:          settings,
		Logger:            slog.New(slog.DiscardHandler),
		KeepaliveInterval: keepalive,
		KeepaliveTimeout:  keepalive,
	})
	require.NoError(t, err)
	t.Cleanup(session.Close)

	return session
}

func readFile(t *testing.T, session *Session, path string) string {
	t.Helper()

	file, err := session.GetClient().Open(path)
	require.NoError(t, err)
	defer func() { _ = file.Close() }()

	content, err := io.ReadAll(file)
	require.NoError(t, err)

	return string(content)
}

func hostSettings(endpoint containers.Endpoint) sshclient.Settings {
	return sshclient.Settings{
		Host:                 endpoint.Host,
		Port:                 endpoint.Port,
		Username:             containers.SqliteHostOwner,
		AuthType:             sshclient.AuthTypePassword,
		Password:             containers.SqliteHostPassword,
		PrivateKey:           "",
		PrivateKeyPassphrase: "",
	}
}

// startSilentSftpServer accepts the sign-in and the sftp subsystem request, then never answers the
// SFTP init, as a hung server does. A container cannot be held at exactly this step.
func startSilentSftpServer(t *testing.T) (sshclient.Settings, <-chan struct{}) {
	t.Helper()

	_, hostKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	hostSigner, err := ssh.NewSignerFromKey(hostKey)
	require.NoError(t, err)

	serverConfig := new(ssh.ServerConfig)
	serverConfig.PasswordCallback = func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) {
		return new(ssh.Permissions), nil
	}
	serverConfig.AddHostKey(hostSigner)

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	subsystemRequested := make(chan struct{})
	var signalOnce sync.Once

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			t.Cleanup(func() { _ = conn.Close() })

			go serveSilentSftp(conn, serverConfig, func() { signalOnce.Do(func() { close(subsystemRequested) }) })
		}
	}()

	address, isTCP := listener.Addr().(*net.TCPAddr)
	require.True(t, isTCP)

	return sshclient.Settings{
		Host:                 "127.0.0.1",
		Port:                 address.Port,
		Username:             containers.SqliteHostOwner,
		AuthType:             sshclient.AuthTypePassword,
		Password:             containers.SqliteHostPassword,
		PrivateKey:           "",
		PrivateKeyPassphrase: "",
	}, subsystemRequested
}

func serveSilentSftp(conn net.Conn, serverConfig *ssh.ServerConfig, onSubsystemRequest func()) {
	_, newChannels, requests, err := ssh.NewServerConn(conn, serverConfig)
	if err != nil {
		return
	}

	go ssh.DiscardRequests(requests)

	for newChannel := range newChannels {
		_, channelRequests, err := newChannel.Accept()
		if err != nil {
			return
		}

		go func() {
			for request := range channelRequests {
				isSubsystem := request.Type == "subsystem"
				_ = request.Reply(isSubsystem, nil)

				if isSubsystem {
					onSubsystemRequest()
				}
			}
		}()
	}
}
