package upgrade

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"databasus-backend/e2e/upgrade/upgradecheck"
)

type currentInstanceBackupSettings struct {
	RetentionDays int `json:"retentionDays"`
	Schedule      struct {
		Type      string `json:"type"`
		TimeOfDay string `json:"timeOfDay"`
		Weekday   int    `json:"weekday"`
	} `json:"schedule"`
	ShouldBackUpEveryStorage bool     `json:"shouldBackUpEveryStorage"`
	SelectedStorageIDs       []string `json:"selectedStorageIds"`
	ExcludedStorageIDs       []string `json:"excludedStorageIds"`
}

type currentInstanceBackupStatus struct {
	PendingOnboardingSteps []string `json:"pendingOnboardingSteps"`
	Recovery               *struct {
		ID string `json:"id"`
	} `json:"recovery"`
}

func readInstanceBackupItems(ctx context.Context, api *apiClient) ([]upgradecheck.Item, error) {
	var settings currentInstanceBackupSettings
	if err := api.get(ctx, "/instance-backup-settings", &settings); err != nil {
		return nil, fmt.Errorf("read the Databasus backup settings after the upgrade: %w", err)
	}

	return []upgradecheck.Item{{
		Kind: instanceBackupItemKind,
		Name: instanceBackupItemName,
		Values: map[string]string{
			"schedule.type":            settings.Schedule.Type,
			"schedule.timeOfDay":       settings.Schedule.TimeOfDay,
			"schedule.weekday":         strconv.Itoa(settings.Schedule.Weekday),
			"retentionDays":            strconv.Itoa(settings.RetentionDays),
			"shouldBackUpEveryStorage": strconv.FormatBool(settings.ShouldBackUpEveryStorage),
			"selectedStorageIds":       strings.Join(settings.SelectedStorageIDs, ","),
			"excludedStorageIds":       strings.Join(settings.ExcludedStorageIDs, ","),
		},
	}}, nil
}

func checkInstanceNotRecovered(ctx context.Context, api *apiClient) error {
	var status currentInstanceBackupStatus
	if err := api.get(ctx, "/instance-backup-statuses", &status); err != nil {
		return fmt.Errorf("read the Databasus backup status after the upgrade: %w", err)
	}

	if status.PendingOnboardingSteps == nil || slices.Contains(status.PendingOnboardingSteps, "SETUP_CHOICE") {
		return fmt.Errorf("unexpected onboarding steps after upgrade: %v", status.PendingOnboardingSteps)
	}

	if status.Recovery != nil {
		return fmt.Errorf("an upgraded installation reports recovery %s as if it were recovered", status.Recovery.ID)
	}

	return nil
}
