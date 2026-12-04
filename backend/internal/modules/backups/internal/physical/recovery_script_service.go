package physical

import "databasus-backend/internal/engines/postgresql/physical/recoveryscript"

func (s *Service) GetRecoveryScript() string {
	return recoveryscript.GetRecoveryScript()
}
