package app

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"

	"databasus-backend/internal/engines/bundles"
	"databasus-backend/internal/engines/clienttools"
)

// getClientToolsChecker builds the checker on first use, from the bundle root a test application may
// have overridden. The same checker serves the health check, which reuses its verdicts.
func (e *Environment) getClientToolsChecker() *clienttools.Checker {
	if e.clientToolsChecker == nil {
		isDesktop := e.Config.IsDesktop()
		e.clientToolsChecker = clienttools.NewChecker(bundles.GetRequirements(e.ClientToolsDir, isDesktop))
	}

	return e.clientToolsChecker
}

func (e *Environment) CheckClientTools(ctx context.Context) error {
	logger := e.Logging.GetLogger()

	if e.clientToolsDirErr != nil {
		e.reportStartup("clients")

		logger.ErrorContext(
			ctx,
			"client tools could not be found",
			slog.Any("error", e.clientToolsDirErr),
		)

		return e.clientToolsDirErr
	}

	hasFailure := false

	for _, result := range e.getClientToolsChecker().Check(ctx) {
		bundleLogger := logger.With(
			slog.String("db", result.Bundle.Engine),
			slog.String("version", result.Bundle.Version),
			slog.String("path", result.Bundle.BinDir),
		)

		if result.IsPassed() {
			if e.Config.ShowDbInstallationVerificationLogs {
				bundleLogger.InfoContext(ctx, "client tools verified")
			}

			continue
		}

		for _, err := range result.Errors {
			tool := result.Bundle.Engine + " " + result.Bundle.Version

			if failure, ok := errors.AsType[*fs.PathError](err); ok {
				tool += " " + failure.Path
			}

			e.reportStartup("clients " + tool)

			bundleLogger.ErrorContext(ctx, "client tools check failed", slog.Any("error", err))
		}

		hasFailure = true
	}

	if hasFailure {
		return ErrFatalClientTools
	}

	return nil
}
