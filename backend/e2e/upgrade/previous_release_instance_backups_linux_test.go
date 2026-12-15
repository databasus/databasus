package upgrade

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"databasus-backend/e2e/upgrade/upgradecheck"
)

const (
	instanceBackupItemKind          = "Databasus backup settings"
	instanceBackupItemName          = "instance"
	instanceBackupScheduleType      = "WEEKLY"
	instanceBackupScheduleTimeOfDay = "04:15"
	instanceBackupScheduleWeekday   = 5
	instanceBackupRetentionDays     = 12
)

// writeInstanceBackupSettings changes every Databasus backup setting from its default. The manual
// mode with nothing selected leaves the previous release without a destination, so it starts no
// backup of itself, and the excluded list is kept whichever mode is on.
func writeInstanceBackupSettings(
	ctx context.Context,
	api *apiClient,
	excludedStorageID string,
) ([]upgradecheck.Item, error) {
	settings := map[string]any{
		"schedule": map[string]any{
			"type":      instanceBackupScheduleType,
			"timeOfDay": instanceBackupScheduleTimeOfDay,
			"weekday":   instanceBackupScheduleWeekday,
		},
		"retentionDays":            instanceBackupRetentionDays,
		"shouldBackUpEveryStorage": false,
		"selectedStorageIds":       []string{},
		"excludedStorageIds":       []string{excludedStorageID},
	}
	if err := api.send(ctx, http.MethodPut, "/instance-backup-settings", settings, nil); err != nil {
		return nil, fmt.Errorf("save the Databasus backup settings: %w", err)
	}

	return []upgradecheck.Item{{
		Kind: instanceBackupItemKind,
		Name: instanceBackupItemName,
		Values: map[string]string{
			"schedule.type":            instanceBackupScheduleType,
			"schedule.timeOfDay":       instanceBackupScheduleTimeOfDay,
			"schedule.weekday":         strconv.Itoa(instanceBackupScheduleWeekday),
			"retentionDays":            strconv.Itoa(instanceBackupRetentionDays),
			"shouldBackUpEveryStorage": "false",
			"selectedStorageIds":       "",
			"excludedStorageIds":       excludedStorageID,
		},
	}}, nil
}
