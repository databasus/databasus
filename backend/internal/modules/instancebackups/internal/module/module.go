// Package module implements the public contract of the instancebackups module.
package module

import (
	"context"

	"github.com/gin-gonic/gin"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/instancebackups/internal/catalog"
	"databasus-backend/internal/modules/instancebackups/internal/configs"
	"databasus-backend/internal/modules/instancebackups/internal/health"
	instancebackupshttpapi "databasus-backend/internal/modules/instancebackups/internal/httpapi"
	"databasus-backend/internal/modules/instancebackups/internal/onboarding"
	"databasus-backend/internal/modules/storages"
)

type (
	Deps struct {
		Handler    *instancebackupshttpapi.Handler
		Configs    *configs.Service
		Catalog    *catalog.Service
		Health     *health.Service
		Onboarding *onboarding.Service
		Jobs       []background.Job
	}
	Module struct {
		handler    *instancebackupshttpapi.Handler
		configs    *configs.Service
		catalog    *catalog.Service
		health     *health.Service
		onboarding *onboarding.Service
		jobs       []background.Job
	}
)

func New(deps Deps) *Module {
	return &Module{
		handler:    deps.Handler,
		configs:    deps.Configs,
		catalog:    deps.Catalog,
		health:     deps.Health,
		onboarding: deps.Onboarding,
		jobs:       deps.Jobs,
	}
}

func (m *Module) OnDatabaseCreated(ctx context.Context, _ databases.DatabaseCreated) error {
	return m.onboarding.OnDatabaseCreated(ctx)
}

// OnStorageDeleting refuses removing the last destination first; another destination or a storage
// that is only in history may go, and its copies stay listed as unavailable.
func (m *Module) OnStorageDeleting(ctx context.Context, event storages.StorageDeleting) error {
	if err := m.configs.OnStorageDeleting(ctx, event.StorageIDs); err != nil {
		return err
	}

	return m.catalog.OnStorageDeleting(ctx, event.StorageIDs)
}

func (m *Module) IsDatabasusBackupFailing(ctx context.Context) (bool, error) {
	return m.health.IsDatabasusBackupFailing(ctx)
}

func (m *Module) Start(ctx context.Context) error {
	return m.catalog.Start(ctx)
}

func (m *Module) RegisterRoutes(routes gin.IRouter, hooks *apierror.Hooks) {
	instancebackupshttpapi.RegisterHandlersWithOptions(
		routes,
		instancebackupshttpapi.NewStrictHandlerWithOptions(
			m.handler,
			nil,
			instancebackupshttpapi.StrictGinServerOptions{
				RequestErrorHandlerFunc:  hooks.HandleRequestError,
				HandlerErrorFunc:         hooks.HandleHandlerError,
				ResponseErrorHandlerFunc: hooks.HandleResponseError,
			},
		),
		instancebackupshttpapi.GinServerOptions{
			BaseURL:      "",
			Middlewares:  []instancebackupshttpapi.MiddlewareFunc{instancebackupshttpapi.NewRequestValidator(hooks)},
			ErrorHandler: hooks.HandleParameterError,
		},
	)
}

func (m *Module) GetJobs() []background.Job { return m.jobs }

func (m *Module) IsInstanceBackupEnabled(ctx context.Context) (bool, error) {
	return m.configs.IsInstanceBackupEnabled(ctx)
}
