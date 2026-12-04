package sshclient

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"
)

const (
	DialTimeout             = 30 * time.Second
	defaultHandshakeTimeout = 30 * time.Second
)

type DialSpec struct {
	Settings Settings
	// HandshakeTimeout zero or negative selects 30 seconds. The dialer bounds the TCP connect, but
	// nothing bounds the SSH handshake, so a server that accepts and then says nothing needs this.
	HandshakeTimeout time.Duration
	// DialConn opens the TCP connection; nil dials over TCP with DialTimeout.
	DialConn func(ctx context.Context, address string) (net.Conn, error)
}

// Dial connects and signs in. An ended ctx aborts the handshake at once.
func Dial(ctx context.Context, spec DialSpec) (*ssh.Client, error) {
	var isAuthAttempted atomic.Bool

	authMethods, err := buildAuthMethods(spec.Settings, func() { isAuthAttempted.Store(true) })
	if err != nil {
		return nil, err
	}

	clientConfig := &ssh.ClientConfig{
		User: spec.Settings.Username,
		Auth: authMethods,
		// Accepted risk: the server's host key is not pinned, so the credentials are presented to
		// whatever answers its address. Settings carry no fingerprint to verify against; this
		// matches the existing SFTP storage backend.
		// nosemgrep: go.lang.security.audit.crypto.insecure_ssh.avoid-ssh-insecure-ignore-host-key
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	address := spec.Settings.GetAddress()

	dialConn := spec.DialConn
	if dialConn == nil {
		dialConn = DialConnOverTCP
	}

	handshakeTimeout := spec.HandshakeTimeout
	if handshakeTimeout <= 0 {
		handshakeTimeout = defaultHandshakeTimeout
	}

	conn, err := dialConn(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDialFailed, err)
	}

	if err := conn.SetDeadline(time.Now().Add(handshakeTimeout)); err != nil {
		_ = conn.Close()

		return nil, fmt.Errorf("failed to bound the SSH handshake: %w", err)
	}

	stopClosingOnEnd := context.AfterFunc(ctx, func() { _ = conn.Close() })

	sshConn, channels, requests, err := ssh.NewClientConn(conn, address, clientConfig)
	if err != nil {
		stopClosingOnEnd()

		_ = conn.Close()

		if ctx.Err() != nil {
			return nil, fmt.Errorf("%w: %w", ErrHandshakeFailed, context.Cause(ctx))
		}

		if isAuthAttempted.Load() {
			return nil, fmt.Errorf("%w: %w", ErrCredentialsRefused, err)
		}

		return nil, fmt.Errorf("%w: %w", ErrHandshakeFailed, err)
	}

	if !stopClosingOnEnd() {
		_ = sshConn.Close()

		return nil, fmt.Errorf("%w: %w", ErrHandshakeFailed, context.Cause(ctx))
	}

	// The deadline bounded the handshake only. The session's own traffic must not inherit it, or
	// every dump or copy longer than the handshake bound would be cut off mid-stream.
	if err := conn.SetDeadline(time.Time{}); err != nil {
		_ = sshConn.Close()

		return nil, fmt.Errorf("failed to clear the SSH handshake deadline: %w", err)
	}

	return ssh.NewClient(sshConn, channels, requests), nil
}

func DialConnOverTCP(ctx context.Context, address string) (net.Conn, error) {
	dialer := net.Dialer{Timeout: DialTimeout}

	return dialer.DialContext(ctx, "tcp", address)
}
