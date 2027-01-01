package accounts

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
)

type tokenRecord struct {
	APIToken
	UserID      uuid.UUID `gorm:"column:user_id"`
	TokenSha256 string    `gorm:"column:token_sha256"`
}

func (r *userRepository) getByAPITokenDigest(ctx context.Context, digest string) (UserRecord, bool, error) {
	return r.getWhere(
		ctx,
		"get API token owner",
		"id = (SELECT user_id FROM users_api_tokens WHERE token_sha256 = ?)",
		digest,
	)
}

func (r *userRepository) hasAPITokens(ctx context.Context) (bool, error) {
	var hasTokens bool
	err := database.Conn(ctx, r.db).Raw("SELECT EXISTS (SELECT FROM users_api_tokens)").Scan(&hasTokens).Error
	return hasTokens, err
}

func (r *userRepository) insertAPIToken(ctx context.Context, record tokenRecord) error {
	err := database.Conn(ctx, r.db).Table("users_api_tokens").Create(&record).Error
	if err != nil {
		return fmt.Errorf("insert API token: %w", err)
	}

	return nil
}

func (r *userRepository) deleteAPIToken(ctx context.Context, record tokenOwner) error {
	result := database.Conn(ctx, r.db).
		Exec("DELETE FROM users_api_tokens WHERE user_id = ? AND id = ?", record.userID, record.tokenID)
	if result.Error != nil {
		return fmt.Errorf("delete API token: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return ErrAPITokenNotFound
	}

	return nil
}

type tokenOwner struct {
	userID  uuid.UUID
	tokenID uuid.UUID
}

type tokenFilter struct {
	userID uuid.UUID
	limit  int
	after  *database.TimeCursor
}

func (r *userRepository) listAPITokens(ctx context.Context, filter tokenFilter) ([]APIToken, error) {
	query := database.Conn(ctx, r.db).Table("users_api_tokens").Select("id, name, created_at").
		Where("user_id = ?", filter.userID).Order("created_at DESC, id DESC").Limit(filter.limit)

	if filter.after != nil {
		query = query.Where("(created_at, id) < (?, ?)", filter.after.Time, filter.after.ID)
	}

	var tokens []APIToken
	if err := query.Find(&tokens).Error; err != nil {
		return nil, fmt.Errorf("list API tokens: %w", err)
	}

	return tokens, nil
}
