// Package app is the composition root: it loads the configuration, opens the database, applies the
// migrations, wires modules and runs the server or a console command.
package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"

	"databasus-backend/internal/engines/clienttools"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/config"
	"databasus-backend/internal/lib/diskusage"
	"databasus-backend/internal/lib/lifecycle"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/lib/mailer"
	"databasus-backend/internal/lib/privatefiles"
	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/instancebackups"
	"databasus-backend/internal/modules/storages"
)

type Environment struct {
	reportStartup     func(string)
	FrontendDirectory string
	Config            config.Config
	AgentBinariesDir  string
	// SqliteReaderBuildsDir holds the builds of the SQLite reader that Databasus sends over SSH.
	SqliteReaderBuildsDir string
	// ClientToolsDir is the client tool bundle root of this architecture. It is empty when
	// clientToolsDirErr says why the root was not found: the console commands run no client tool,
	// so only the server refuses to start without it.
	ClientToolsDir     string
	clientToolsDirErr  error
	clientToolsChecker *clienttools.Checker
	Logging            *logging.Logging
	Clock              clock.Source
	// Mailer sends the instance's own mail through the operator's server. A test application
	// records the messages instead.
	Mailer mailer.Sender
	// ExternalEndpoints are the addresses of the services sign-in and the notifiers call. A test
	// application points them at fakes.
	ExternalEndpoints ExternalEndpoints
	// NotificationDeliveryTimeout ends a send to a notifier that its channel does not answer. A
	// test application shortens it.
	NotificationDeliveryTimeout time.Duration
	// StorageFileTimings are the deadlines of stored files and their cleanup. A test application
	// shortens them.
	WrapBackupStorage   func(storages.Module) storages.Module
	StorageFileTimings  storages.FileTimings
	S3MaxPartsPerObject int
	WalStreamTimings    backups.WalStreamTimings
	// StorageWriteIncidentTimings decide when a storage that refuses writes notifies. A test
	// application with live physical loops shortens them.
	StorageWriteIncidentTimings backups.StorageWriteIncidentTimings
	// RebuildRequest is how an accepted recovery asks Serve to stop the application, so the
	// process publishes the recovery and builds the application again.
	RebuildRequest  *lifecycle.RebuildRequest
	recoveryJournal *instancebackups.RecoveryJournal
	// A test application shortens it.
	FileScanTimeLimit time.Duration
	// InspectDisk reads the free space of a path before a Databasus backup is staged. A test
	// application reports a full disk through it.
	InspectDisk func(path string) (diskusage.Usage, error)
}

const (
	notificationDeliveryTimeout = 30 * time.Second
	fileScanTimeLimit           = 30 * time.Minute
)

// ExternalEndpoints are the addresses of the identity providers, of Cloudflare Turnstile, of the
// Slack API and of the official Telegram Bot API.
type ExternalEndpoints struct {
	TelemetryReceiverURL string
	GitHubAuthURL        string
	GitHubTokenURL       string
	GitHubUserURL        string
	GitHubEmailsURL      string
	GoogleAuthURL        string
	GoogleTokenURL       string
	GoogleUserInfoURL    string
	TurnstileVerifyURL   string
	// SlackPostMessageURL is the chat.postMessage method of the Slack Web API.
	SlackPostMessageURL string
	// TelegramBotAPIURL is the Bot API a Telegram notifier uses when it names none of its own.
	TelegramBotAPIURL string
}

// GetPublicExternalEndpoints returns the real addresses of the services sign-in and the notifiers
// call.
func GetPublicExternalEndpoints() ExternalEndpoints {
	return ExternalEndpoints{
		TelemetryReceiverURL: "https://metrics.databasus.com/api/anonymous/collect",
		GitHubAuthURL:        github.Endpoint.AuthURL,
		GitHubTokenURL:       github.Endpoint.TokenURL,
		GitHubUserURL:        "https://api.github.com/user",
		GitHubEmailsURL:      "https://api.github.com/user/emails",
		GoogleAuthURL:        google.Endpoint.AuthURL,
		GoogleTokenURL:       google.Endpoint.TokenURL,
		GoogleUserInfoURL:    "https://www.googleapis.com/oauth2/v2/userinfo",
		TurnstileVerifyURL:   "https://challenges.cloudflare.com/turnstile/v0/siteverify",
		SlackPostMessageURL:  "https://slack.com/api/chat.postMessage",
		TelegramBotAPIURL:    "https://api.telegram.org",
	}
}

type StartupConsole struct {
	Report func(string)
	Logs   io.Writer
}

func LoadEnvironment(ctx context.Context, spec config.LoadSpec) (*Environment, error) {
	return LoadWithReporter(ctx, spec, StartupConsole{Report: func(string) {}, Logs: os.Stdout})
}

func LoadWithReporter(ctx context.Context, spec config.LoadSpec, console StartupConsole) (*Environment, error) {
	loadedConfig, report, err := config.Load(spec)
	if err != nil {
		logger := logging.NewConsole(console.Logs).GetLogger()
		logReport(ctx, logger, report)
		logger.ErrorContext(ctx, "configuration could not be loaded", slog.Any("error", err))

		return nil, fmt.Errorf("load the configuration: %w", err)
	}

	environment, err := buildEnvironment(
		ctx,
		loadedConfig,
		environmentOptions{clock: clock.NewSystem(), logs: console.Logs},
	)
	if err != nil {
		return nil, err
	}

	environment.reportStartup = console.Report

	appLogger := environment.Logging.GetLogger()
	logReport(ctx, appLogger, report)
	appLogger.InfoContext(ctx, "environment variables loaded", slog.String("mode", string(loadedConfig.EnvMode)))

	return environment, nil
}

