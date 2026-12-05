package httpapi

import "databasus-backend/internal/modules/storages/internal/providers/local"

func toLocalSettings(body LocalStorageSettings) local.Settings {
	return local.Settings{SubPath: getStringOrEmpty(body.SubPath)}
}

func fromLocalSettings(settings local.Settings) LocalStorageSettings {
	return LocalStorageSettings{
		Type:    LocalStorageSettingsTypeLOCAL,
		SubPath: toOptionalString(settings.SubPath),
	}
}
