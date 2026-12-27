// Command databasus runs the Databasus server, or one of its console commands when a command flag
// is given. It parses the arguments, prints the result and picks the exit code; everything else
// happens in internal/app.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"databasus-backend/internal/app"
	"databasus-backend/internal/lib/config"
	"databasus-backend/internal/lib/shutdown"
)

const (
	desktopAnnouncement = "Databasus sends anonymous usage reports, including the app version, operating system and CPU architecture. " +
		"To disable reporting, set IS_DISABLE_ANONYMOUS_TELEMETRY=true in the .env file next to desktop.json in the selected profile, then restart Databasus."
	logFlushTimeout    = 5 * time.Second
	telemetryAnnouncer = "Anonymous telemetry collected (Databasus version, OS/arch, etc.). " +
		"No DB contents, no user data. To disable, set IS_DISABLE_ANONYMOUS_TELEMETRY=true in your .env"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, arguments []string, standardOutput, errorOutput io.Writer) int {
	if len(arguments) > 0 && arguments[0] == healthcheckSubcommand {
		return runHealthcheck(ctx, standardOutput, errorOutput)
	}

	options, err := parseOptions(arguments, errorOutput)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}

	if err != nil {
		return 2
	}

	command, err := selectCommand(options)
	if err != nil {
		_, _ = fmt.Fprintln(errorOutput, err.Error())

		return 1
	}

	const guidance = "Open Desktop through the Databasus launcher"
	spec, err := config.GetLoadSpec(options.desktopProfile)
	if err != nil {
		_, _ = fmt.Fprintln(errorOutput, err)

		if command.kind == commandServe && errors.Is(err, config.ErrProfileDirectory) {
			_, _ = fmt.Fprintln(errorOutput, guidance)
		}

		return 1
	}

	spec.IsDatabaseRequired = command.kind != commandProbeStorage
	spec.IsConsole = command.kind != commandServe

	report := func(string) {}

	if spec.DesktopProfile != "" && !spec.IsConsole {
		if !hasDesktopLauncher() {
			_, _ = fmt.Fprintln(errorOutput, guidance)

			return 1
		}

		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		defer cancel()

		report = newDesktopReporter(ctx, errorOutput)
		defer report("application")

		watchDesktopLauncher(ctx, cancel)
	}

	console := app.StartupConsole{Report: report, Logs: standardOutput}
	if command.console.Kind == app.ConsoleCommandCreateAPIToken {
		console.Logs = errorOutput
	}

	environment, err := app.LoadWithReporter(ctx, spec, console)
	if err != nil {
		report("profile")

		return 1
	}

	switch command.kind {
	case commandProbeStorage:
		return probeStorage(ctx, environment, standardOutput, errorOutput)
	case commandServe:
		return serve(ctx, environment, standardOutput)
	case commandConsole:
		return runConsoleCommand(ctx, environment, consoleInvocation{
			command: command.console, stdout: standardOutput, stderr: errorOutput,
		})
	default:
		return 1
	}
}

func probeStorage(ctx context.Context, environment *app.Environment, standardOutput, errorOutput io.Writer) int {
	defer flushLogs(ctx, environment)

	err := app.ProbeStorage(ctx, environment)
	if err != nil {
		_, _ = fmt.Fprintf(errorOutput, "ERROR: %v\n", err)

		return 1
	}

	_, _ = fmt.Fprintln(standardOutput, "storage test passed")

	return 0
}

func serve(ctx context.Context, environment *app.Environment, standardOutput io.Writer) int {
	defer flushLogs(ctx, environment)

	err := environment.CheckClientTools(ctx)
	if err != nil {
		environment.Logging.GetLogger().ErrorContext(ctx, "failed to start the application", slog.Any("error", err))

		return 1
	}

	err = app.OpenServerLifecycle(ctx, environment)
	if err != nil {
		environment.Logging.GetLogger().ErrorContext(ctx, "failed to start the application", slog.Any("error", err))

		return 1
	}

	announceTelemetry(standardOutput, environment.Config)

	stopSignalCtx, stopListening := shutdown.ListenForStopSignal(ctx)
	defer stopListening()

	return serveUntilStopped(stopSignalCtx, environment, environment.Config.ServerAddress)
}

func announceTelemetry(output io.Writer, settings config.Config) {
	if settings.IsDisableAnonymousTelemetry {
		return
	}
	message := telemetryAnnouncer
	if settings.IsDesktop() {
		message = desktopAnnouncement
	}
	_, _ = fmt.Fprintln(output, message)
}

// Closing the application frees the internal database for replacement without a container restart.
func serveUntilStopped(
	ctx context.Context,
	environment *app.Environment,
	address string,
) int {
	logger := environment.Logging.GetLogger()

	for {
		application, err := app.New(environment.GetServerStartupContext(ctx), environment)
		if err != nil {
			logger.ErrorContext(ctx, "failed to start the application", slog.Any("error", err))

			return 1
		}

		outcome, err := application.Serve(ctx, address)
		application.Close()

		if err != nil {
			logger.ErrorContext(ctx, "failed to serve", slog.Any("error", err))

			return 1
		}

		if !outcome.IsRebuildRequested {
			return 0
		}

		err = app.PublishAcceptedRecovery(context.WithoutCancel(ctx), environment, outcome.IsDrained)
		if err != nil {
			logger.ErrorContext(ctx, "failed to publish the accepted recovery; restart Databasus to finish it",
				slog.Any("error", err))

			return 1
		}
	}
}

type consoleInvocation struct {
	command app.ConsoleCommand
	stdout  io.Writer
	stderr  io.Writer
}

func runConsoleCommand(ctx context.Context, environment *app.Environment, invocation consoleInvocation) int {
	defer flushLogs(ctx, environment)

	application, err := app.New(ctx, environment)
	if err != nil {
		environment.Logging.GetLogger().ErrorContext(ctx, "failed to start the application", slog.Any("error", err))

		return 1
	}

	output, err := application.RunConsoleCommand(ctx, invocation.command)
	if err != nil {
		return 1
	}

	if output == "" {
		return 0
	}

	if _, err := fmt.Fprintln(invocation.stdout, output); err != nil {
		message := "The command succeeded, but writing to stdout failed."
		switch invocation.command.Kind {
		case app.ConsoleCommandCreateAPIToken:
			message = "The token was created, but writing to stdout failed. You can delete the token in the user's profile."
		case app.ConsoleCommandCreateUser:
			message = "Account setup succeeded, but writing to stdout failed. Use --new-password to reset the password if needed."
		case app.ConsoleCommandListAdmins, app.ConsoleCommandResetPassword,
			app.ConsoleCommandDisableTwoFactor, app.ConsoleCommandResetTwoFactor:
		}

		_, _ = fmt.Fprintln(invocation.stderr, message)

		return 1
	}

	return 0
}

// flushLogs runs before exit because the file and OTLP sinks buffer, and the line describing a
// failure is the one an operator needs in the forensic copy.
func flushLogs(ctx context.Context, environment *app.Environment) {
	flushCtx, cancelFlush := context.WithTimeout(context.WithoutCancel(ctx), logFlushTimeout)
	defer cancelFlush()

	_ = environment.Logging.Shutdown(flushCtx)
}
