package storage

import (
	"errors"

	"databasus-backend/internal/modules/storages/internal/providers"
)

// TestResult is the outcome of a connection test. Error is empty when the storage was reached.
type TestResult struct {
	MultipartStage string
	IsLockFailure  bool
	IsConnected    bool
	Error          string
}

func newTestResult(testErr error) TestResult {
	if testErr != nil {
		var stage string
		if failure, ok := errors.AsType[*providers.MultipartProbeError](testErr); ok {
			stage = failure.Stage
		}

		return TestResult{
			MultipartStage: stage,
			IsLockFailure:  errors.Is(testErr, providers.ErrObjectLock),
			IsConnected:    false,
			Error:          testErr.Error(),
		}
	}

	return TestResult{IsLockFailure: false, IsConnected: true, Error: ""}
}
