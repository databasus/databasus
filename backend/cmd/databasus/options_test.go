package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app"
	"databasus-backend/internal/lib/config"
)

func TestSelectCommand(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name                string
		arguments           []string
		expectedKind        commandKind
		expectedConsoleKind app.ConsoleCommandKind
	}{
		{name: "serves without command flags", arguments: nil, expectedKind: commandServe},
		{
			name:         "issues a token with the selected email",
			arguments:    []string{"--create-api-token", "--email=owner@example.com"},
			expectedKind: commandConsole, expectedConsoleKind: app.ConsoleCommandCreateAPIToken,
		},
		{
			name:         "selects password reset before token issuance with an empty password",
			arguments:    []string{"--new-password=", "--create-api-token", "--email=owner@example.com"},
			expectedKind: commandConsole, expectedConsoleKind: app.ConsoleCommandResetPassword,
		},
		{
			name:         "probes the storage with --test-storage",
			arguments:    []string{"--test-storage"},
			expectedKind: commandProbeStorage,
		},
		{
			name:                "lists administrators with --list-admins",
			arguments:           []string{"--list-admins"},
			expectedKind:        commandConsole,
			expectedConsoleKind: app.ConsoleCommandListAdmins,
		},
		{
			name: "creates an account with --create-user and --email",
			arguments: []string{
				"--create-user",
				"--email=owner@example.com",
				"--password=secret",
				"--role=admin",
			},
			expectedKind:        commandConsole,
			expectedConsoleKind: app.ConsoleCommandCreateUser,
		},
		{
			name:                "resets a password with --new-password and --email",
			arguments:           []string{"--new-password=secret", "--email=owner@example.com"},
			expectedKind:        commandConsole,
			expectedConsoleKind: app.ConsoleCommandResetPassword,
		},
		{
			name:                "disables the second factor with --disable-2fa",
			arguments:           []string{"--disable-2fa"},
			expectedKind:        commandConsole,
			expectedConsoleKind: app.ConsoleCommandDisableTwoFactor,
		},
		{
			name:                "resets the authenticator app with --reset-2fa and --email",
			arguments:           []string{"--reset-2fa", "--email=owner@example.com"},
			expectedKind:        commandConsole,
			expectedConsoleKind: app.ConsoleCommandResetTwoFactor,
		},
		{
			name:                "disables the second factor before resetting an app when both flags are given",
			arguments:           []string{"--reset-2fa", "--email=owner@example.com", "--disable-2fa"},
			expectedKind:        commandConsole,
			expectedConsoleKind: app.ConsoleCommandDisableTwoFactor,
		},
		{
			name:         "probes the storage first when several command flags are given",
			arguments:    []string{"--disable-2fa", "--list-admins", "--test-storage"},
			expectedKind: commandProbeStorage,
		},
		{
			name:                "lists administrators before creating an account when both flags are given",
			arguments:           []string{"--create-user", "--email=owner@example.com", "--list-admins"},
			expectedKind:        commandConsole,
			expectedConsoleKind: app.ConsoleCommandListAdmins,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			parsedOptions, err := parseOptions(testCase.arguments, io.Discard)
			require.NoError(t, err)

			command, err := selectCommand(parsedOptions)

			require.NoError(t, err)
			assert.Equal(t, testCase.expectedKind, command.kind)
			assert.Equal(t, testCase.expectedConsoleKind, command.console.Kind)
		})
	}

	refusedCases := []struct {
		name          string
		arguments     []string
		expectedError error
	}{
		{
			name:          "refuses --create-user with --new-password before --new-password resets anything",
			arguments:     []string{"--create-user", "--email=owner@example.com", "--new-password=secret"},
			expectedError: ErrCreateUserTakesPassword,
		},
		{
			name:          "refuses --create-user without --email",
			arguments:     []string{"--create-user", "--password=secret", "--role=admin"},
			expectedError: ErrEmailMissing,
		},
		{
			name:          "refuses token issuance without an email",
			arguments:     []string{"--create-api-token"},
			expectedError: ErrEmailMissing,
		},
		{
			name:          "refuses account creation with an empty reset password",
			arguments:     []string{"--create-user", "--email=ops@example.com", "--role=admin", "--new-password="},
			expectedError: ErrCreateUserTakesPassword,
		},
		{
			name:          "refuses --new-password without --email",
			arguments:     []string{"--new-password=secret"},
			expectedError: ErrEmailMissing,
		},
		{
			name:          "refuses --reset-2fa without --email",
			arguments:     []string{"--reset-2fa"},
			expectedError: ErrEmailMissing,
		},
	}

	for _, refusedCase := range refusedCases {
		t.Run(refusedCase.name, func(t *testing.T) {
			t.Parallel()

			parsedOptions, err := parseOptions(refusedCase.arguments, io.Discard)
			require.NoError(t, err)

			_, err = selectCommand(parsedOptions)

			require.ErrorIs(t, err, refusedCase.expectedError)
		})
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	t.Run("validates arguments before reading an unreadable profile", func(t *testing.T) {
		t.Parallel()
		profile := t.TempDir()
		path := filepath.Join(profile, "desktop.json")
		require.NoError(t, os.Mkdir(path, 0o700))
		_, err := os.ReadFile(path)
		require.Error(t, err)
		for _, scenario := range []struct {
			flag string
			code int
		}{{"--help", 0}, {"--reset-2fa", 1}, {"--list-admins", 1}} {
			command := exec.CommandContext(t.Context(), binaryPath, "--desktop-profile", profile, scenario.flag)
			command.Env = []string{}
			var stdout, stderr bytes.Buffer
			command.Stdout = &stdout
			command.Stderr = &stderr
			_ = command.Run()
			require.Equal(t, scenario.code, command.ProcessState.ExitCode())
			if scenario.flag == "--list-admins" {
				require.Contains(t, stdout.String(), "desktop.json")
				continue
			}
			require.Empty(t, stdout.String())
			if scenario.code == 0 {
				require.Contains(t, stderr.String(), "Usage of databasus")
				require.Contains(t, stderr.String(), "desktop-profile")
				require.Contains(t, stderr.String(), "Desktop profile directory")
			} else {
				require.Equal(t, ErrEmailMissing.Error()+"\n", stderr.String())
			}
		}
	})
	for _, helpFlag := range []string{"-h", "-help", "--help"} {
		t.Run("exits with zero on help with "+helpFlag, func(t *testing.T) {
			t.Parallel()

			var standardOutput, errorOutput bytes.Buffer

			exitCode := run(t.Context(), []string{helpFlag}, &standardOutput, &errorOutput)

			assert.Equal(t, 0, exitCode)
			assert.Contains(t, errorOutput.String(), "Usage of databasus")

			examples := make(map[string]bool)
			for line := range strings.Lines(errorOutput.String()) {
				command, arguments, _ := strings.Cut(strings.TrimSpace(line), " ")
				if command != "databasus" {
					continue
				}

				flag, _, _ := strings.Cut(arguments, " ")
				flag, _, _ = strings.Cut(flag, "=")
				if flag == "--create-user" && strings.Contains(arguments, "--password=") {
					flag = "--create-user with password"
				}

				examples[flag] = true
			}

			for _, command := range []string{
				"--create-user", "--create-user with password", "--create-api-token", "--list-admins", "--new-password",
				"--disable-2fa", "--reset-2fa", "healthcheck", "--test-storage",
			} {
				assert.True(t, examples[command], "missing example: %s", command)
			}

			assert.Contains(t, errorOutput.String(), "docker exec databasus databasus --help")
			assert.NotContains(t, standardOutput.String()+errorOutput.String(), "DATABASE_DSN")
		})
	}

	t.Run("exits with two on an unknown flag", func(t *testing.T) {
		t.Parallel()

		var standardOutput, errorOutput bytes.Buffer

		exitCode := run(t.Context(), []string{"--no-such-flag"}, &standardOutput, &errorOutput)

		assert.Equal(t, 2, exitCode)
		assert.Contains(t, errorOutput.String(), "Usage of databasus")
	})
}

func TestTelemetryAnnouncement(t *testing.T) {
	t.Parallel()
	t.Run("explains the selected profile when reports are enabled", func(t *testing.T) {
		t.Parallel()
		var output bytes.Buffer
		settings := config.Config{}
		announceTelemetry(&output, settings)
		assert.Equal(t, telemetryAnnouncer+"\n", output.String())
		output.Reset()
		settings.DesktopProfile = t.TempDir()
		announceTelemetry(&output, settings)
		assert.Contains(t, output.String(), "IS_DISABLE_ANONYMOUS_TELEMETRY=true")
		assert.Contains(t, output.String(), ".env file next to desktop.json in the selected profile, then restart")
		output.Reset()
		settings.IsDisableAnonymousTelemetry = true
		announceTelemetry(&output, settings)
		assert.Empty(t, output.String())
	})
}
