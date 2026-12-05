package sqlite

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/databases/internal/providers"
)

// settingsRepository keeps the settings of SQLite databases in databases_sqlite.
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
	DatabaseID    uuid.UUID                  `gorm:"column:database_id;primaryKey"`
	FilePath      string                     `gorm:"column:file_path"`
	SSHConnection providers.SSHTunnelColumns `gorm:"embedded;embeddedPrefix:ssh_"`
}

func (settingsRow) TableName() string {
	return "databases_sqlite"
}

func (r *settingsRepository) Upsert(ctx context.Context, databaseID uuid.UUID, settings providers.Settings) error {
	sqliteSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return err
	}

	sshConnection := sqliteSettings.SSHConnection
	sshConnection.IsEnabled = true

	sshColumns, err := providers.NewSSHTunnelColumns(r.fieldEncryptor, sshConnection)
	if err != nil {
		return err
	}

	row := settingsRow{DatabaseID: databaseID, FilePath: sqliteSettings.FilePath, SSHConnection: sshColumns}

	err = database.Conn(ctx, r.db).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "database_id"}}, UpdateAll: true}).
		Create(&row).Error
	if err != nil {
		return fmt.Errorf("upsert the SQLite settings: %w", err)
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
		return nil, fmt.Errorf("list the SQLite settings: %w", err)
	}

	settingsByDatabaseID := make(map[uuid.UUID]providers.Settings, len(rows))

	for _, row := range rows {
		settingsByDatabaseID[row.DatabaseID] = Settings{
			SSHConnection: row.SSHConnection.ToSettings(),
			FilePath:      row.FilePath,
		}
	}

	return settingsByDatabaseID, nil
}

func (r *settingsRepository) UpdateVersion(context.Context, providers.VersionUpdate) (bool, error) {
	return false, providers.ErrVersionNotDetected
}
