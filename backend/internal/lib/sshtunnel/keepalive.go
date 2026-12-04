package sshtunnel

import (
	"time"

	"databasus-backend/internal/lib/sshclient"
)

func (f *Forwarder) runKeepalive() {
	ticker := time.NewTicker(sshclient.KeepaliveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-f.done:
			return
		case <-ticker.C:
			f.clientMutex.Lock()
			client := f.client
			f.clientMutex.Unlock()

			if client == nil {
				continue
			}

			if !sshclient.IsKeepaliveAnsweredWithin(client, sshclient.KeepaliveTimeout, f.done) {
				f.logger.WarnContext(f.lifetime, "ssh tunnel keepalive went unanswered, reconnecting on next use")
				f.discardClient(client)
			}
		}
	}
}
