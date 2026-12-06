package invitations

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

// module.go builds them from the pool, so the service never holds it.
type Repositories struct {
	invitations *invitationRepository
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{invitations: &invitationRepository{db: db}}
}

type invitationRepository struct {
	db *gorm.DB
}

const invitationColumns = "id, workspace_id, role, temporary_name, created_at, expires_at"

func (r *invitationRepository) insert(ctx context.Context, invitation Invitation, tokenHash []byte) error {
	err := database.Conn(ctx, r.db).Exec(
		`INSERT INTO workspaces_invitations
			(id, workspace_id, role, temporary_name, token_hash, created_at, expires_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
		invitation.ID, invitation.WorkspaceID, invitation.Role, invitation.TemporaryName, tokenHash,
		invitation.CreatedAt, invitation.ExpiresAt,
	).Error
	if err != nil {
		return fmt.Errorf("insert the invitation: %w", err)
	}

	return nil
}

func (r *invitationRepository) getLiveByID(
	ctx context.Context,
	invitationID uuid.UUID,
	now time.Time,
) (Invitation, bool, error) {
	var foundInvitations []Invitation

	err := database.Conn(ctx, r.db).Raw(
		"SELECT "+invitationColumns+" FROM workspaces_invitations WHERE id = ? AND expires_at > ?",
		invitationID, now,
	).Scan(&foundInvitations).Error
	if err != nil {
		return Invitation{}, false, fmt.Errorf("read the invitation: %w", err)
	}

	if len(foundInvitations) == 0 {
		return Invitation{}, false, nil
	}

	return foundInvitations[0], true, nil
}

func (r *invitationRepository) getLiveByTokenHash(
	ctx context.Context,
	tokenHash []byte,
	now time.Time,
) (Invitation, bool, error) {
	var foundInvitations []Invitation

	err := database.Conn(ctx, r.db).Raw(
		"SELECT "+invitationColumns+" FROM workspaces_invitations WHERE token_hash = ? AND expires_at > ?",
		tokenHash, now,
	).Scan(&foundInvitations).Error
	if err != nil {
		return Invitation{}, false, fmt.Errorf("read the invitation by its token: %w", err)
	}

	if len(foundInvitations) == 0 {
		return Invitation{}, false, nil
	}

	return foundInvitations[0], true, nil
}

// deleteLiveByTokenHash takes the invitation in one statement, so of two sign-ups with one link
// only one gets the row.
func (r *invitationRepository) deleteLiveByTokenHash(
	ctx context.Context,
	tokenHash []byte,
	now time.Time,
) (Invitation, bool, error) {
	var deletedInvitations []Invitation

	err := database.Conn(ctx, r.db).Raw(
		"DELETE FROM workspaces_invitations WHERE token_hash = ? AND expires_at > ? RETURNING "+invitationColumns,
		tokenHash, now,
	).Scan(&deletedInvitations).Error
	if err != nil {
		return Invitation{}, false, fmt.Errorf("take the invitation by its token: %w", err)
	}

	if len(deletedInvitations) == 0 {
		return Invitation{}, false, nil
	}

	return deletedInvitations[0], true, nil
}

func (r *invitationRepository) list(ctx context.Context, filter invitationListFilter) ([]Invitation, error) {
	query := database.Conn(ctx, r.db).
		Table("workspaces_invitations").
		Select(invitationColumns).
		Where("workspace_id = ? AND expires_at > ?", filter.workspaceID, filter.now).
		Order("created_at, id").
		Limit(filter.limit)

	if filter.after != nil {
		query = query.Where("(created_at, id) > (?, ?)", filter.after.createdAt, filter.after.invitationID)
	}

	var listedInvitations []Invitation

	err := query.Scan(&listedInvitations).Error
	if err != nil {
		return nil, fmt.Errorf("list the invitations: %w", err)
	}

	return listedInvitations, nil
}

// delete reports false when no live invitation has the ID.
func (r *invitationRepository) delete(ctx context.Context, invitationID uuid.UUID, now time.Time) (bool, error) {
	result := database.Conn(ctx, r.db).Exec(
		"DELETE FROM workspaces_invitations WHERE id = ? AND expires_at > ?", invitationID, now,
	)
	if result.Error != nil {
		return false, fmt.Errorf("delete the invitation: %w", result.Error)
	}

	return result.RowsAffected == 1, nil
}

func (r *invitationRepository) deleteExpired(ctx context.Context, now time.Time) (int64, error) {
	result := database.Conn(ctx, r.db).Exec("DELETE FROM workspaces_invitations WHERE expires_at <= ?", now)
	if result.Error != nil {
		return 0, fmt.Errorf("delete the expired invitations: %w", result.Error)
	}

	return result.RowsAffected, nil
}

type invitationListFilter struct {
	workspaceID uuid.UUID
	now         time.Time
	limit       int
	after       *invitationCursor
}
