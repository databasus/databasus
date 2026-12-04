package verifications

import (
	"log/slog"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/verification/internal/configs"
)

type MethodDeps struct {
	Repositories Repositories
	Databases    databases.Module
	Backups      backups.Module
	Clock        clock.Source
	Logger       *slog.Logger
}

// Methods are the verification methods of every verified database type. The configs package takes
// them as its MethodRules, and the verification service as its registry.
type Methods struct {
	registry *methodRegistry
	logical  *logicalMethod
	physical *physicalMethod
}

func NewMethods(deps MethodDeps) *Methods {
	logical := &logicalMethod{deps: &deps}
	physical := &physicalMethod{deps: &deps}

	return &Methods{registry: newMethodRegistry(logical, physical), logical: logical, physical: physical}
}

// GetDefaultConfig is the preset of the database's method. A database type that is not verified
// gets the logical preset, which keeps automatic verification off.
func (m *Methods) GetDefaultConfig(database databases.Database) configs.Config {
	return m.getConfigMethod(database).getDefaultConfig(database.ID)
}

func (m *Methods) ValidateConfig(database databases.Database, config configs.Config) []apierror.FieldError {
	return m.getConfigMethod(database).validateConfig(config)
}

func (m *Methods) getConfigMethod(database databases.Database) verificationMethod {
	method, isFound := m.registry.getForDatabase(database.Type)
	if !isFound {
		return m.logical
	}

	return method
}
