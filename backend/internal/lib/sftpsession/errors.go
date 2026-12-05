package sftpsession

import "errors"

var (
	// ErrSubsystemRefused is a server that signed the user in but refused the sftp subsystem.
	ErrSubsystemRefused = errors.New("the SSH server refused the SFTP subsystem")
	// ErrConnectionLost is a connection that keepalive found silent and closed.
	ErrConnectionLost = errors.New("the SSH connection was lost")
	ErrSessionClosed  = errors.New("the SFTP session is closed")
)
