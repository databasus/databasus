// Package onboarding keeps root admin's onboarding steps: their fixed order and which of them are
// completed. The master-key step follows the acknowledgment of the current key, so a replaced key
// asks again; every other step stays completed for the installation once recorded.
package onboarding

type Step string

const (
	StepLanguage    Step = "LANGUAGE"
	StepSetupChoice Step = "SETUP_CHOICE"
	StepMasterKey   Step = "MASTER_KEY"
	StepServerLoss  Step = "SERVER_LOSS"
	StepCloudLoss   Step = "CLOUD_LOSS"
)

// A release adds a step where it belongs, and an upgraded installation then shows it without the
// steps completed before.
func getOrderedSteps() []Step {
	return []Step{StepLanguage, StepSetupChoice, StepMasterKey, StepServerLoss, StepCloudLoss}
}
