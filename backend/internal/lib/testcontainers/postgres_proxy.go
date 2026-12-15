package containers

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgproto3"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/background"
)

type PostgresProxyEvent struct {
	Username         string
	ConnectionID     int
	BackendPID       int
	Destination      Endpoint
	IsReplication    bool
	Kind             string
	Command          string
	SystemIdentifier string
	TransferredBytes int
}

type PostgresProxyCommandBarrier struct {
	Prefix       string
	Reached      chan PostgresProxyEvent
	Release      chan struct{}
	hasTriggered bool
}

type PostgresProxyRoute struct {
	SQLDestination         Endpoint
	ReplicationDestination Endpoint
}

type PostgresProxy struct {
	responseFragmentSize int
	commandBarrier       *PostgresProxyCommandBarrier
	transferGate         *PostgresTransferGate
	isUnavailable        bool
	isReplicationBlocked bool

	Endpoint               Endpoint
	mu                     sync.Mutex
	sqlDestination         Endpoint
	replicationDestination Endpoint
	scriptedDestinations   []Endpoint
	events                 []PostgresProxyEvent
	connections            map[int]net.Conn
	nextConnectionID       int
	runs                   *background.Group
	tls                    *postgresProxyTLS
}

// postgresProxyTLS terminates TLS on both legs, so the proxy can read the protocol of a source that
// requires TLS while each leg keeps verify-full against the run's test authority.
type postgresProxyTLS struct {
	authority *TestCertificateAuthority
	server    *tls.Config
}

type PostgresProxyOption func(t *testing.T, proxy *PostgresProxy)

// WithProxyTLS makes the proxy present the source's own server certificate, which must also name
// the proxy's loopback address, and verify the source against the same authority. SCRAM channel
// binding hashes the certificate the client sees into the authentication, so any other certificate
// would make the source refuse every login through the proxy.
func WithProxyTLS(authority *TestCertificateAuthority, certificate ServerCertificate) PostgresProxyOption {
	return func(t *testing.T, proxy *PostgresProxy) {
		t.Helper()

		keyPair, err := tls.X509KeyPair([]byte(certificate.CertificatePEM), []byte(certificate.KeyPEM))
		require.NoError(t, err)
		proxy.tls = &postgresProxyTLS{
			authority: authority,
			server:    &tls.Config{Certificates: []tls.Certificate{keyPair}, MinVersion: tls.VersionTLS12},
		}
	}
}

func StartPostgresProxy(t *testing.T, source Endpoint, options ...PostgresProxyOption) *PostgresProxy {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	host, portText, err := net.SplitHostPort(listener.Addr().String())
	require.NoError(t, err)
	port, err := strconv.Atoi(portText)
	require.NoError(t, err)
	proxy := &PostgresProxy{
		Endpoint:       Endpoint{Host: host, Port: port},
		sqlDestination: source, replicationDestination: source,
		connections: make(map[int]net.Conn),
		runs:        background.New(background.Deps{Logger: slog.New(slog.DiscardHandler)}),
	}
	for _, option := range options {
		option(t, proxy)
	}

	t.Cleanup(func() {
		cancel()
		_ = listener.Close()
		proxy.CutConnections()
		_ = proxy.runs.Wait(context.WithoutCancel(ctx))
	})
	proxy.runs.Go(ctx, "postgres_proxy", func(ctx context.Context) error {
		for {
			client, acceptErr := listener.Accept()
			if acceptErr != nil {
				return nil
			}
			proxy.mu.Lock()
			proxy.nextConnectionID++
			connectionID := proxy.nextConnectionID
			proxy.connections[connectionID] = client
			proxy.mu.Unlock()
			proxy.runs.Go(ctx, "postgres_proxy_connection", func(ctx context.Context) error {
				defer func() { _ = client.Close() }()
				defer func() {
					proxy.mu.Lock()
					delete(proxy.connections, connectionID)
					proxy.mu.Unlock()
				}()
				return proxy.forward(ctx, client, connectionID)
			})
		}
	})
	return proxy
}

func (p *PostgresProxy) Route(route PostgresProxyRoute) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sqlDestination = route.SQLDestination
	p.replicationDestination = route.ReplicationDestination
}

func (p *PostgresProxy) SetResponseFragmentSize(size int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.responseFragmentSize = size
}

func (p *PostgresProxy) CutConnection(connectionID int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if connection := p.connections[connectionID]; connection != nil {
		_ = connection.Close()
	}
}

func (p *PostgresProxy) HoldCommand(prefix string) *PostgresProxyCommandBarrier {
	p.mu.Lock()
	defer p.mu.Unlock()
	barrier := &PostgresProxyCommandBarrier{
		Prefix:  prefix,
		Reached: make(chan PostgresProxyEvent, 1),
		Release: make(chan struct{}),
	}
	p.commandBarrier = barrier
	return barrier
}

