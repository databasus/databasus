package httpapi

import (
	"databasus-backend/internal/modules/databases/internal/providers"
	"databasus-backend/internal/modules/databases/internal/providers/sqlite"
)

func toSqliteSettings(body SqliteSettings) sqlite.Settings {
	return sqlite.Settings{
		SSHConnection: providers.SSHTunnelSettings{
			IsEnabled:            true,
			Host:                 body.SshConnection.Host,
			Port:                 body.SshConnection.Port,
			Username:             body.SshConnection.Username,
			AuthType:             providers.SSHAuthType(body.SshConnection.AuthType),
			Password:             getValueOrZero(body.SshConnection.Password),
			PrivateKey:           getValueOrZero(body.SshConnection.PrivateKey),
			PrivateKeyPassphrase: getValueOrZero(body.SshConnection.PrivateKeyPassphrase),
		},
		FilePath: body.FilePath,
	}
}

func fromSqliteSettings(settings sqlite.Settings) SqliteSettings {
	return SqliteSettings{
		Type: SqliteSettingsTypeSQLITE,
		SshConnection: SshConnectionSettings{
			Host:                 settings.SSHConnection.Host,
			Port:                 settings.SSHConnection.Port,
			Username:             settings.SSHConnection.Username,
			AuthType:             SshAuthType(settings.SSHConnection.AuthType),
			Password:             nil,
			PrivateKey:           nil,
			PrivateKeyPassphrase: nil,
		},
		FilePath: settings.FilePath,
	}
}
