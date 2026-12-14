package ftp

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/iox"
)

func TestSilentTransferReply(t *testing.T) {
	t.Parallel()
	var config net.ListenConfig
	listen := func() *net.TCPListener {
		listener, err := config.Listen(t.Context(), "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		t.Cleanup(func() { _ = listener.Close() })
		tcp, ok := listener.(*net.TCPListener)
		require.True(t, ok)
		return tcp
	}
	control, data := listen(), listen()
	address, ok := control.Addr().(*net.TCPAddr)
	require.True(t, ok)
	finished := make(chan error, 1)
	go func() { finished <- serveWithoutTransferReply(control, data) }()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	server := ftpServer{
		provider: New(Deps{Repositories: Repositories{}, FieldEncryptor: nil}),
		settings: Settings{Host: "127.0.0.1", Port: address.Port, Username: "reader"},
	}
	reader := iox.NewResumingReader(iox.ResumingReaderSpec{
		StreamCtx: ctx, TotalBytes: 7, StallTimeout: 200 * time.Millisecond,
		OpenAtOffset: func(attempt context.Context, offset int64) (io.ReadCloser, error) {
			return server.retrieveFileFromOffset(attempt, "archive", offset)
		},
	})
	content, err := io.ReadAll(reader)
	require.Equal(t, "archive", string(content))
	require.ErrorContains(t, err, "failed to close response")
	require.NoError(t, ctx.Err())
	select {
	case err := <-finished:
		require.ErrorIs(t, err, io.EOF)
	case <-ctx.Done():
		t.Fatal("control connection remained open")
	}
}

func serveWithoutTransferReply(control, data *net.TCPListener) error {
	conn, err := control.Accept()
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	server := textproto.NewConn(conn)
	_, port, err := net.SplitHostPort(data.Addr().String())
	if err != nil {
		return err
	}
	replies := map[string]string{
		"USER": "230 Logged in",
		"FEAT": "500 Unsupported",
		"TYPE": "200 Binary",
		"EPSV": "229 Entering Extended Passive Mode (|||" + port + "|)",
		"RETR": "150 Opening data connection",
	}
	if err = server.PrintfLine("220 Ready"); err != nil {
		return err
	}
	for {
		line, err := server.ReadLine()
		if err != nil {
			return err
		}
		command, _, _ := strings.Cut(line, " ")
		reply, ok := replies[command]
		if !ok {
			return fmt.Errorf("unexpected FTP command %s", command)
		}
		if err = server.PrintfLine("%s", reply); err != nil {
			return err
		}
		if command == "RETR" {
			break
		}
	}
	transfer, err := data.Accept()
	if err != nil {
		return err
	}
	_, err = io.WriteString(transfer, "archive")
	_ = transfer.Close()
	if err != nil {
		return err
	}
	_, err = server.ReadLine()
	return err
}
