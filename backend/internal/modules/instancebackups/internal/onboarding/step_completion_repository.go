package onboarding

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"databasus-backend/internal/lib/database"
)

type Repositories struct {
	completions *stepCompletionRepository
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{completions: &stepCompletionRepository{db: db}}
}

type stepCompletionRepository struct {
	db *gorm.DB
}

// lockChanges serializes step completions until the transaction in ctx ends, so two requests cannot
// both pass the order check against the same pending steps.
func (r *stepCompletionRepository) lockChanges(ctx context.Context) error {
	if err := database.RequireTransaction(ctx); err != nil {
		return err
	}

	err := database.Conn(ctx, r.db).
		Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", "instancebackups_onboarding_steps").Error
	if err != nil {
		return fmt.Errorf("lock the onboarding steps: %w", err)
	}

	return nil
}

func (r *stepCompletionRepository) listCompletedSteps(ctx context.Context) ([]Step, error) {
	var completions []StepCompletion

	if err := database.Conn(ctx, r.db).Find(&completions).Error; err != nil {
		return nil, fmt.Errorf("read the completed onboarding steps: %w", err)
	}

	steps := make([]Step, 0, len(completions))
	for _, completion := range completions {
		steps = append(steps, completion.Step)
	}

	return steps, nil
}

func (r *stepCompletionRepository) insertIfMissing(ctx context.Context, step Step, completedAt time.Time) error {
	completion := StepCompletion{Step: step, CompletedAt: completedAt}

	err := database.Conn(ctx, r.db).Clauses(clause.OnConflict{DoNothing: true}).Create(&completion).Error
	if err != nil {
		return fmt.Errorf("record the onboarding step %s: %w", step, err)
	}

	return nil
}
