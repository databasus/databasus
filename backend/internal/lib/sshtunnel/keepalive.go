package sshtunnel

import (
	"golang.org/x/crypto/ssh"

	"databasus-backend/internal/lib/sshclient"
)

func (f *Forwarder) runKeepalive() {
	sshclient.RunKeepalive(sshclient.KeepaliveSpec{
		Interval: 0,
		Timeout:  0,
		Done:     f.done,
		GetClient: func() *ssh.Client {
			f.clientMutex.Lock()
			defer f.clientMutex.Unlock()

			return f.client
		},
		OnUnanswered: func(client *ssh.Client) bool {
			f.logger.WarnContext(f.lifetime, "ssh tunnel keepalive went unanswered, reconnecting on next use")
			f.discardClient(client)

			return true
		},
	})
}
