package containers

import (
	"context"
	"io"
	"net"
	"strconv"
	"testing"
)

func StartLoopbackForwarder(t *testing.T, target Endpoint) Endpoint {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", loopbackIP+":0")
	if err != nil {
		t.Fatal(err)
	}

	targetAddress := net.JoinHostPort(target.Host, strconv.Itoa(target.Port))
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(func() {
		cancel()
		_ = listener.Close()
	})

	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = client.Close() }()

				upstream, err := (&net.Dialer{}).DialContext(ctx, "tcp", targetAddress)
				if err != nil {
					return
				}
				defer func() { _ = upstream.Close() }()

				done := make(chan struct{}, 2)
				go func() { _, _ = io.Copy(upstream, client); done <- struct{}{} }()
				go func() { _, _ = io.Copy(client, upstream); done <- struct{}{} }()

				select {
				case <-done:
				case <-ctx.Done():
				}
			}()
		}
	}()

	address, isTCPAddress := listener.Addr().(*net.TCPAddr)
	if !isTCPAddress {
		t.Fatalf("expected TCP listener address, got %T", listener.Addr())
	}

	return Endpoint{Host: loopbackIP, Port: address.Port}
}
