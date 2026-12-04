package sshclient

import (
	"net"
	"strconv"
)

type AuthType string

const (
	AuthTypePassword   AuthType = "PASSWORD"
	AuthTypePrivateKey AuthType = "PRIVATE_KEY"
)

// Settings sign in to an SSH server: a bastion in front of a database, or the server that holds a
// SQLite file. The secrets are in clear text: the caller decrypts them where it reads them,
// immediately before connecting.
type Settings struct {
	Host                 string
	Port                 int
	Username             string
	AuthType             AuthType
	Password             string
	PrivateKey           string
	PrivateKeyPassphrase string
}

func (s Settings) GetAddress() string {
	return net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
}
