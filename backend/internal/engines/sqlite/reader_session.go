package sqlite

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"

	"databasus-backend/internal/engines/sqlite/readerprotocol"
	"databasus-backend/internal/lib/sshexec"
)

// readerSession is the SQLite reader running on the server for one request. Its stdin stays open
// until the session ends, because the reader exits as soon as its stdin closes.
type readerSession struct {
	session *sshexec.Session
	stdout  *bufio.Reader
}

type readerSessionSpec struct {
	settings Settings
	builds   ReaderBuilds
	request  readerprotocol.Request
	logger   *slog.Logger
}

// startReaderSession delivers the reader for the server's platform and sends it the request. The
// request goes only after the ready line: busybox head reads its input through a stdio buffer, so
// bytes sent right behind the build could vanish into it.
func startReaderSession(ctx context.Context, spec readerSessionSpec) (*readerSession, error) {
	session, err := sshexec.Start(ctx, sshexec.StartSpec{
		Settings:          spec.settings.SSH,
		Command:           readerCommand(),
		Logger:            spec.logger,
		KeepaliveInterval: 0,
		KeepaliveTimeout:  0,
	})
	if err != nil {
		return nil, classifySessionError(err)
	}

	started := &readerSession{session: session, stdout: bufio.NewReader(session.Stdout)}

	if err := started.deliverReader(spec); err != nil {
		return nil, err
	}

	requestLine, err := readerprotocol.EncodeRequestLine(spec.request)
	if err != nil {
		started.abandon()

		return nil, err
	}

	if _, err := started.session.Stdin.Write(requestLine); err != nil {
		return nil, started.endWith(fmt.Errorf("send the request to the SQLite reader: %w", err))
	}

	return started, nil
}

func (r *readerSession) deliverReader(spec readerSessionSpec) error {
	platformLine, err := r.stdout.ReadString('\n')
	if err != nil {
		return r.endWith(fmt.Errorf("read the platform of the server: %w", err))
	}

	architecture, isSupported := parsePlatform(platformLine)
	if !isSupported {
		r.abandon()

		return &ConnectionError{
			Failure: ConnectionFailureHostPlatformUnsupported,
			Err:     fmt.Errorf("%w: %s", ErrHostPlatformUnsupported, strings.TrimSpace(platformLine)),
		}
	}

	build, buildSize, err := spec.builds.openBuild(architecture)
	if err != nil {
		r.abandon()

		return err
	}
	defer func() { _ = build.Close() }()

	if _, err := io.WriteString(r.session.Stdin, strconv.FormatInt(buildSize, 10)+"\n"); err != nil {
		return r.endWith(fmt.Errorf("send the size of the SQLite reader: %w", err))
	}

	if _, err := io.Copy(r.session.Stdin, build); err != nil {
		return r.endWith(fmt.Errorf("send the SQLite reader: %w", err))
	}

	readyLine, err := r.stdout.ReadString('\n')
	if err != nil {
		return r.endWith(ErrReaderNotReady)
	}

	if strings.TrimSuffix(readyLine, "\n") != readerprotocol.ReadyLine {
		r.abandon()

		return fmt.Errorf("%w: %q", ErrUnexpectedReaderOutput, readyLine)
	}

	return nil
}

// endWith waits for the shell after a step failed, because its exit code and stderr say why better
// than the broken pipe the step saw. A session that ended without an error of its own returns
// stepErr.
func (r *readerSession) endWith(stepErr error) error {
	_ = r.session.Stdin.Close()

	if err := r.session.Wait(); err != nil {
		return classifySessionError(err)
	}

	return stepErr
}

// wait takes the reader's exit after its answer. Stdin stays open until then, so the reader does not
// take the end of its input for a cancellation.
func (r *readerSession) wait() error {
	err := r.session.Wait()
	if err != nil {
		return classifySessionError(err)
	}

	return nil
}

func (r *readerSession) abandon() {
	r.session.Close()
	_ = r.session.Wait()
}
