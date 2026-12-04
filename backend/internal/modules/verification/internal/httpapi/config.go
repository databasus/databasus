package httpapi

import (
	"github.com/google/uuid"

	"databasus-backend/internal/modules/verification/internal/configs"
)

func fromConfig(config configs.Config) VerificationConfig {
	triggers := make([]VerificationNotificationTrigger, len(config.NotificationTriggers))
	for index, trigger := range config.NotificationTriggers {
		triggers[index] = VerificationNotificationTrigger(trigger)
	}
	return VerificationConfig{
		DatabaseId:                     config.DatabaseID,
		IsAutomaticVerificationEnabled: config.IsAutomaticVerificationEnabled,
		ScheduleType:                   VerificationScheduleType(config.ScheduleType),
		Schedule:                       fromSchedule(config.Schedule),
		AfterBackupKinds:               fromBackupKinds(config.AfterBackupKinds),
		NotificationTriggers:           triggers,
	}
}

func toConfig(id uuid.UUID, body VerificationConfigInput) configs.Config {
	triggers := make([]configs.VerificationNotificationType, len(body.NotificationTriggers))
	for index, trigger := range body.NotificationTriggers {
		triggers[index] = configs.VerificationNotificationType(trigger)
	}
	return configs.Config{
		DatabaseID:                     id,
		IsAutomaticVerificationEnabled: body.IsAutomaticVerificationEnabled,
		ScheduleType:                   configs.VerificationScheduleType(body.ScheduleType),
		Schedule:                       toSchedule(body.Schedule),
		AfterBackupKinds:               toBackupKinds(body.AfterBackupKinds),
		NotificationTriggers:           triggers,
	}
}

func fromBackupKinds(kinds []configs.BackupKind) []PhysicalBackupKind {
	contractKinds := make([]PhysicalBackupKind, len(kinds))
	for index, kind := range kinds {
		contractKinds[index] = PhysicalBackupKind(kind)
	}

	return contractKinds
}

func toBackupKinds(contractKinds []PhysicalBackupKind) []configs.BackupKind {
	kinds := make([]configs.BackupKind, len(contractKinds))
	for index, kind := range contractKinds {
		kinds[index] = configs.BackupKind(kind)
	}

	return kinds
}
