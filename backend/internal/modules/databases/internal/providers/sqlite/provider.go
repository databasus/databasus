package sqlite

import (
	"context"
	"log/slog"
	"strings"
	"unicode"

	"github.com/google/uuid"

	sqliteengine "databasus-backend/internal/engines/sqlite"
	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/sshclient"
	"databasus-backend/internal/modules/databases/internal/providers"
)

const sshConnectionField = "sshConnection"

type Deps struct {
	Repositories   Repositories
	FieldEncryptor *crypto.FieldEncryptor
	// ReaderBuilds holds the SQLite reader the provider sends over SSH for each check.
	ReaderBuilds sqliteengine.ReaderBuilds
	Logger       *slog.Logger
}

type Provider struct {
	repository     *settingsRepository
	fieldEncryptor *crypto.FieldEncryptor
	readerBuilds   sqliteengine.ReaderBuilds
	logger         *slog.Logger
}

func New(deps Deps) *Provider {
	return &Provider{
		repository:     deps.Repositories.settings,
		fieldEncryptor: deps.FieldEncryptor,
		readerBuilds:   deps.ReaderBuilds,
		logger:         deps.Logger,
	}
}

func (p *Provider) GetType() providers.Type {
	return providers.TypeSqlite
}

func (p *Provider) GetRepository() providers.SettingsRepository {
	return p.repository
}

// Validate refuses a path with a control character: the shell reads the path of a healthcheck as one
// line, while the reader reads it from JSON, so a newline would make the two disagree on the file.
func (p *Provider) Validate(settings providers.Settings) error {
	sqliteSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return err
	}

	switch {
	case !strings.HasPrefix(sqliteSettings.FilePath, "/") || len(sqliteSettings.FilePath) < 2:
		return providers.NewInvalidSettingError("filePath", "must be an absolute path to a file")
	case strings.IndexFunc(sqliteSettings.FilePath, unicode.IsControl) >= 0:
		return providers.NewInvalidSettingError("filePath", "must not contain control characters")
	}

	return providers.ValidateSSHLogin(sqliteSettings.SSHConnection, sshConnectionField)
}

func (p *Provider) MergeStoredSettings(merge providers.SettingsMerge) (providers.Settings, error) {
	incomingSettings, err := providers.CastSettings[Settings](merge.Incoming)
	if err != nil {
		return nil, err
	}

	storedSettings, err := providers.CastSettings[Settings](merge.Stored)
	if err != nil {
		return nil, err
	}

	incomingSettings.SSHConnection = providers.MergeStoredSSHTunnel(
		incomingSettings.SSHConnection,
		storedSettings.SSHConnection,
	)

	return incomingSettings, nil
}

func (p *Provider) PrepareForCreate(settings providers.Settings) providers.Settings {
	return settings
}

func (p *Provider) CopyForNewDatabase(settings providers.Settings) providers.Settings {
	return settings
}

// Connect only decrypts the settings: every check opens its own SSH session.
func (p *Provider) Connect(_ context.Context, settings providers.Settings) (providers.ConnectedDatabase, error) {
	sqliteSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	engineSettings, err := p.decryptEngineSettings(sqliteSettings)
	if err != nil {
		return nil, err
	}

	return &connectedDatabase{
		settings: sqliteSettings,
		source:   sqliteengine.NewSource(engineSettings, p.readerBuilds),
	}, nil
}

// GetTelemetryFacts reports no version, because SQLite is a library of the application rather than a
// server, and no tunnel, because the SSH connection is the only way in.
func (p *Provider) GetTelemetryFacts(settings providers.Settings) (providers.TelemetryFacts, error) {
	_, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return providers.TelemetryFacts{}, err
	}

	return providers.TelemetryFacts{Version: "", PhysicalBackupType: "", IsSSHTunnelEnabled: false}, nil
}

func (p *Provider) IsNeonHost(settings providers.Settings) (bool, error) {
	_, err := providers.CastSettings[Settings](settings)

	return false, err
}

func (p *Provider) GetConnectionSettings(
	databaseID uuid.UUID,
	settings providers.Settings,
) (providers.ConnectionSettings, error) {
	sqliteSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	engineSettings, err := p.decryptEngineSettings(sqliteSettings)
	if err != nil {
		return nil, err
	}

	return providers.SqliteConnectionSettings{DatabaseID: databaseID, Engine: engineSettings}, nil
}

func (p *Provider) decryptEngineSettings(settings Settings) (sqliteengine.Settings, error) {
	connection := settings.SSHConnection

	password, err := providers.DecryptSecret(p.fieldEncryptor, connection.Password, "the SSH password")
	if err != nil {
		return sqliteengine.Settings{}, err
	}

	privateKey, err := providers.DecryptSecret(p.fieldEncryptor, connection.PrivateKey, "the SSH private key")
	if err != nil {
		return sqliteengine.Settings{}, err
	}

	passphrase, err := providers.DecryptSecret(p.fieldEncryptor, connection.PrivateKeyPassphrase, "the SSH passphrase")
	if err != nil {
		return sqliteengine.Settings{}, err
	}

	return sqliteengine.Settings{
		SSH: sshclient.Settings{
			Host:                 connection.Host,
			Port:                 connection.Port,
			Username:             connection.Username,
			AuthType:             sshclient.AuthType(connection.AuthType),
			Password:             password,
			PrivateKey:           privateKey,
			PrivateKeyPassphrase: passphrase,
		},
		FilePath: settings.FilePath,
	}, nil
}