func (p *PostgresProxy) RouteNext(destinations ...Endpoint) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.scriptedDestinations = append(p.scriptedDestinations, destinations...)
}

func (p *PostgresProxy) CutConnections() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, connection := range p.connections {
		_ = connection.Close()
	}
}

func (p *PostgresProxy) GetEvents() []PostgresProxyEvent {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]PostgresProxyEvent(nil), p.events...)
}

func (p *PostgresProxy) record(event PostgresProxyEvent) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, event)
}

func (p *PostgresProxy) forward(ctx context.Context, rawClient net.Conn, connectionID int) error {
	stopClosingClient := context.AfterFunc(ctx, func() { _ = rawClient.Close() })
	defer stopClosingClient()
	client, startupPacket, err := p.acceptStartup(ctx, rawClient)
	if err != nil {
		return err
	}

	var startup pgproto3.StartupMessage
	if err := startup.Decode(startupPacket[4:]); err != nil {
		return err
	}
	isReplication := startup.Parameters["replication"] != "" && startup.Parameters["replication"] != "false"
	p.mu.Lock()
	destination := p.sqlDestination
	if isReplication {
		destination = p.replicationDestination
	}

	if len(p.scriptedDestinations) > 0 {
		destination = p.scriptedDestinations[0]
		p.scriptedDestinations = p.scriptedDestinations[1:]
	}
	p.mu.Unlock()
	event := PostgresProxyEvent{
		Username:      startup.Parameters["user"],
		ConnectionID:  connectionID,
		Destination:   destination,
		IsReplication: isReplication,
	}
	p.mu.Lock()
	isBlocked := p.isUnavailable || (isReplication && p.isReplicationBlocked)
	p.mu.Unlock()

	if isBlocked {
		event.Kind = "unavailable"
		p.record(event)
		return nil
	}

	defer func() { closedEvent := event; closedEvent.Kind = "closed"; p.record(closedEvent) }()
	source, err := (&net.Dialer{}).DialContext(
		ctx,
		"tcp",
		net.JoinHostPort(destination.Host, strconv.Itoa(destination.Port)),
	)
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	rawSource := source
	stopClosingSource := context.AfterFunc(ctx, func() { _ = rawSource.Close() })
	defer stopClosingSource()

	source, err = p.secureUpstream(ctx, source, destination)
	if err != nil {
		event.Kind = "refused"
		p.record(event)
		return err
	}

	if _, err := source.Write(startupPacket); err != nil {
		return err
	}

	ctx, cancelForwarding := context.WithCancel(ctx)
	defer cancelForwarding()

	var queryMu sync.Mutex
	lastQuery := ""
	responsesDone := make(chan struct{})
	p.runs.Go(ctx, "postgres_proxy_responses", func(context.Context) error {
		defer close(responsesDone)
		defer func() { _ = client.Close() }()
		isStreaming := false
		backendPID := 0

		for {
			packet, readErr := readPostgresProxyPacket(source, false)
			if readErr != nil {
				return nil
			}

			responseEvent := event
			responseEvent.BackendPID = backendPID

			queryMu.Lock()
			transferCommand := lastQuery
			queryMu.Unlock()

			p.mu.Lock()
			gate := p.transferGate
			hasBackupData := len(packet) > 6 && packet[0] == 'd' && packet[5] == 'd'
			shouldHoldTransfer := hasBackupData && gate != nil && !gate.hasTriggered &&
				strings.HasPrefix(transferCommand, "BASE_BACKUP")
			if shouldHoldTransfer {
				gate.hasTriggered = true
			}
			p.mu.Unlock()

			packetSize := len(packet)
			switch packet[0] {
			case 'K':
				if len(packet) >= 9 {
					backendPID = int(binary.BigEndian.Uint32(packet[5:9]))
				}
			case 'R':
				if len(packet) >= 9 && binary.BigEndian.Uint32(packet[5:9]) == 0 {
					responseEvent.Kind = "authenticated"
					p.record(responseEvent)
				}
			case 'D':
				queryMu.Lock()
				command := lastQuery
				queryMu.Unlock()
				if command == "IDENTIFY_SYSTEM" ||
					command == "SELECT system_identifier::text FROM pg_control_system()" {
					var row pgproto3.DataRow
					if row.Decode(packet[5:]) == nil && (len(row.Values) == 4 || len(row.Values) == 1) {
						responseEvent.Kind = "identified"
						responseEvent.SystemIdentifier = string(row.Values[0])
						p.record(responseEvent)
					}
				}
			case 'W':
				isStreaming = true
				responseEvent.Kind = "streaming"
				p.record(responseEvent)
			}

			p.mu.Lock()
			fragmentSize := p.responseFragmentSize
			if isStreaming {
				fragmentSize = 0
			}
			p.mu.Unlock()

			for len(packet) > 0 {
				writeSize := len(packet)
				if fragmentSize > 0 && writeSize > fragmentSize {
					writeSize = fragmentSize
				}
				written, err := client.Write(packet[:writeSize])
				if err != nil {
					return nil
				}
				packet = packet[written:]
			}

			if shouldHoldTransfer {
				responseEvent.Kind = "transfer"
				responseEvent.Command = transferCommand
				responseEvent.TransferredBytes = packetSize - 6
				p.record(responseEvent)
				gate.Reached <- responseEvent
				select {
				case <-gate.release:
				case <-ctx.Done():
					return nil
				}
			}
		}
	})
	for {
		packet, readErr := readPostgresProxyPacket(client, false)
		if readErr != nil {
			break
		}
		command := ""
		switch packet[0] {
		case 'Q':
			command = strings.TrimSpace(strings.TrimRight(string(packet[5:]), "\x00;"))
			limitedCommand, err := p.limitBackupTransfer(command)
			if err != nil {
				return err
			}

			if limitedCommand != command {
				command = limitedCommand
				packet, err = (&pgproto3.Query{String: command}).Encode(nil)
				if err != nil {
					return fmt.Errorf("encode rate-limited backup command: %w", err)
				}
			}
		case 'P':
			var parsed pgproto3.Parse
			if err := parsed.Decode(packet[5:]); err != nil {
				return err
			}
			command = strings.TrimSpace(parsed.Query)
		}

		if command != "" {
			queryMu.Lock()
			lastQuery = command
			queryMu.Unlock()
			commandEvent := event
			commandEvent.Kind = "command"
			commandEvent.Command = command
			p.record(commandEvent)
			p.mu.Lock()
			barrier := p.commandBarrier
			shouldHold := barrier != nil && !barrier.hasTriggered && strings.HasPrefix(command, barrier.Prefix)
			if shouldHold {
				barrier.hasTriggered = true
			}
			p.mu.Unlock()

			if shouldHold {
				barrier.Reached <- commandEvent
				select {
				case <-barrier.Release:
				case <-ctx.Done():
					return nil
				}
			}
		}

		if _, err := source.Write(packet); err != nil {
			break
		}
	}

	cancelForwarding()
	_ = source.Close()
	<-responsesDone

	return nil
}

