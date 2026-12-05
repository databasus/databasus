// Package local stores files in the data folder of the instance, or in a sub-path inside it, staging
// each one in the temp folder until it is complete.
package local

import "databasus-backend/internal/modules/storages/internal/providers"

// Settings hold the sub-path of the storage folder inside the data folder; empty means the data
// folder itself.
type Settings struct {
	SubPath string
}

func (Settings) GetType() providers.Type {
	return providers.TypeLocal
}
