package containers

import (
	"bytes"
	"context"
	"net"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// StartStallableProxy forwards TCP to target until the returned flag is set. From then on it neither
// answers nor hangs up, the way a network that died without a FIN behaves, so a test can check that a
// client notices through its keepalive rather than waiting forever.
func StartStallableProxy(t *testing.T, target Endpoint) (Endpoint, *atomic.Bool) {
	t.Helper()

	stall := proxyStall{
		isStalled:            &atomic.Bool{},
		resumed:              nil,
		downloadedBytes:      &atomic.Int64{},
		downloadedBytesLimit: 0,
		connectedClients:     &atomic.Int64{},
		hungUpClients:        &atomic.Int64{},
	}

	return startProxy(t, newProxyTarget(target), stall), stall.isStalled
}

// PausingProxy forwards TCP to its target and pauses every connection once the target has sent more
// than a set number of bytes, so a test holds a transfer midway without racing it. While paused it
// behaves as a stalled StartStallableProxy; Resume lets the held data through and never pauses again.
type PausingProxy struct {
	Endpoint Endpoint
	stall    proxyStall
}

func StartPausingProxy(t *testing.T, target Endpoint, downloadedBytesLimit int64) PausingProxy {
	t.Helper()

	stall := proxyStall{
		isStalled:            &atomic.Bool{},
		resumed:              make(chan struct{}),
		downloadedBytes:      &atomic.Int64{},
		downloadedBytesLimit: downloadedBytesLimit,
		connectedClients:     &atomic.Int64{},
		hungUpClients:        &atomic.Int64{},
	}

	return PausingProxy{Endpoint: startProxy(t, newProxyTarget(target), stall), stall: stall}
}

// IsPaused tells whether the target has sent more than the limit, so the transfer is held.
func (p PausingProxy) IsPaused() bool {
	return p.stall.isStalled.Load()
}

// HasEveryClientHungUp tells whether every client that connected has closed its side, which the
// proxy notices even while paused, when it forwards nothing.
func (p PausingProxy) HasEveryClientHungUp() bool {
	connectedClients := p.stall.connectedClients.Load()

	return connectedClients > 0 && p.stall.hungUpClients.Load() == connectedClients
}

func (p PausingProxy) Resume() {
	p.stall.isStalled.Store(false)
	close(p.stall.resumed)
}

// SwitchableProxy forwards TCP to a target the test can replace, the way an address keeps its name
// while the server behind it changes. A connection open at the switch stays with the previous target;
// the next one reaches the new target.
type SwitchableProxy struct {
	Endpoint Endpoint
	target   *atomic.Pointer[Endpoint]
}

func StartSwitchableProxy(t *testing.T, target Endpoint) SwitchableProxy {
	t.Helper()

	proxyTarget := newProxyTarget(target)
	stall := proxyStall{
		isStalled:            &atomic.Bool{},
		resumed:              nil,
		downloadedBytes:      &atomic.Int64{},
		downloadedBytesLimit: 0,
		connectedClients:     &atomic.Int64{},
		hungUpClients:        &atomic.Int64{},
	}

	return SwitchableProxy{Endpoint: startProxy(t, proxyTarget, stall), target: proxyTarget}
}

func (p SwitchableProxy) SwitchTarget(target Endpoint) {
	p.target.Store(&target)
}

func newProxyTarget(target Endpoint) *atomic.Pointer[Endpoint] {
	proxyTarget := &atomic.Pointer[Endpoint]{}
	proxyTarget.Store(&target)

	return proxyTarget
}

// proxyStall stalls every connection of a proxy at once. A zero downloadedBytesLimit stalls only on
// the flag, and a nil resumed never lets a stalled connection go on.
type proxyStall struct {
	isStalled            *atomic.Bool
	resumed              chan struct{}
	downloadedBytes      *atomic.Int64
	downloadedBytesLimit int64
	connectedClients     *atomic.Int64
	hungUpClients        *atomic.Int64
}

func (s proxyStall) countDownloaded(byteCount int) {
	if s.downloadedBytesLimit == 0 {
		return
	}

	downloadedBytes := s.downloadedBytes.Add(int64(byteCount))
	if downloadedBytes > s.downloadedBytesLimit && downloadedBytes-int64(byteCount) <= s.downloadedBytesLimit {
		s.isStalled.Store(true)
	}
}

// waitWhileStalled reports whether the connection goes on: at once when it is not stalled, after
// Resume when it is, and never before the test ends otherwise.
func (s proxyStall) waitWhileStalled(ctx context.Context) bool {
	if !s.isStalled.Load() {
		return true
	}

	select {
	case <-ctx.Done():
		return false
	case <-s.resumed:
		return true
	}
}

// startProxy reads the target for each new connection, so a switched target serves the next one.
func startProxy(t *testing.T, target *atomic.Pointer[Endpoint], stall proxyStall) Endpoint {
	t.Helper()

	var listenConfig net.ListenConfig

	proxy, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = proxy.Close() })

	go func() {
		for {
			clientConn, acceptErr := proxy.Accept()
			if acceptErr != nil {
				return
			}

			go pipeUntilStalled(t.Context(), clientConn, *target.Load(), stall)
		}
	}()

	proxyAddr, isTCPAddr := proxy.Addr().(*net.TCPAddr)
	require.True(t, isTCPAddr)

	return Endpoint{Host: "127.0.0.1", Port: proxyAddr.Port}
}

func pipeUntilStalled(
	ctx context.Context,
	clientConn net.Conn,
	target Endpoint,
	stall proxyStall,
) {
	defer func() { _ = clientConn.Close() }()

	dialer := net.Dialer{Timeout: 10 * time.Second}

	targetConn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(target.Host, strconv.Itoa(target.Port)))
	if err != nil {
		return
	}
	defer func() { _ = targetConn.Close() }()

	stall.connectedClients.Add(1)

	go holdClientWhileStalled(ctx, clientConn, targetConn, stall)

	buffer := make([]byte, 32*1024)
	for {
		readCount, readErr := targetConn.Read(buffer)
		// Neither answering nor hanging up is the whole point; unwinding at test end keeps that from
		// outliving the test.
		if !stall.waitWhileStalled(ctx) {
			return
		}

		if readCount > 0 {
			if _, writeErr := clientConn.Write(buffer[:readCount]); writeErr != nil {
				return
			}

			stall.countDownloaded(readCount)
		}

		if readErr != nil {
			return
		}
	}
}

// holdClientWhileStalled keeps reading the client while the proxy is stalled and holds what it sent
// until Resume, so the target still gets nothing, but a client that hangs up is noticed at once.
func holdClientWhileStalled(ctx context.Context, clientConn, targetConn net.Conn, stall proxyStall) {
	var heldBytes bytes.Buffer

	buffer := make([]byte, 32*1024)
	for {
		readCount, readErr := clientConn.Read(buffer)
		heldBytes.Write(buffer[:readCount])

		if readErr != nil {
			stall.hungUpClients.Add(1)
		} else if stall.isStalled.Load() {
			continue
		}

		if !stall.waitWhileStalled(ctx) {
			return
		}

		if heldBytes.Len() > 0 {
			if _, writeErr := targetConn.Write(heldBytes.Bytes()); writeErr != nil {
				return
			}

			heldBytes.Reset()
		}

		if readErr != nil {
			return
		}
	}
}