func readPostgresProxyPacket(reader io.Reader, isStartup bool) ([]byte, error) {
	headerSize := 5
	if isStartup {
		headerSize = 4
	}
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(reader, header); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(header[headerSize-4:])
	if size < 4 || size > 64*1024*1024 {
		return nil, fmt.Errorf("invalid PostgreSQL packet size: %d", size)
	}
	body := make([]byte, int(size)-4)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}
	return append(header, body...), nil
}

const (
	postgresSSLRequestCode    = 80877103
	postgresGSSENCRequestCode = 80877104
)

// acceptStartup answers the client's encryption requests and returns the connection the startup
// message arrived on. Without TLS mode the proxy refuses encryption; with it, the client
// must encrypt.
func (p *PostgresProxy) acceptStartup(ctx context.Context, client net.Conn) (net.Conn, []byte, error) {
	for {
		packet, err := readPostgresProxyPacket(client, true)
		if err != nil {
			return client, nil, err
		}

		code := uint32(0)
		if len(packet) == 8 {
			code = binary.BigEndian.Uint32(packet[4:])
		}

		switch {
		case code == postgresSSLRequestCode && p.tls != nil:
			if _, err := client.Write([]byte("S")); err != nil {
				return client, nil, err
			}

			secured := tls.Server(client, p.tls.server)
			if err := secured.HandshakeContext(ctx); err != nil {
				return client, nil, fmt.Errorf("client TLS handshake: %w", err)
			}

			client = secured
		case code == postgresSSLRequestCode || code == postgresGSSENCRequestCode:
			if _, err := client.Write([]byte("N")); err != nil {
				return client, nil, err
			}
		default:
			if _, isSecured := client.(*tls.Conn); p.tls != nil && !isSecured {
				return client, nil, fmt.Errorf("client started without TLS")
			}

			return client, packet, nil
		}
	}
}

// secureUpstream negotiates TLS with the source and verifies its certificate for the destination
// address, as libpq's verify-full does.
func (p *PostgresProxy) secureUpstream(ctx context.Context, source net.Conn, destination Endpoint) (net.Conn, error) {
	if p.tls == nil {
		return source, nil
	}

	request := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, 8), postgresSSLRequestCode)
	if _, err := source.Write(request); err != nil {
		return source, err
	}

	answer := make([]byte, 1)
	if _, err := io.ReadFull(source, answer); err != nil {
		return source, err
	}

	if answer[0] != 'S' {
		return source, fmt.Errorf("source %s refused TLS", destination.Host)
	}

	secured := tls.Client(source, p.tls.authority.GetClientTLS(destination.Host))
	if err := secured.HandshakeContext(ctx); err != nil {
		return source, fmt.Errorf("source TLS handshake: %w", err)
	}

	return secured, nil
}
