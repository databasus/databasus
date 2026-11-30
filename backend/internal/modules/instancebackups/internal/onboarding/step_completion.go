package onboarding

import "time"

// The master-key step is not stored here: it follows the acknowledgment of the current key.
type StepCompletion struct {
	Step        Step      `gorm:"column:step;primaryKey"`
	CompletedAt time.Time `gorm:"column:completed_at"`
}

func (StepCompletion) TableName() string { return "instancebackups_onboarding_steps" }
