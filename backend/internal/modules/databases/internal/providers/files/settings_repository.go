package files

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/databases/internal/providers"
)

// settingsRepository keeps the settings of Files databases in databases_files.
type settingsRepository struct {
	db             *gorm.DB
	fieldEncryptor *crypto.FieldEncryptor
}

// module.go builds the repositories from the pool, so the provider never holds it.
type Repositories struct {
	settings *settingsRepository
}

func NewRepositories(db *gorm.DB, fieldEncryptor *crypto.FieldEncryptor) Repositories {
	return Repositories{settings: &settingsRepository{db: db, fieldEncryptor: fieldEncryptor}}
}

type settingsRow struct {
	DatabaseID        uuid.UUID                  `gorm:"column:database_id;primaryKey"`
	Paths             pq.StringArray             `gorm:"column:paths;type:text[]"`
	ExclusionPatterns pq.StringArray             `gorm:"column:exclusion_patterns;type:text[]"`
	SSHConnection     providers.SSHTunnelColumns `gorm:"embedded;embeddedPrefix:ssh_"`
}

func (settingsRow) TableName() string {
	return "databases_files"
}

func (r *settingsRepository) Upsert(ctx context.Context, databaseID uuid.UUID, settings providers.Settings) error {
	filesSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return err
	}

	sshConnection := filesSettings.SSHConnection
	sshConnection.IsEnabled = true

	sshColumns, err := providers.NewSSHTunnelColumns(r.fieldEncryptor, sshConnection)
	if err != nil {
		return err
	}

	row := settingsRow{
		DatabaseID:        databaseID,
		Paths:             pq.StringArray(filesSettings.Paths),
		ExclusionPatterns: toNonNullArray(filesSettings.ExclusionPatterns),
		SSHConnection:     sshColumns,
	}

	err = database.Conn(ctx, r.db).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "database_id"}}, UpdateAll: true}).
		Create(&row).Error
	if err != nil {
		return fmt.Errorf("upsert the Files settings: %w", err)
	}

	return nil
}

func (r *settingsRepository) ListByDatabaseIDs(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID]providers.Settings, error) {
	var rows []settingsRow

	err := database.Conn(ctx, r.db).Where("database_id IN ?", databaseIDs).Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list the Files settings: %w", err)
	}

	settingsByDatabaseID := make(map[uuid.UUID]providers.Settings, len(rows))

	for _, row := range rows {
		settingsByDatabaseID[row.DatabaseID] = Settings{
			SSHConnection:     row.SSHConnection.ToSettings(),
			Paths:             []string(row.Paths),
			ExclusionPatterns: []string(toNonNullArray(row.ExclusionPatterns)),
		}
	}

	return settingsByDatabaseID, nil
}

func (r *settingsRepository) UpdateVersion(context.Context, providers.VersionUpdate) (bool, error) {
	return false, providers.ErrVersionNotDetected
}

// toNonNullArray writes an empty list as '{}', because the column refuses NULL.
func toNonNullArray(values []string) pq.StringArray {
	if values == nil {
		return pq.StringArray{}
	}

	return pq.StringArray(values)
}
