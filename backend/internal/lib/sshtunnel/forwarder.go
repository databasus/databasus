package sshtunnel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"databasus-backend/internal/lib/sshclient"
)

const acceptErrorBackoff = 100 * time.Millisecond

type OpenSpec struct {
	Settings sshclient.Settings
	Target   Endpoint
	Logger   *slog.Logger

	// HandshakeTimeout is passed to sshclient.DialSpec, whose comment says what zero selects.
	HandshakeTimeout time.Duration
}

// The local port stays fixed for the whole lifetime while the SSH client underneath is
// re-established on demand. The WAL supervisor copies the rewritten host and port once at startup
// and then runs for days, so a listener that moved after a network blip would leave it pointing at
// a dead port.
type Forwarder struct {
	target           Endpoint
	localEndpoint    Endpoint
	listener         net.Listener
	settings         sshclient.Settings
	bastionAddress   string
	logger           *slog.Logger
	handshakeTimeout time.Duration

	waitGroup sync.WaitGroup
	done      chan struct{}
	closeOnce sync.Once

	// Cancelled by Close so a redial in flight against an unreachable bastion gives up at once
	// instead of holding clientMutex for the full dial timeout.
	lifetime       context.Context
	cancelLifetime context.CancelFunc

	// Seam: a bastion whose TCP connect never completes is the only way to exercise Close
	// cancelling a redial in flight, and no real address does that reliably on every host.
	dialBastionConn func(ctx context.Context, address string) (net.Conn, error)

	clientMutex sync.Mutex
	client      *ssh.Client
	isClosed    bool
}

// Ctx bounds the first dial and handshake only. The forwarder outlives the request that opened it, so redials run
// on its own lifetime instead, and Close is what ends it.
func Open(ctx context.Context, spec OpenSpec) (*Forwarder, error) {
	if err := sshclient.ValidateAuth(spec.Settings); err != nil {
		return nil, err
	}

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("failed to open local SSH tunnel port: %w", err)
	}

	localAddress, isTCPAddress := listener.Addr().(*net.TCPAddr)
	if !isTCPAddress {
		_ = listener.Close()

		return nil, errors.New("failed to resolve the local SSH tunnel port")
	}

	bastionAddress := spec.Settings.GetAddress()

	// The accept and keepalive loops log from background goroutines, long after Open returned and
	// with no request scope of their own, so the tunnel they belong to has to be attached here.
	forwarderLogger := spec.Logger.With(
		slog.String("ssh_tunnel_host", bastionAddress),
		slog.String("ssh_tunnel_target", spec.Target.String()),
	)

	lifetime, cancelLifetime := context.WithCancel(context.WithoutCancel(ctx))

	forwarder := &Forwarder{
		target:           spec.Target,
		localEndpoint:    Endpoint{Host: "127.0.0.1", Port: localAddress.Port},
		listener:         listener,
		settings:         spec.Settings,
		bastionAddress:   bastionAddress,
		logger:           forwarderLogger,
		handshakeTimeout: spec.HandshakeTimeout,
		done:             make(chan struct{}),
		lifetime:         lifetime,
		cancelLifetime:   cancelLifetime,
		dialBastionConn:  sshclient.DialConnOverTCP,
	}

	forwarderLogger.InfoContext(ctx, "ssh tunnel opened", slog.Int("local_port", localAddress.Port))

	if err := forwarder.dialAndCacheBastion(ctx); err != nil {
		cancelLifetime()
		_ = listener.Close()

		return nil, err
	}

	forwarder.waitGroup.Go(forwarder.runAcceptLoop)
	forwarder.waitGroup.Go(forwarder.runKeepalive)

	return forwarder, nil
}

func (f *Forwarder) GetLocalEndpoint() Endpoint {
	return f.localEndpoint
}

func (f *Forwarder) Close() {
	f.closeOnce.Do(func() {
		f.logger.InfoContext(f.lifetime, "ssh tunnel closed")

		close(f.done)
		// Before taking clientMutex: a redial holding it aborts only once its context is cancelled.
		f.cancelLifetime()
		_ = f.listener.Close()
		f.markClosedAndCloseClient()
	})

	f.waitGroup.Wait()
}

