package containers

import (
	"bufio"
	"net"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSwitchableProxy(t *testing.T) {
	t.Parallel()

	t.Run("sends the next connection to the new target after a switch", func(t *testing.T) {
		t.Parallel()
		firstTarget := startOneLineGreetingListener(t, "first")
		secondTarget := startOneLineGreetingListener(t, "second")
		proxy := StartSwitchableProxy(t, firstTarget)

		greetingBeforeSwitch := readGreetingThrough(t, proxy.Endpoint)
		proxy.SwitchTarget(secondTarget)
		greetingAfterSwitch := readGreetingThrough(t, proxy.Endpoint)

		assert.Equal(t, "first", greetingBeforeSwitch)
		assert.Equal(t, "second", greetingAfterSwitch)
	})
}

func startOneLineGreetingListener(t *testing.T, greeting string) Endpoint {
	t.Helper()

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		for {
			connection, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}

			_, _ = connection.Write([]byte(greeting + "\n"))
			_ = connection.Close()
		}
	}()

	listenerAddr, isTCPAddr := listener.Addr().(*net.TCPAddr)
	require.True(t, isTCPAddr)

	return Endpoint{Host: "127.0.0.1", Port: listenerAddr.Port}
}

func readGreetingThrough(t *testing.T, endpoint Endpoint) string {
	t.Helper()

	var dialer net.Dialer

	connection, err := dialer.DialContext(t.Context(), "tcp",
		net.JoinHostPort(endpoint.Host, strconv.Itoa(endpoint.Port)))
	require.NoError(t, err)
	t.Cleanup(func() { _ = connection.Close() })

	greeting, err := bufio.NewReader(connection).ReadString('\n')
	require.NoError(t, err)

	return greeting[:len(greeting)-1]
}
