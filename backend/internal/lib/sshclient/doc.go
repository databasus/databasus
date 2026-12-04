// Package sshclient signs in to an SSH server and keeps the session's liveness in check. The tunnel
// to a database behind a bastion and the remote command of the SQLite engine both connect through it,
// so the handshake bounds and the authentication rules exist once.
package sshclient
