package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/caarlos0/env/v11"
)

type desktopSettings struct {
	BackendPort      uint16 `json:"backendPort"`
	PostgresPort     uint16 `json:"postgresPort"`
	PostgresPassword string `json:"postgresPassword"`
}

func GetLoadSpec(profile *string) (LoadSpec, error) {
	switch os.Getenv("DATABASUS_INSTALLATION") {
	case "docker":
		if profile != nil {
			return LoadSpec{}, ErrProfileConflict
		}

		return LoadSpec{}, nil
	case "":
		directory, err := getProfileDirectory(profile)
		if err != nil {
			return LoadSpec{}, err
		}

		return LoadSpec{DesktopProfile: directory}, nil
	default:
		return LoadSpec{}, ErrInstallation
	}
}

func getProfileDirectory(profile *string) (string, error) {
	if profile != nil {
		if *profile == "" {
			return "", ErrProfileDirectory
		}

		path, err := filepath.Abs(*profile)
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrProfileDirectory, err)
		}

		return path, nil
	}

	if runtime.GOOS == "windows" {
		local := os.Getenv("LOCALAPPDATA")
		if !filepath.IsAbs(local) {
			return "", ErrProfileDirectory
		}

		return filepath.Join(local, "Databasus"), nil
	}

	if root := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(root) {
		return filepath.Join(root, "databasus"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", ErrProfileDirectory
	}

	return filepath.Join(home, ".local", "share", "databasus"), nil
}

func (c Config) IsDesktop() bool { return c.DesktopProfile != "" }

func (c Config) GetPrivateTempDir() string {
	if c.IsDesktop() {
		return c.TempFolder
	}

	return ""
}

func loadDesktop(spec LoadSpec) (Config, LoadReport, error) {
	report := LoadReport{DesktopProfile: spec.DesktopProfile}
	settings := Config{InstallationType: getInstallationType(true), DesktopProfile: spec.DesktopProfile}
	variables := map[string]string{"ENV_MODE": string(EnvModeProduction)}
	if version := os.Getenv("APP_VERSION"); version != "" {
		variables["APP_VERSION"] = version
	}

	if err := env.ParseWithOptions(&settings, env.Options{Environment: variables}); err != nil {
		return Config{}, report, fmt.Errorf("load desktop defaults: %w", err)
	}

	setDataPaths(&settings, spec.DesktopProfile)
	if !spec.IsDatabaseRequired {
		return settings, report, nil
	}
	profile, err := readDesktopSettings(spec.DesktopProfile)
	if err != nil {
		return Config{}, report, err
	}

	settings.EmbeddedPostgresPort = int(profile.PostgresPort)
	settings.ServerAddress = fmt.Sprintf("127.0.0.1:%d", profile.BackendPort)
	connection := url.URL{
		Scheme:   "postgres",
		Host:     fmt.Sprintf("127.0.0.1:%d", profile.PostgresPort),
		User:     url.UserPassword("postgres", profile.PostgresPassword),
		Path:     "/databasus",
		RawQuery: "sslmode=disable",
	}

	settings.DatabaseDsn = connection.String()

	settings.IsDisableAnonymousTelemetry, report.TelemetryWarning = getDesktopTelemetryOptOut(spec.DesktopProfile)

	if spec.IsConsole {
		report.TelemetryWarning = ""
	}

	return settings, report, nil
}

func readDesktopSettings(directory string) (desktopSettings, error) {
	content, err := os.ReadFile(filepath.Join(directory, "desktop.json"))
	if err != nil {
		return desktopSettings{}, fmt.Errorf("read desktop.json: %w", err)
	}

	var profile desktopSettings
	if json.Unmarshal(content, &profile) != nil ||
		profile.BackendPort == 0 || profile.PostgresPort == 0 ||
		profile.BackendPort == profile.PostgresPort ||
		profile.PostgresPassword == "" || strings.ContainsRune(profile.PostgresPassword, 0) {
		return desktopSettings{}, ErrDesktopSettings
	}

	return profile, nil
}

func getDesktopTelemetryOptOut(profile string) (bool, string) {
	const key = "IS_DISABLE_ANONYMOUS_TELEMETRY"
	file, _, err := readEnvFile(filepath.Join(profile, ".env"), os.Lstat)
	if err != nil {
		return true, "cannot read or parse profile .env"
	}

	isDisabled := false
	for _, setting := range []struct{ source, value string }{
		{"process environment", os.Getenv(key)}, {"profile .env", file[key]},
	} {
		if setting.value == "" {
			continue
		}

		disabled, err := strconv.ParseBool(setting.value)
		if err != nil {
			return true, "invalid " + key + " in " + setting.source
		}
		isDisabled = isDisabled || disabled
	}

	return isDisabled, ""
}

func IsDesktopLaunch() bool {
	return os.Getenv("DATABASUS_DESKTOP_LAUNCH") == "1"
}
