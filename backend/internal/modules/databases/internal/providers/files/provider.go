package files

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	filesengine "databasus-backend/internal/engines/files"
	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/sshclient"
	"databasus-backend/internal/modules/databases/internal/providers"
)

const sshConnectionField = "sshConnection"

type Deps struct {
	Repositories   Repositories
	FieldEncryptor *crypto.FieldEncryptor
	Logger         *slog.Logger
}

type Provider struct {
	repository     *settingsRepository
	fieldEncryptor *crypto.FieldEncryptor
	logger         *slog.Logger
}

var _ providers.FileScanner = (*Provider)(nil)

func New(deps Deps) *Provider {
	return &Provider{
		repository:     deps.Repositories.settings,
		fieldEncryptor: deps.FieldEncryptor,
		logger:         deps.Logger,
	}
}

func (p *Provider) GetType() providers.Type {
	return providers.TypeFiles
}

func (p *Provider) GetRepository() providers.SettingsRepository {
	return p.repository
}

// Validate leaves the rules of paths and patterns to the engine, which owns their syntax.
func (p *Provider) Validate(settings providers.Settings) error {
	filesSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return err
	}

	if err := providers.ValidateSSHLogin(filesSettings.SSHConnection, sshConnectionField); err != nil {
		return err
	}

	err = filesengine.ValidateLists(filesSettings.Paths, filesSettings.ExclusionPatterns)
	if invalidSettingErr, isInvalidSetting := errors.AsType[*filesengine.InvalidSettingError](err); isInvalidSetting {
		return providers.NewInvalidSettingError(string(invalidSettingErr.Field), invalidSettingErr.Detail)
	}

	return err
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

// Connect only decrypts the settings: every check opens its own SFTP session.
func (p *Provider) Connect(_ context.Context, settings providers.Settings) (providers.ConnectedDatabase, error) {
	filesSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	engineSettings, err := p.decryptEngineSettings(filesSettings)
	if err != nil {
		return nil, err
	}

	return &connectedDatabase{settings: filesSettings, source: filesengine.NewSource(engineSettings)}, nil
}

func (p *Provider) NewFileScan(settings providers.Settings) (*filesengine.Scan, error) {
	filesSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	engineSettings, err := p.decryptEngineSettings(filesSettings)
	if err != nil {
		return nil, err
	}

	return filesengine.NewScan(engineSettings), nil
}

// GetTelemetryFacts reports no version, because files have no server, and no tunnel, because the
// SSH connection is the only way in. Paths and patterns never reach the report.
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
	filesSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	engineSettings, err := p.decryptEngineSettings(filesSettings)
	if err != nil {
		return nil, err
	}

	return providers.FilesConnectionSettings{DatabaseID: databaseID, Engine: engineSettings}, nil
}

func (p *Provider) decryptEngineSettings(settings Settings) (filesengine.Settings, error) {
	connection := settings.SSHConnection

	password, err := providers.DecryptSecret(p.fieldEncryptor, connection.Password, "the SSH password")
	if err != nil {
		return filesengine.Settings{}, err
	}

	privateKey, err := providers.DecryptSecret(p.fieldEncryptor, connection.PrivateKey, "the SSH private key")
	if err != nil {
		return filesengine.Settings{}, err
	}

	passphrase, err := providers.DecryptSecret(p.fieldEncryptor, connection.PrivateKeyPassphrase, "the SSH passphrase")
	if err != nil {
		return filesengine.Settings{}, err
	}

	return filesengine.Settings{
		SSH: sshclient.Settings{
			Host:                 connection.Host,
			Port:                 connection.Port,
			Username:             connection.Username,
			AuthType:             sshclient.AuthType(connection.AuthType),
			Password:             password,
			PrivateKey:           privateKey,
			PrivateKeyPassphrase: passphrase,
		},
		Paths:             settings.Paths,
		ExclusionPatterns: settings.ExclusionPatterns,
	}, nil
}
