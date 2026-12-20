// Package sftpsession opens an SFTP session over SSH and bounds its lifetime like a remote command of
// lib/sshexec. pkg/sftp calls take no context, so the session closes the SFTP client and the SSH
// connection when the operation's context ends or keepalive finds the network silent, and a pending
// call returns at once.
package sftpsession

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"databasus-backend/internal/lib/sshclient"
)

// failureCheckTimeout bounds the check whether the server still answers after a call failed. A dead
// connection fails the check at once; a live one answers within a round trip.
const failureCheckTimeout = 10 * time.Second

type OpenSpec struct {
	Settings sshclient.Settings
	Logger   *slog.Logger
	// KeepaliveInterval and KeepaliveTimeout zero select sshclient.KeepaliveInterval and
	// sshclient.KeepaliveTimeout.
	KeepaliveInterval time.Duration
	KeepaliveTimeout  time.Duration
}

type Session struct {
	ctx              context.Context
	sshClient        *ssh.Client
	sftpClient       *sftp.Client
	logger           *slog.Logger
	stopClosingOnEnd func() bool
	done             chan struct{}
	closeOnce        sync.Once
	isConnectionLost atomic.Bool
}

// Open signs in and starts the sftp subsystem. The caller calls Close when it is done.
func Open(ctx context.Context, spec OpenSpec) (*Session, error) {
	sshClient, err := sshclient.Dial(ctx, sshclient.DialSpec{
		Settings:         spec.Settings,
		HandshakeTimeout: 0,
		DialConn:         nil,
	})
	if err != nil {
		return nil, err
	}

	// Opening the channel, the subsystem request and the SFTP init wait on the server without a
	// context, so an ended context closes the connection to end the wait.
	stopClosingOnStartEnd := context.AfterFunc(ctx, func() { _ = sshClient.Close() })
	sftpClient, err := startSftp(sshClient)
	isStartedBeforeEnd := stopClosingOnStartEnd()

	if err != nil || !isStartedBeforeEnd {
		_ = sshClient.Close()

		if sftpClient != nil {
			_ = sftpClient.Close()
		}

		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}

		return nil, err
	}

	session := &Session{
		ctx:              ctx,
		sshClient:        sshClient,
		sftpClient:       sftpClient,
		logger:           spec.Logger,
		stopClosingOnEnd: nil,
		done:             make(chan struct{}),
		closeOnce:        sync.Once{},
		isConnectionLost: atomic.Bool{},
	}

	session.stopClosingOnEnd = context.AfterFunc(ctx, session.closeClients)

	go session.runKeepalive(spec.KeepaliveInterval, spec.KeepaliveTimeout)

	return session, nil
}

// Its calls fail once the session closes.
func (s *Session) GetClient() *sftp.Client {
	return s.sftpClient
}

// ExplainFailure gives the reason a call failed: the cause of the ended context, ErrConnectionLost
// when keepalive closed the session or the server no longer answers, or the call's own error.
func (s *Session) ExplainFailure(callErr error) error {
	if s.ctx.Err() != nil {
		return context.Cause(s.ctx)
	}

	if s.isConnectionLost.Load() {
		return fmt.Errorf("%w: %w", ErrConnectionLost, callErr)
	}

	select {
	case <-s.done:
		return callErr
	default:
	}

	if !sshclient.IsKeepaliveAnsweredWithin(s.sshClient, failureCheckTimeout, s.done) {
		return fmt.Errorf("%w: %w", ErrConnectionLost, callErr)
	}

	return callErr
}

// Close ends the SFTP client and the SSH connection. Calling it again does nothing.
func (s *Session) Close() {
	s.stopClosingOnEnd()
	s.closeClients()
}

func (s *Session) closeClients() {
	s.closeOnce.Do(func() {
		close(s.done)

		// The SSH connection closes first: sftp.Client.Close waits for its receive loop, which ends only
		// when the connection does, so the other order hangs on a silent network.
		_ = s.sshClient.Close()
		_ = s.sftpClient.Close()
	})
}

// startSftp does what sftp.NewClient does, so a refused subsystem is told apart from a broken pipe.
func startSftp(sshClient *ssh.Client) (*sftp.Client, error) {
	sshSession, err := sshClient.NewSession()
	if err != nil {
		return nil, fmt.Errorf("open an SSH session: %w", err)
	}

	if err := sshSession.RequestSubsystem("sftp"); err != nil {
		_ = sshSession.Close()

		return nil, fmt.Errorf("%w: %w", ErrSubsystemRefused, err)
	}

	toServer, err := sshSession.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open the input of the SFTP session: %w", err)
	}

	fromServer, err := sshSession.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open the output of the SFTP session: %w", err)
	}

	sftpClient, err := sftp.NewClientPipe(fromServer, toServer)
	if err != nil {
		return nil, fmt.Errorf("start the SFTP session: %w", err)
	}

	return sftpClient, nil
}

func (s *Session) runKeepalive(interval, timeout time.Duration) {
	sshclient.RunKeepalive(sshclient.KeepaliveSpec{
		Interval:  interval,
		Timeout:   timeout,
		Done:      s.done,
		GetClient: func() *ssh.Client { return s.sshClient },
		OnUnanswered: func(*ssh.Client) bool {
			s.logger.WarnContext(s.ctx, "sftp session keepalive went unanswered, closing the session")
			s.isConnectionLost.Store(true)
			s.Close()

			return false
		},
	})
}
