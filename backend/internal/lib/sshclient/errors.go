package sshclient

import "errors"

var (
	ErrUnknownAuthType = errors.New("invalid SSH auth type")
	// ErrPrivateKeyUnusable is a private key that does not parse, or a passphrase that does not open
	// it.
	ErrPrivateKeyUnusable = errors.New("failed to parse the SSH private key")
	ErrDialFailed         = errors.New("failed to dial the SSH host")
	// ErrHandshakeFailed is a server that answered but broke off the handshake before it asked for
	// the credentials.
	ErrHandshakeFailed = errors.New("the SSH handshake failed")
	// ErrCredentialsRefused is a server that asked for the credentials and refused them.
	ErrCredentialsRefused = errors.New("the SSH host refused the credentials")
)
