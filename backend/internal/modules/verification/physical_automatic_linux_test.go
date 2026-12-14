package verification_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
)

func (team verificationTeam) enablePhysicalAfterBackup(t *testing.T, kinds []apiclient.PhysicalBackupKind) {
	t.Helper()
	config := configInput(team.config(t))
	config.IsAutomaticVerificationEnabled = true
	config.ScheduleType = apiclient.VerificationScheduleTypeAFTERBACKUP
	config.AfterBackupKinds = kinds
	team.saveConfig(t, config)
}

func (team verificationTeam) enablePhysicalDailySchedule(t *testing.T) {
	t.Helper()
	config := configInput(team.config(t))
	config.IsAutomaticVerificationEnabled = true
	config.ScheduleType = apiclient.VerificationScheduleTypeINTERVAL
	config.Schedule = apiclient.Schedule{
		Type:           apiclient.ScheduleTypeDAILY,
		TimeOfDay:      new("04:00"),
		Weekday:        nil,
		DayOfMonth:     nil,
		CronExpression: nil,
	}
	team.saveConfig(t, config)
}

func listByStatus(
	verifications []apiclient.Verification,
	status apiclient.VerificationStatus,
) []apiclient.Verification {
	matching := []apiclient.Verification{}
	for _, verification := range verifications {
		if verification.Status == status {
			matching = append(matching, verification)
		}
	}

	return matching
}

func TestAfterBackupVerificationOfPhysicalBackups(t *testing.T) {
	t.Parallel()

	t.Run("creates no verification for a completed incremental when only fulls are chosen", func(t *testing.T) {
		t.Parallel()

		team := newPhysicalBackupTeam(t)
		team.enablePhysicalAfterBackup(t, []apiclient.PhysicalBackupKind{apiclient.PhysicalBackupKindFULL})

		team.runPhysicalBackup(t, "FULL")
		afterFull := team.list(t)
		require.Len(t, afterFull, 1)
		assert.Equal(t, apiclient.VerificationTriggerAFTERBACKUP, afterFull[0].Trigger)
		assert.Equal(t, apiclient.VerificationMethodPHYSICAL, afterFull[0].Method)
		assert.Nil(t, afterFull[0].BackupId)

		team.runPhysicalBackup(t, "INCREMENTAL")

		assert.Equal(t, afterFull, team.list(t))
	})

	t.Run("creates an after-backup verification for a completed incremental when both kinds are chosen",
		func(t *testing.T) {
			t.Parallel()

			team := newPhysicalBackupTeam(t)
			team.enablePhysicalAfterBackup(t, []apiclient.PhysicalBackupKind{
				apiclient.PhysicalBackupKindFULL,
				apiclient.PhysicalBackupKindINCREMENTAL,
			})
			team.runPhysicalBackup(t, "FULL")
			afterFull := team.list(t)
			require.Len(t, afterFull, 1)

			team.runPhysicalBackup(t, "INCREMENTAL")

			verifications := team.list(t)
			require.Len(t, verifications, 2)
			assert.Equal(t, apiclient.VerificationStatusCANCELED, team.read(t, afterFull[0].Id).Status)
			pending := listByStatus(verifications, apiclient.VerificationStatusPENDING)
			require.Len(t, pending, 1)
			assert.Equal(t, apiclient.VerificationTriggerAFTERBACKUP, pending[0].Trigger)
		})

	t.Run("keeps the running verification and leaves one pending when two backups complete meanwhile",
		func(t *testing.T) {
			t.Parallel()

			team := newPhysicalBackupTeam(t)
			team.enablePhysicalAfterBackup(t, []apiclient.PhysicalBackupKind{
				apiclient.PhysicalBackupKindFULL,
				apiclient.PhysicalBackupKindINCREMENTAL,
			})
			team.runPhysicalBackup(t, "FULL")
			agent := newClaimingAgent(t, team)
			status, body := agent.claimVerification(newPhysicalClaimRequest(100))
			require.Equal(t, http.StatusOK, status, string(body))

			team.runPhysicalBackup(t, "INCREMENTAL")
			team.runPhysicalBackup(t, "INCREMENTAL")

			verifications := team.list(t)
			assert.Len(t, listByStatus(verifications, apiclient.VerificationStatusRUNNING), 1)
			assert.Len(t, listByStatus(verifications, apiclient.VerificationStatusPENDING), 1)
		})
}

func TestVerificationSchedulerOfPhysicalBackups(t *testing.T) {
	t.Parallel()

	t.Run("creates a scheduled verification of the latest moment when the daily schedule is due", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		catalog.seedFull(t, catalog.at(0))
		catalog.enablePhysicalDailySchedule(t)

		catalog.runScheduler(t)

		verifications := catalog.list(t)
		require.Len(t, verifications, 1)
		assert.Equal(t, apiclient.VerificationTriggerSCHEDULED, verifications[0].Trigger)
		assert.Equal(t, apiclient.VerificationMethodPHYSICAL, verifications[0].Method)
		assert.Nil(t, verifications[0].BackupId)
	})

	t.Run("creates no verification when the database has no full", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		catalog.enablePhysicalDailySchedule(t)

		catalog.runScheduler(t)

		assert.Empty(t, catalog.list(t))
	})

	t.Run("creates no second verification when the schedule is due again while one is pending", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		catalog.seedFull(t, catalog.at(0))
		catalog.enablePhysicalDailySchedule(t)
		catalog.runScheduler(t)

		catalog.App.Clock.Advance(time.Hour)
		catalog.runScheduler(t)

		verifications := catalog.list(t)
		require.Len(t, verifications, 1)
		assert.Equal(t, apiclient.VerificationStatusPENDING, verifications[0].Status)
	})

	t.Run("creates no second verification when the schedule is due again while an agent runs one",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			catalog.seedFull(t, catalog.at(0))
			catalog.enablePhysicalDailySchedule(t)
			catalog.runScheduler(t)
			agent, _ := catalog.claimPhysical(t)

			catalog.App.Clock.Advance(time.Hour)
			agent.requireAcceptedHeartbeat(catalog.listRunningVerificationIDsOwnedBy(t, agent.credentials.Agent.ID))
			catalog.runScheduler(t)

			verifications := catalog.list(t)
			require.Len(t, verifications, 1)
			assert.Equal(t, apiclient.VerificationStatusRUNNING, verifications[0].Status)
		})
}
