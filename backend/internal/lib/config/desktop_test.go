package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestDesktopSettings(t *testing.T) {
	t.Run("selects only the process installation mode before loading settings", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		require.NoError(
			t,
			os.WriteFile(".env", []byte("DATABASUS_INSTALLATION=docker\nIS_DISABLE_ANONYMOUS_TELEMETRY=true\n"), 0o600),
		)
		unsetVariable(t, "DATABASUS_INSTALLATION")
		t.Setenv("XDG_DATA_HOME", dir)
		t.Setenv("LOCALAPPDATA", dir)
		t.Setenv("APPDATA", t.TempDir())
		spec, err := GetLoadSpec(nil)
		require.NoError(t, err)
		_, err = GetLoadSpec(new(""))
		require.ErrorIs(t, err, ErrProfileDirectory)
		if runtime.GOOS == "windows" {
			require.Equal(t, filepath.Join(dir, "Databasus"), spec.DesktopProfile)
			t.Setenv("LOCALAPPDATA", "")
		} else {
			require.Equal(t, filepath.Join(dir, "databasus"), spec.DesktopProfile)
			t.Setenv("HOME", dir)
			for _, xdg := range []string{"", "relative", "absent"} {
				t.Setenv("XDG_DATA_HOME", xdg)
				if xdg == "absent" {
					unsetVariable(t, "XDG_DATA_HOME")
				}
				spec, err = GetLoadSpec(nil)
				require.NoError(t, err)
				require.Equal(t, filepath.Join(dir, ".local", "share", "databasus"), spec.DesktopProfile)
			}
			t.Setenv("HOME", "")
		}
		_, err = GetLoadSpec(nil)
		require.ErrorIs(t, err, ErrProfileDirectory)
		t.Setenv("DATABASUS_INSTALLATION", "")
		spec, err = GetLoadSpec(new("profile"))
		require.NoError(t, err)
		require.Equal(t, filepath.Join(dir, "profile"), spec.DesktopProfile)
		t.Setenv("DATABASUS_INSTALLATION", "server")
		_, err = GetLoadSpec(nil)
		require.ErrorIs(t, err, ErrInstallation)
		t.Setenv("DATABASUS_INSTALLATION", "docker")
		_, err = GetLoadSpec(&dir)
		require.ErrorIs(t, err, ErrProfileConflict)
		spec, err = GetLoadSpec(nil)
		require.NoError(t, err)
		require.Empty(t, spec.DesktopProfile)
	})
	t.Run("keeps local credentials intact with conflicting server settings", func(t *testing.T) {
		const password = "hello @?#%:/'\\+ host=elsewhere"
		t.Chdir(t.TempDir())
		require.NoError(t, os.WriteFile(".env", []byte("IS_DISABLE_ANONYMOUS_TELEMETRY=true"), 0o600))
		spec := LoadSpec{DesktopProfile: t.TempDir(), IsDatabaseRequired: true}
		body, err := json.Marshal(desktopSettings{4105, 5438, password})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(spec.DesktopProfile, "desktop.json"), body, 0o600))
		for _, key := range []string{"SMTP_HOST", "SMTP_PORT", "GITHUB_CLIENT_ID", "GOOGLE_CLIENT_ID", "OPEN_TELEMETRY_URL", "RECOVERY_DUMP_PATH", "RECOVERY_MASTER_KEY_PATH", "ENV_MODE"} {
			t.Setenv(key, "invalid")
		}
		t.Setenv("APP_VERSION", "test-release")
		t.Setenv("IS_DISABLE_ANONYMOUS_TELEMETRY", "")
		for _, dsn := range []string{"absent", "", "other"} {
			t.Setenv(databaseDsnVariable, dsn)
			if dsn == "absent" {
				unsetVariable(t, databaseDsnVariable)
			}
			before := getSortedEnvironment()
			settings, _, err := Load(spec)
			require.NoError(t, err)
			require.True(t, slices.Equal(before, getSortedEnvironment()))
			require.Equal(t, EnvModeProduction, settings.EnvMode)
			require.Equal(t, "test-release", settings.AppVersion)
			require.Empty(
				t,
				settings.OpenTelemetryURL+settings.SMTPHost+settings.GitHubClientID+settings.GoogleClientID+settings.RecoveryDumpPath+settings.RecoveryMasterKeyPath,
			)
			require.False(t, settings.IsDisableAnonymousTelemetry)
			require.Equal(t, "127.0.0.1:4105", settings.ServerAddress)
			connection, err := pgx.ParseConfig(settings.DatabaseDsn)
			require.NoError(t, err)
			if connection.Password != password {
				t.Fatal("password changed during DSN encoding")
			}
			require.Equal(t, "postgres", connection.User)
			require.Equal(t, "databasus", connection.Database)
			require.Equal(t, "127.0.0.1", connection.Host)
			require.Equal(t, uint16(5438), connection.Port)
			require.Nil(t, connection.TLSConfig)
			require.Equal(t, filepath.Join(spec.DesktopProfile, "databasus-data", "temp"), settings.TempFolder)
		}
	})
	t.Run("rejects invalid profiles without revealing values", func(t *testing.T) {
		spec := LoadSpec{DesktopProfile: t.TempDir(), IsDatabaseRequired: true}
		_, _, err := Load(spec)
		require.ErrorIs(t, err, os.ErrNotExist)
		for _, content := range []string{"{", "{}", `{"postgresPassword":"secret"}`, `{"backendPort":1,"postgresPort":1,"postgresPassword":"secret"}`, `{"backendPort":0,"postgresPort":2,"postgresPassword":"secret"}`, `{"backendPort":1,"postgresPort":65536,"postgresPassword":"secret"}`, `{"backendPort":"1","postgresPort":2,"postgresPassword":"secret"}`, `{"backendPort":1,"postgresPort":2,"postgresPassword":""}`, `{"backendPort":1,"postgresPort":2,"postgresPassword":"secret\u0000"}`} {
			path := filepath.Join(spec.DesktopProfile, "desktop.json")
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			_, _, err := Load(spec)
			require.ErrorIs(t, err, ErrDesktopSettings)
			require.NotContains(t, err.Error(), "secret")
		}
	})
	for _, scenario := range []struct {
		name, file, process string
		disabled, warning   bool
	}{
		{"enables reports without an opt-out", "", "", false, false},
		{"honors the profile with a false process value", "true", "false", true, false},
		{"honors the process with a false profile value", "false", "true", true, false},
		{"disables reports with an invalid file value", "secret", "", true, true},
		{"disables reports with an invalid process value", "", "secret", true, true},
		{"disables reports with malformed syntax", "malformed", "", true, true},
		{"disables reports with an unreadable file", "directory", "", true, true},
		{"disables reports with a dangling profile link", "dangling", "", true, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			spec := LoadSpec{DesktopProfile: t.TempDir(), IsDatabaseRequired: true}
			require.NoError(
				t,
				os.WriteFile(
					filepath.Join(spec.DesktopProfile, "desktop.json"),
					[]byte(`{"backendPort":1,"postgresPort":2,"postgresPassword":"secret"}`),
					0o600,
				),
			)
			path := filepath.Join(spec.DesktopProfile, ".env")
			t.Setenv("IS_DISABLE_ANONYMOUS_TELEMETRY", scenario.process)
			t.Setenv("APP_VERSION", "release")
			switch scenario.file {
			case "dangling":
				require.NoError(t, os.Symlink(filepath.Join(spec.DesktopProfile, "missing"), path))
			case "directory":
				require.NoError(t, os.Mkdir(path, 0o700))
			case "":
			default:
				body := "IS_DISABLE_ANONYMOUS_TELEMETRY=" + scenario.file + "\nAPP_VERSION=other\nSMTP_PORT=bad\nDATABASE_DSN=other\nOPEN_TELEMETRY_URL=other\nRECOVERY_DUMP_PATH=other\nDATABASUS_INSTALLATION=docker\n"
				if scenario.file == "malformed" {
					body = "BAD='secret"
				}
				require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
			}
			settings, report, err := Load(spec)
			require.NoError(t, err)
			require.Equal(t, "release", settings.AppVersion)
			require.Empty(t, settings.OpenTelemetryURL+settings.RecoveryDumpPath)
			require.Equal(t, scenario.disabled, settings.IsDisableAnonymousTelemetry)
			require.Equal(t, scenario.warning, report.TelemetryWarning != "")
			require.NotContains(t, report.TelemetryWarning, "secret")
			spec.IsConsole = true
			settings, report, err = Load(spec)
			require.NoError(t, err)
			require.Equal(t, scenario.disabled, settings.IsDisableAnonymousTelemetry)
			require.Empty(t, report.TelemetryWarning)
		})
	}
}