// NewEnvironment builds the logging and the mailer for a configuration that is already loaded,
// such as the one a test application assembles with a clock it moves, and points sign-in at the
// public external endpoints.
func NewEnvironment(ctx context.Context, loadedConfig config.Config, clockSource clock.Source) (*Environment, error) {
	return buildEnvironment(ctx, loadedConfig, environmentOptions{clock: clockSource, logs: os.Stdout})
}

type environmentOptions struct {
	clock clock.Source
	logs  io.Writer
}

func buildEnvironment(
	ctx context.Context,
	loadedConfig config.Config,
	options environmentOptions,
) (*Environment, error) {
	clockSource := options.clock

	if err := privatefiles.ValidateTempDirectory(loadedConfig.GetPrivateTempDir()); err != nil {
		logging.NewConsole(options.logs).GetLogger().ErrorContext(ctx, "unsafe Desktop profile", slog.Any("error", err))
		return nil, err
	}

	loadedLogging, err := logging.New(ctx, loadedConfig, options.logs)
	if err != nil {
		logging.NewConsole(options.logs).
			GetLogger().
			ErrorContext(ctx, "logging could not be configured", slog.Any("error", err))

		return nil, fmt.Errorf("configure logging: %w", err)
	}

	var applicationDir, clientToolsDir string
	var clientToolsDirErr error
	if loadedConfig.IsDesktop() {
		executable, err := os.Executable()
		if err == nil {
			executable, err = filepath.EvalSymlinks(executable)
		}

		if err != nil {
			return nil, fmt.Errorf("locate desktop executable: %w", err)
		}
		applicationDir = filepath.Dir(executable)
		clientToolsDir, clientToolsDirErr = clienttools.GetDesktopRoot(applicationDir)
	} else {
		clientToolsDir, clientToolsDirErr = findClientToolsDir()
	}

	return &Environment{
		reportStartup:         func(string) {},
		Config:                loadedConfig,
		FrontendDirectory:     filepath.Join(applicationDir, "ui", "build"),
		AgentBinariesDir:      filepath.Join(applicationDir, "agent-binaries"),
		SqliteReaderBuildsDir: filepath.Join(applicationDir, "sqlite-reader-binaries"),
		ClientToolsDir:        clientToolsDir,
		clientToolsDirErr:     clientToolsDirErr,
		clientToolsChecker:    nil,
		Logging:               loadedLogging,
		Clock:                 clockSource,
		Mailer: mailer.NewInstanceSender(mailer.Deps{
			Settings: loadedConfig.GetInstanceMailSettings(),
			Logger:   loadedLogging.GetLogger(),
		}),
		ExternalEndpoints:           GetPublicExternalEndpoints(),
		NotificationDeliveryTimeout: notificationDeliveryTimeout,
		FileScanTimeLimit:           fileScanTimeLimit,
		WrapBackupStorage:           nil,
		StorageFileTimings:          storages.ProductionFileTimings(),
		S3MaxPartsPerObject:         0,
		WalStreamTimings:            backups.ProductionWalStreamTimings(),
		StorageWriteIncidentTimings: backups.ProductionStorageWriteIncidentTimings(),
		RebuildRequest:              lifecycle.NewRebuildRequest(),
		recoveryJournal:             instancebackups.NewRecoveryJournal(loadedConfig.RecoveryStateDirectory),
		InspectDisk:                 diskusage.Get,
	}, nil
}

func findClientToolsDir() (string, error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("read the working directory: %w", err)
	}

	clientToolsDir, err := clienttools.FindBundleRoot(workingDir)
	if err != nil {
		return "", fmt.Errorf("find the client tool bundles: %w", err)
	}

	return clientToolsDir, nil
}

func logReport(ctx context.Context, reportLogger *slog.Logger, report config.LoadReport) {
	if report.DesktopProfile != "" {
		reportLogger.InfoContext(ctx, "using desktop profile", slog.String("path", report.DesktopProfile))
		if report.TelemetryWarning != "" {
			reportLogger.WarnContext(
				ctx,
				"anonymous telemetry disabled",
				slog.String("reason", report.TelemetryWarning),
			)
		}
		return
	}

	if report.IsEnvFileLoaded {
		reportLogger.InfoContext(ctx, "successfully loaded .env", slog.String("path", report.EnvFilePath))
	} else {
		reportLogger.InfoContext(ctx, "no .env file found, using the process environment only",
			slog.String("path", report.EnvFilePath))
	}

	if report.PublishedDatabaseDsnReadError != nil {
		reportLogger.WarnContext(ctx, "could not read the published database connection string",
			slog.Any("error", report.PublishedDatabaseDsnReadError))
	}

	if report.IsPublishedDatabaseDsnUsed {
		reportLogger.InfoContext(ctx, "using the database connection string published by container startup")
	}
}