func (f *Forwarder) runAcceptLoop() {
	for {
		localConn, err := f.listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}

			f.logger.WarnContext(f.lifetime, "ssh tunnel failed to accept a local connection", slog.Any("error", err))

			select {
			case <-f.done:
				return
			case <-time.After(acceptErrorBackoff):
				continue
			}
		}

		f.waitGroup.Go(func() { f.forwardConnection(localConn) })
	}
}

func (f *Forwarder) forwardConnection(localConn net.Conn) {
	targetConn, err := f.dialTarget()
	if err != nil {
		_ = localConn.Close()

		// Losing a connection to a concurrent Close is the expected shutdown race, not a fault.
		if !errors.Is(err, ErrForwarderClosed) {
			f.logger.WarnContext(f.lifetime, "ssh tunnel failed to reach the database", slog.Any("error", err))
		}

		return
	}

	// Both directions close both ends: whichever side finishes first unblocks the other, which
	// would otherwise sit in io.Copy until Close.
	closeBothEnds := func() {
		_ = localConn.Close()
		_ = targetConn.Close()
	}

	var copyGroup sync.WaitGroup

	copyGroup.Go(func() {
		defer closeBothEnds()

		_, _ = io.Copy(targetConn, localConn)
	})

	copyGroup.Go(func() {
		defer closeBothEnds()

		_, _ = io.Copy(localConn, targetConn)
	})

	copyGroup.Wait()
}

// The database client on the other end of the local port will not retry for us, so a session that
// died since the previous connection has to be replaced within this call.
func (f *Forwarder) dialTarget() (net.Conn, error) {
	client, err := f.getOrDialBastion()
	if err != nil {
		return nil, err
	}

	targetConn, err := client.Dial("tcp", f.target.String())
	if err == nil {
		return targetConn, nil
	}

	// A refused or filtered target is the database's problem, not the transport's: the bastion
	// answered. Discarding a healthy session here would re-authenticate on every connection.
	if _, isOpenChannelError := errors.AsType[*ssh.OpenChannelError](err); isOpenChannelError {
		return nil, fmt.Errorf("failed to reach the database through the SSH tunnel host: %w", err)
	}

	f.discardClient(client)

	client, err = f.getOrDialBastion()
	if err != nil {
		return nil, err
	}

	targetConn, err = client.Dial("tcp", f.target.String())
	if err != nil {
		return nil, fmt.Errorf("failed to reach the database through the SSH tunnel host: %w", err)
	}

	return targetConn, nil
}

func (f *Forwarder) getOrDialBastion() (*ssh.Client, error) {
	f.clientMutex.Lock()
	defer f.clientMutex.Unlock()

	if f.client != nil {
		return f.client, nil
	}

	ctx, cancel := context.WithTimeout(f.lifetime, sshclient.DialTimeout)
	defer cancel()

	if err := f.dialAndCacheBastionLocked(ctx); err != nil {
		return nil, err
	}

	return f.client, nil
}

func (f *Forwarder) dialAndCacheBastion(ctx context.Context) error {
	f.clientMutex.Lock()
	defer f.clientMutex.Unlock()

	return f.dialAndCacheBastionLocked(ctx)
}

func (f *Forwarder) dialAndCacheBastionLocked(ctx context.Context) error {
	// A connection accepted just before Close would otherwise open a session that nothing is left
	// to close, and hold Close in its Wait until the remote peer hangs up.
	if f.isClosed {
		return ErrForwarderClosed
	}

	client, err := sshclient.Dial(ctx, sshclient.DialSpec{
		Settings:         f.settings,
		HandshakeTimeout: f.handshakeTimeout,
		DialConn:         f.dialBastionConn,
	})
	if err != nil {
		f.logger.ErrorContext(ctx, "failed to connect to the ssh tunnel host", slog.Any("error", err))

		return fmt.Errorf("failed to connect to the SSH tunnel host: %w", err)
	}

	f.logger.DebugContext(ctx, "connected to the ssh tunnel host")

	f.client = client

	return nil
}

func (f *Forwarder) discardClient(deadClient *ssh.Client) {
	f.clientMutex.Lock()
	defer f.clientMutex.Unlock()

	if f.client != deadClient {
		return
	}

	_ = f.client.Close()
	f.client = nil
}

func (f *Forwarder) markClosedAndCloseClient() {
	f.clientMutex.Lock()
	defer f.clientMutex.Unlock()

	f.isClosed = true

	if f.client == nil {
		return
	}

	_ = f.client.Close()
	f.client = nil
}
