package providers

import (
	"net/http"
	"time"
)

// sendTimeout bounds one request of a provider even when the caller's context has no deadline.
const sendTimeout = 30 * time.Second

// NewHTTPClient returns a client with the send timeout. A nil transport uses a copy of the default
// one, which takes the proxy from the environment. The copy keeps its own connection pool, because
// closing the idle connections of the shared default transport also breaks a connection that a
// send has just taken from it.
//
// Why the client may send requests to any address:
//
// The client sends requests to any address and follows redirects. Internal addresses are allowed
// too. This is intended. Security audits often report it as server-side request forgery (SSRF),
// but it is not a bug to fix.
//
//   - Databasus is self-hosted. Users often send notifications to a chat server or a webhook in
//     their own private network, so localhost and private addresses are normal destinations.
//     Blocking them would break those users.
//   - Only a user who may save a notifier, a workspace member or higher, may choose where a request
//     goes. A viewer may only test a notifier that is already saved. The notifiers spec states both
//     rules.
//   - When a send fails, the user sees the response of the destination, because they need it to fix
//     their endpoint. ReadErrorBody cuts that response to MaxErrorBodyBytes.
//
// As a result, a workspace member can reach every address the server can reach and read error
// responses from it. An administrator who wants to narrow that reach limits the server's network,
// for example with a firewall.
func NewHTTPClient(transport http.RoundTripper) *http.Client {
	if transport == nil {
		transport = newDefaultTransport()
	}

	return &http.Client{Transport: transport, Timeout: sendTimeout, CheckRedirect: nil, Jar: nil}
}

func newDefaultTransport() http.RoundTripper {
	defaultTransport, isHTTPTransport := http.DefaultTransport.(*http.Transport)
	if !isHTTPTransport {
		return http.DefaultTransport
	}

	return defaultTransport.Clone()
}
