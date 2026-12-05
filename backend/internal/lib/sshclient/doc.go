// Package sshclient signs in to an SSH server and keeps the session's liveness in check. The tunnel
// to a database behind a bastion, the remote command of the SQLite engine and the SFTP session of the
// files engine all connect through it, so the handshake bounds, the authentication rules and the
// keepalive loop exist once.
package sshclient
