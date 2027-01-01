package report

import (
	"context"

	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

type UsageRepository struct {
	DB *gorm.DB
}

type usageFlags struct {
	HasBeenInstalledByAI     bool `gorm:"column:was_installed_by_ai"       json:"hasBeenInstalledByAi"`
	HasIssuedAPIToken        bool `gorm:"column:was_api_token_issued"      json:"hasIssuedApiToken"`
	HasAPITokenBeenUsedByAI  bool `gorm:"column:was_api_token_used_by_ai"  json:"hasApiTokenBeenUsedByAi"`
	HasAPITokenBeenUsedByMCP bool `gorm:"column:was_api_token_used_by_mcp" json:"hasApiTokenBeenUsedByMcp"`
}

func (r UsageRepository) record(ctx context.Context, column string) error {
	table := database.Conn(ctx, r.DB).Table("telemetry")
	return table.Where(map[string]any{column: false}).UpdateColumn(column, true).Error
}

func (r UsageRepository) getUsageFlags(ctx context.Context) (usageFlags, bool, error) {
	var flags usageFlags
	query := database.Conn(ctx, r.DB).Table("telemetry").Find(&flags)
	return flags, query.RowsAffected > 0, query.Error
}

func (r UsageRepository) initialize(ctx context.Context, flags usageFlags) error {
	db := database.Conn(ctx, r.DB)
	switch {
	case flags.HasBeenInstalledByAI:
		return db.Exec(`INSERT INTO telemetry (was_installed_by_ai) VALUES (true)
			ON CONFLICT (id) DO UPDATE SET was_installed_by_ai = true`).Error
	case flags.HasIssuedAPIToken:
		return db.Exec(`INSERT INTO telemetry (was_api_token_issued) VALUES (true)
			ON CONFLICT (id) DO UPDATE SET was_api_token_issued = true`).Error
	default:
		return db.Exec("INSERT INTO telemetry DEFAULT VALUES ON CONFLICT DO NOTHING").Error
	}
}
