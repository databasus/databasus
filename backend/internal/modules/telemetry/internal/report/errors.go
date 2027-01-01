package report

import "errors"

var (
	errMissingStorageType = errors.New("configured storage type unavailable")
	errMissingUsageFlags  = errors.New("telemetry usage flags unavailable")
)
