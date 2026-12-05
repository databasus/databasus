package httpapi

import (
	"databasus-backend/internal/modules/databases/internal/providers"
	"databasus-backend/internal/modules/databases/internal/providers/files"
)

func toFilesSettings(body FilesSettings) files.Settings {
	return files.Settings{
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
		Paths:             body.Paths,
		ExclusionPatterns: toNonNilStrings(body.ExclusionPatterns),
	}
}

func fromFilesSettings(settings files.Settings) FilesSettings {
	return FilesSettings{
		Type: FilesSettingsTypeFILES,
		SshConnection: SshConnectionSettings{
			Host:                 settings.SSHConnection.Host,
			Port:                 settings.SSHConnection.Port,
			Username:             settings.SSHConnection.Username,
			AuthType:             SshAuthType(settings.SSHConnection.AuthType),
			Password:             nil,
			PrivateKey:           nil,
			PrivateKeyPassphrase: nil,
		},
		Paths:             toNonNilStrings(settings.Paths),
		ExclusionPatterns: toNonNilStrings(settings.ExclusionPatterns),
	}
}
