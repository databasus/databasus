package verifications

// ClaimRequest is what a claiming agent offers: its free capacity and the methods it can run.
type ClaimRequest struct {
	Capacity                    AgentCapacity
	CanVerifyPhysicalBackups    bool
	CanUseStagedPhysicalRestore bool
}
