package sessions

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

// module.go builds the repositories from the pool, so the services never hold it.
type Repositories struct {
	sessions *sessionRepository
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{sessions: &sessionRepository{db: db}}
}

type sessionRepository struct {
	db *gorm.DB
}

func (r *sessionRepository) insert(ctx context.Context, session Session) error {
	err := database.Conn(ctx, r.db).Create(&session).Error
	if err != nil {
		return fmt.Errorf("insert the session: %w", err)
	}

	return nil
}

func (r *sessionRepository) getByTokenSha256(ctx context.Context, tokenSha256 string) (Session, bool, error) {
	var found []Session

	err := database.Conn(ctx, r.db).Where("token_sha256 = ?", tokenSha256).Limit(1).Find(&found).Error
	if err != nil {
		return Session{}, false, fmt.Errorf("get the session: %w", err)
	}

	if len(found) == 0 {
		return Session{}, false, nil
	}

	return found[0], true, nil
}

// recordUse leaves a use recorded less than lastUseWriteInterval ago unchanged, so frequent requests
// do not turn every read into a write. It reports whether it stored the use.
func (r *sessionRepository) recordUse(ctx context.Context, sessionID uuid.UUID, now time.Time) (bool, error) {
	update := database.Conn(ctx, r.db).Exec(
		"UPDATE users_sessions SET last_used_at = ? WHERE id = ? AND last_used_at <= ?",
		now, sessionID, now.Add(-lastUseWriteInterval),
	)
	if update.Error != nil {
		return false, fmt.Errorf("record the session use: %w", update.Error)
	}

	return update.RowsAffected > 0, nil
}

type sessionListFilter struct {
	userID uuid.UUID
	limit  int
	after  *sessionCursor
}

func (r *sessionRepository) list(ctx context.Context, filter sessionListFilter) ([]Session, error) {
	query := database.Conn(ctx, r.db).
		Where("user_id = ?", filter.userID).
		Order("last_used_at DESC, id DESC").
		Limit(filter.limit)

	if filter.after != nil {
		query = query.Where("(last_used_at, id) < (?, ?)", filter.after.lastUsedAt, filter.after.sessionID)
	}

	var listed []Session

	err := query.Find(&listed).Error
	if err != nil {
		return nil, fmt.Errorf("list the sessions: %w", err)
	}

	return listed, nil
}

func (r *sessionRepository) deleteByID(ctx context.Context, sessionID uuid.UUID) error {
	err := database.Conn(ctx, r.db).Exec("DELETE FROM users_sessions WHERE id = ?", sessionID).Error
	if err != nil {
		return fmt.Errorf("delete the session: %w", err)
	}

	return nil
}

func (r *sessionRepository) deleteByUserID(ctx context.Context, userID uuid.UUID) error {
	err := database.Conn(ctx, r.db).Exec("DELETE FROM users_sessions WHERE user_id = ?", userID).Error
	if err != nil {
		return fmt.Errorf("delete the sessions of the user: %w", err)
	}

	return nil
}
