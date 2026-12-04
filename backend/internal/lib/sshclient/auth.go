package sshclient

import (
	"fmt"

	"golang.org/x/crypto/ssh"
)

// ValidateAuth fails on settings that cannot sign in at all, such as a private key that does not
// parse, so a caller can refuse them before it connects.
func ValidateAuth(settings Settings) error {
	_, err := buildAuthMethods(settings, func() {})

	return err
}

// buildAuthMethods calls onAttempt when the server asks for the credentials. A handshake that fails
// after that refused them; one that fails before never got that far, so the server or the network
// is at fault. The SSH library reports both with the same untyped error.
func buildAuthMethods(settings Settings, onAttempt func()) ([]ssh.AuthMethod, error) {
	switch settings.AuthType {
	case AuthTypePassword:
		return []ssh.AuthMethod{ssh.PasswordCallback(func() (string, error) {
			onAttempt()

			return settings.Password, nil
		})}, nil
	case AuthTypePrivateKey:
		signer, err := buildPrivateKeySigner(settings)
		if err != nil {
			return nil, err
		}

		return []ssh.AuthMethod{ssh.PublicKeysCallback(func() ([]ssh.Signer, error) {
			onAttempt()

			return []ssh.Signer{signer}, nil
		})}, nil
	}

	return nil, fmt.Errorf("%w: %s", ErrUnknownAuthType, settings.AuthType)
}

func buildPrivateKeySigner(settings Settings) (ssh.Signer, error) {
	if settings.PrivateKeyPassphrase == "" {
		signer, err := ssh.ParsePrivateKey([]byte(settings.PrivateKey))
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrPrivateKeyUnusable, err)
		}

		return signer, nil
	}

	signer, err := ssh.ParsePrivateKeyWithPassphrase(
		[]byte(settings.PrivateKey),
		[]byte(settings.PrivateKeyPassphrase),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPrivateKeyUnusable, err)
	}

	return signer, nil
}
