package s3

import (
	"crypto/tls"
	"net"
	"net/http"
)

// Go keeps two idle connections per host by default, which drops connections as soon as more than
// two writes to one bucket run at once.
const s3MaxIdleConnsPerHost = 16

// sharedTransports keep the connections of every S3 storage. Clients are still built per call from
// freshly decrypted credentials. Only the connections are shared: S3 signs every request, so a
// changed key takes effect on the next request even over a connection opened before the change, and
// a changed endpoint lands in its own connection pool.
type sharedTransports struct {
	verifying     *http.Transport
	skippingCheck *http.Transport
}

func newSharedTransports() sharedTransports {
	return sharedTransports{verifying: newSharedTransport(false), skippingCheck: newSharedTransport(true)}
}

func (t sharedTransports) get(isSkipTLSVerify bool) *http.Transport {
	if isSkipTLSVerify {
		return t.skippingCheck
	}

	return t.verifying
}

func newSharedTransport(isSkipTLSVerify bool) *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout: s3ConnectTimeout,
		}).DialContext,
		TLSHandshakeTimeout:   s3TLSHandshakeTimeout,
		ResponseHeaderTimeout: s3ResponseTimeout,
		IdleConnTimeout:       s3IdleConnTimeout,
		MaxIdleConnsPerHost:   s3MaxIdleConnsPerHost,
		TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: isSkipTLSVerify,
		},
	}
}
