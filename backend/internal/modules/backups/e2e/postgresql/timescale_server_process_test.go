package postgresql

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app"
	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/engines/clienttools"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/config"
	"databasus-backend/internal/lib/shutdown"
	"databasus-backend/internal/lib/testwait"
)

const timescaleServerConfigArgument = "--timescale-server-config="

type timescaleServerConfig struct {
	Config            config.Config
	Address           string
	BlockedFiles      []string
	BlockedMarkerPath string
}

func TestTimescaleShutdownServer(t *testing.T) {
	configPath := ""
	for _, argument := range os.Args {
		if path, isConfigArgument := strings.CutPrefix(argument, timescaleServerConfigArgument); isConfigArgument {
			configPath = path
		}
	}
	if configPath == "" {
		return
	}

	encodedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var serverConfig timescaleServerConfig
	require.NoError(t, json.Unmarshal(encodedConfig, &serverConfig))

	environment, err := app.NewEnvironment(t.Context(), serverConfig.Config, clock.NewSystem())
	require.NoError(t, err)

	if environment.ClientToolsDir == "" {
		if workingDir, wdErr := os.Getwd(); wdErr == nil {
			if root, rootErr := clienttools.FindBundleRoot(workingDir); rootErr == nil {
				environment.ClientToolsDir = root
			}
		}
	}

	if len(serverConfig.BlockedFiles) > 0 {
		delay := apptest.NewReadDelay()
		delay.Hold(serverConfig.BlockedFiles[0], 0)
		environment.WrapBackupStorage = delay.Wrap
		if serverConfig.BlockedMarkerPath != "" {
			go func() {
				<-delay.GetBlocked()
				_ = os.WriteFile(serverConfig.BlockedMarkerPath, []byte("blocked"), 0o600)
			}()
		}
	}

	application, err := app.New(t.Context(), environment)
	require.NoError(t, err)

	stopCtx, stopListening := shutdown.ListenForStopSignal(t.Context())
	defer stopListening()
	_, err = application.Serve(stopCtx, serverConfig.Address)
	require.NoError(t, err)
}

type timescaleServerProcess struct {
	command           *exec.Cmd
	URL               string
	outputPath        string
	blockedMarkerPath string
	done              chan struct{}
	err               error
}

func startTimescaleServer(t *testing.T, serverConfig config.Config, blockedFiles ...string) *timescaleServerProcess {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	tempDir := t.TempDir()
	blockedMarkerPath := ""
	if len(blockedFiles) > 0 {
		blockedMarkerPath = filepath.Join(tempDir, "blocked.marker")
	}

	encodedConfig, err := json.Marshal(timescaleServerConfig{
		Config:            serverConfig,
		Address:           address,
		BlockedFiles:      blockedFiles,
		BlockedMarkerPath: blockedMarkerPath,
	})
	require.NoError(t, err)
	configPath := filepath.Join(tempDir, "server.json")
	require.NoError(t, os.WriteFile(configPath, encodedConfig, 0o600))

	executable, err := os.Executable()
	require.NoError(t, err)
	command := exec.CommandContext(
		t.Context(),
		executable,
		"-test.run=^TestTimescaleShutdownServer$",
		"-test.timeout=2m",
		"--",
		timescaleServerConfigArgument+configPath,
	)
	prepareServerProcess(command)
	command.Env = append(command.Environ(), "GORACE=atexit_sleep_ms=0")

	outputPath := filepath.Join(t.TempDir(), "server.log")
	output, err := os.Create(outputPath)
	require.NoError(t, err)
	command.Stdout = output
	command.Stderr = output

	process := &timescaleServerProcess{
		command:           command,
		URL:               "http://" + address,
		outputPath:        outputPath,
		blockedMarkerPath: blockedMarkerPath,
		done:              make(chan struct{}),
		err:               nil,
	}

	require.NoError(t, command.Start())
	go func() { process.err = command.Wait(); _ = output.Close(); close(process.done) }()

	t.Cleanup(func() {
		_ = command.Process.Kill()
		<-process.done
		if t.Failed() {
			log, _ := os.ReadFile(outputPath)
			t.Log(string(log))
		}
	})

	testwait.Until(t, "the server process accepts requests", func(ctx context.Context) error {
		select {
		case <-process.done:
			log, _ := os.ReadFile(outputPath)
			t.Fatalf("server exited before accepting requests: %v\n%s", process.err, log)
		default:
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, process.URL+"/api/v1/system/version", nil)
		if err != nil {
			return err
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return err
		}
		defer func() { _ = response.Body.Close() }()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("server answered %d", response.StatusCode)
		}
		return nil
	})

	return process
}

func (p *timescaleServerProcess) Stop(t *testing.T) {
	t.Helper()
	stoppedAt := time.Now()
	require.NoError(t, stopServerProcess(p.command))
	select {
	case <-p.done:
		require.NoError(t, p.err)
		assert.Less(t, time.Since(stoppedAt), 8*time.Second)
	case <-time.After(8 * time.Second):
		t.Fatal("the server did not exit within eight seconds after the stop signal")
	}
}
