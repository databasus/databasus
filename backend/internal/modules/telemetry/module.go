package telemetry

import (
	"context"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/modules/telemetry/internal/report"
)

type (
	Deps            = report.Deps
	UsageRepository = report.UsageRepository
)

type Module interface {
	GetJobs() []background.Job
	InitializeUsage(ctx context.Context, appliedMigrations []string, isAIInstallation bool)
	OnAPITokenIssued(context.Context)
	OnAITokenUse(context.Context)
	OnMCPUse(context.Context)
}

func New(deps Deps) Module { return report.New(deps) }
