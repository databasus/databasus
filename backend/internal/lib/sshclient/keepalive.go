package sshclient

import (
	"time"

	"golang.org/x/crypto/ssh"
)

const (
	KeepaliveInterval = 30 * time.Second
	KeepaliveTimeout  = 15 * time.Second
)

type KeepaliveSpec struct {
	// Interval and Timeout zero or negative select KeepaliveInterval and KeepaliveTimeout.
	Interval time.Duration
	Timeout  time.Duration
	// Done ends the loop. A check in flight is abandoned and does not count as unanswered.
	Done <-chan struct{}
	// GetClient returns the connection to check on this tick, or nil to skip the tick.
	GetClient func() *ssh.Client
	// OnUnanswered runs when a check goes unanswered. It returns whether the loop goes on.
	OnUnanswered func(client *ssh.Client) (shouldContinue bool)
}

// RunKeepalive checks the connection on a ticker until Done closes or OnUnanswered stops it. A link
// that died without a TCP reset never fails a read, so only this check notices it.
func RunKeepalive(spec KeepaliveSpec) {
	interval := durationOr(spec.Interval, KeepaliveInterval)
	timeout := durationOr(spec.Timeout, KeepaliveTimeout)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-spec.Done:
			return
		case <-ticker.C:
			client := spec.GetClient()
			if client == nil {
				continue
			}

			if IsKeepaliveAnsweredWithin(client, timeout, spec.Done) {
				continue
			}

			select {
			case <-spec.Done:
				return
			default:
			}

			if !spec.OnUnanswered(client) {
				return
			}
		}
	}
}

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

func durationOr(value, fallback time.Duration) time.Duration {
	if value <= 0 {
		return fallback
	}

	return value
}
