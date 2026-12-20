package migrations_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSetupChoiceMigration(t *testing.T) {
	t.Parallel()

	const migration = "20261216142713_instancebackups_setup_choice.sql"

	for _, scenario := range []struct {
		name        string
		hasDatabase bool
		steps       []string
	}{
		{"fresh installation", false, nil},
		{"storage alone", false, []string{"LANGUAGE", "SERVER_LOSS", "CLOUD_LOSS"}},
		{"database in another workspace", true, []string{"LANGUAGE"}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			db := openDatabaseMigratedBefore(t, migration)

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

			applyAllMigrations(t, db, migration)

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
