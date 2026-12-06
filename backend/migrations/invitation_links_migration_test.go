package migrations_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

const invitationLinksMigrationName = "20261205221532_invitation_links.sql"

func TestInvitationLinksMigration(t *testing.T) {
	t.Parallel()

	t.Run("closes registration and keeps the other instance settings", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, invitationLinksMigrationName)
		execute(t, db, `INSERT INTO users_settings
			(is_allow_external_registrations, is_allow_member_invitations,
			 is_member_allowed_to_create_workspaces, two_factor_requirement)
			VALUES (TRUE, TRUE, FALSE, 'EMAIL')`)

		applyAllMigrations(t, db, invitationLinksMigrationName)

		assert.Equal(t, []bool{false}, listBools(t, db,
			"SELECT is_allow_external_registrations FROM users_settings"))
		assert.Equal(t, []bool{true}, listBools(t, db, `SELECT is_allow_member_invitations
			AND NOT is_member_allowed_to_create_workspaces
			AND two_factor_requirement = 'EMAIL' FROM users_settings`))
	})

	t.Run("removes invited users with their members and keeps the audit author snapshot", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, invitationLinksMigrationName)
		workspaceID := insertWorkspace(t, db)
		activeUserID := insertUserWithStatus(t, db, "active@example.com", "ACTIVE")
		invitedUserID := insertUserWithStatus(t, db, "invited@example.com", "INVITED")
		execute(t, db, `INSERT INTO workspaces_members (id, user_id, workspace_id, role, created_at)
			VALUES (gen_random_uuid(), ?, ?, 'WORKSPACE_OWNER', NOW()),
			       (gen_random_uuid(), ?, ?, 'WORKSPACE_MEMBER', NOW())`,
			activeUserID, workspaceID, invitedUserID, workspaceID)
		execute(
			t,
			db,
			`INSERT INTO lib_audit_events (id, message, author_user_id, author_email, author_name, created_at)
			VALUES (gen_random_uuid(), 'Invited user signed in', ?, 'invited@example.com', 'Invited', NOW())`,
			invitedUserID,
		)

		applyAllMigrations(t, db, invitationLinksMigrationName)

		assert.Equal(t, []uuid.UUID{activeUserID}, listIDs(t, db,
			"SELECT user_id FROM workspaces_members"))
		assert.Equal(t, []uuid.UUID{activeUserID}, listIDs(t, db, "SELECT id FROM users"))
		assert.Equal(t, []bool{true}, listBools(t, db, `SELECT author_user_id = ?
			AND author_email = 'invited@example.com' AND author_name = 'Invited'
			FROM lib_audit_events`, invitedUserID))
	})
}

func TestInvitationLinksMigrationTable(t *testing.T) {
	t.Parallel()

	t.Run("deletes the invitations of a deleted workspace", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, invitationLinksMigrationName)
		applyAllMigrations(t, db, invitationLinksMigrationName)
		workspaceID := insertWorkspace(t, db)
		execute(t, db, `INSERT INTO workspaces_invitations
			(id, workspace_id, role, temporary_name, token_hash, created_at, expires_at)
			VALUES (gen_random_uuid(), ?, 'WORKSPACE_MEMBER', 'Alex', '\\x01', NOW(), NOW() + INTERVAL '3 days')`,
			workspaceID)

		execute(t, db, "DELETE FROM workspaces WHERE id = ?", workspaceID)

		assert.Empty(t, listIDs(t, db, "SELECT id FROM workspaces_invitations"))
	})
}

func insertUserWithStatus(t *testing.T, db *gorm.DB, email, status string) uuid.UUID {
	t.Helper()

	userID := uuid.New()
	execute(t, db, `INSERT INTO users (id, email, name, password_creation_time, role, status)
		VALUES (?, ?, 'User', NOW(), 'MEMBER', ?)`, userID, email, status)

	return userID
}
