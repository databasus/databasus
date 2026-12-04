package sshclient

import (
	"time"

	"golang.org/x/crypto/ssh"
)

const (
	KeepaliveInterval = 30 * time.Second
	KeepaliveTimeout  = 15 * time.Second
)

// IsKeepaliveAnsweredWithin asks the server for a reply. abandon gives up early, such as when the
// session's owner closes.
//
// ssh.SendRequest takes no timeout and blocks forever on a connection that died without a FIN - the
// exact failure keepalive exists to detect - so it must never run on a goroutine anything waits for.
// The orphaned goroutine unblocks once the caller closes the client.
func IsKeepaliveAnsweredWithin(client *ssh.Client, budget time.Duration, abandon <-chan struct{}) bool {
	keepaliveAnswer := make(chan error, 1)

	go func() {
		_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
		keepaliveAnswer <- err
	}()

	timer := time.NewTimer(budget)
	defer timer.Stop()

	select {
	case err := <-keepaliveAnswer:
		return err == nil
	case <-timer.C:
		return false
	case <-abandon:
		return false
	}
}
