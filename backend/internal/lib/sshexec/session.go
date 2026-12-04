// Package sshexec runs one command on an SSH server in its own session, with its own stdin, stdout
// and stderr. The session lives as long as the context of the operation that started it: when the
// context ends or keepalive finds the server gone, the connection closes, so the remote process
// reads EOF on its stdin and nothing waits forever.
package sshexec

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"

	"databasus-backend/internal/lib/sshclient"
)

// stderrLimitBytes keeps a remote program that floods stderr from growing memory without bound.
const stderrLimitBytes = 64 * 1024

type StartSpec struct {
	Settings sshclient.Settings
	// Command is a constant of the caller. No value a user typed may be part of it: values travel
	// through Stdin.
	Command string
	Logger  *slog.Logger
	// KeepaliveInterval and KeepaliveTimeout zero select sshclient.KeepaliveInterval and
	// sshclient.KeepaliveTimeout.
	KeepaliveInterval time.Duration
	KeepaliveTimeout  time.Duration
}

type Session struct {
	// Stdin stays open until the caller closes it; the remote process reads EOF then.
	Stdin  io.WriteCloser
	Stdout io.Reader

	ctx              context.Context
	client           *ssh.Client
	session          *ssh.Session
	stderr           *cappedBuffer
	logger           *slog.Logger
	stopClosingOnEnd func() bool
	done             chan struct{}
	closeOnce        sync.Once
	isConnectionLost atomic.Bool
}

// Start connects, signs in and starts the command. The caller calls Wait, or Close to abandon it.
func Start(ctx context.Context, spec StartSpec) (*Session, error) {
	client, err := sshclient.Dial(ctx, sshclient.DialSpec{
		Settings:         spec.Settings,
		HandshakeTimeout: 0,
		DialConn:         nil,
	})
	if err != nil {
		return nil, err
	}

	session, err := client.NewSession()
	if err != nil {
		_ = client.Close()

		return nil, fmt.Errorf("open an SSH session: %w", err)
	}

	startedSession, err := startCommand(ctx, client, session, spec)
	if err != nil {
		_ = client.Close()

		return nil, err
	}

	return startedSession, nil
}

func startCommand(ctx context.Context, client *ssh.Client, session *ssh.Session, spec StartSpec) (*Session, error) {
	stdin, err := session.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open the stdin of the SSH session: %w", err)
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open the stdout of the SSH session: %w", err)
	}

	stderr := &cappedBuffer{limit: stderrLimitBytes, mutex: sync.Mutex{}, content: nil}
	session.Stderr = stderr

	if err := session.Start(spec.Command); err != nil {
		return nil, fmt.Errorf("start the remote command: %w", err)
	}

	startedSession := &Session{
		Stdin:            stdin,
		Stdout:           stdout,
		ctx:              ctx,
		client:           client,
		session:          session,
		stderr:           stderr,
		logger:           spec.Logger,
		stopClosingOnEnd: nil,
		done:             make(chan struct{}),
		closeOnce:        sync.Once{},
		isConnectionLost: atomic.Bool{},
	}

	startedSession.stopClosingOnEnd = context.AfterFunc(ctx, startedSession.Close)

	go startedSession.runKeepalive(
		durationOr(spec.KeepaliveInterval, sshclient.KeepaliveInterval),
		durationOr(spec.KeepaliveTimeout, sshclient.KeepaliveTimeout),
	)

	return startedSession, nil
}

// Wait returns when the remote command exits or the connection ends. A command that exits with a
// non-zero code returns an *ExitError, an ended context returns its cause, and a connection that
// died returns ErrConnectionLost.
func (s *Session) Wait() error {
	waitErr := s.session.Wait()

	s.stopClosingOnEnd()
	s.Close()

	if s.ctx.Err() != nil {
		return context.Cause(s.ctx)
	}

	if s.isConnectionLost.Load() {
		return ErrConnectionLost
	}

	if waitErr == nil {
		return nil
	}

	if exitErr, isExitError := errors.AsType[*ssh.ExitError](waitErr); isExitError {
		return &ExitError{Code: exitErr.ExitStatus(), Stderr: s.GetStderr()}
	}

	if _, isExitMissing := errors.AsType[*ssh.ExitMissingError](waitErr); isExitMissing {
		return ErrConnectionLost
	}

	return fmt.Errorf("%w: %w", ErrConnectionLost, waitErr)
}

// GetStderr is what the command wrote to stderr so far, up to 64 KiB.
func (s *Session) GetStderr() string {
	return s.stderr.String()
}

// Close drops the connection. The remote command reads EOF on its stdin and loses its stdout.
func (s *Session) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
		_ = s.client.Close()
	})
}

func (s *Session) runKeepalive(interval, timeout time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			if sshclient.IsKeepaliveAnsweredWithin(s.client, timeout, s.done) {
				continue
			}

			select {
			case <-s.done:
				return
			default:
			}

			s.logger.WarnContext(s.ctx, "ssh session keepalive went unanswered, closing the session")
			s.isConnectionLost.Store(true)
			s.Close()

			return
		}
	}
}

func durationOr(value, fallback time.Duration) time.Duration {
	if value <= 0 {
		return fallback
	}

	return value
}
