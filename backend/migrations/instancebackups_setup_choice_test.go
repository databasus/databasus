package migrations_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSetupChoiceMigration(t *testing.T) {
	t.Parallel()

	const original = "20261216142713_instancebackups_setup_choice.sql"
	const backfill = "20261227202300_instancebackups_complete_setup_with_database.sql"

	for _, scenario := range []struct {
		name        string
		migration   string
		hasDatabase bool
		steps       []string
	}{
		{"leaves all steps pending after a fresh installation", original, false, nil},
		{"leaves the choice pending with storage alone", original, false, []string{"LANGUAGE", "SERVER_LOSS", "CLOUD_LOSS"}},
		{"completes the choice with a database in another workspace", original, true, []string{"LANGUAGE"}},
		{"completes the choice when a database was added after upgrade", backfill, true, []string{"LANGUAGE"}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			db := openDatabaseMigratedBefore(t, scenario.migration)

			if scenario.steps != nil {
				insertStorage(t, db, insertWorkspace(t, db))
				execute(
					t,
					db,
					"UPDATE instancebackups_configs SET master_key_acknowledged_at=NOW(), acknowledged_master_key_sha256=repeat('a',64)",
				)
				for _, step := range scenario.steps {
					execute(t, db, "INSERT INTO instancebackups_onboarding_steps VALUES (?, NOW())", step)
				}
			}

			if scenario.hasDatabase {
				workspaceID := insertWorkspace(t, db)
				insertMigratedDatabase(t, db, &workspaceID)
			}

			applyAllMigrations(t, db, scenario.migration)

			const query = "SELECT step FROM instancebackups_onboarding_steps"
			steps := scenario.steps
			if scenario.hasDatabase {
				steps = append(steps, "SETUP_CHOICE")
			}

			require.ElementsMatch(t, steps, listStrings(t, db, query))
			if scenario.steps != nil {
				const preserved = `SELECT EXISTS(SELECT 1 FROM storages)
					AND master_key_acknowledged_at IS NOT NULL AND acknowledged_master_key_sha256=repeat('a',64)
					FROM instancebackups_configs`
				require.Equal(t, []bool{true}, listBools(t, db, preserved))
			}
		})
	}
}
