package connection

import "errors"

// TestResult is the outcome of a connection test. Reason classifies a failure where the engine can,
// such as a missing replication privilege or an unreadable SQLite file; Error is the server's message,
// empty after a success.
type TestResult struct {
	IsConnected bool
	Reason      *string
	Error       string
}

// classifiedConnectionFailure is an engine error that names the step that failed. Each engine
// implements it on its own error type, so this package never switches on the engine.
type classifiedConnectionFailure interface {
	error
	GetConnectionFailure() string
}

func newTestResult(testErr error) TestResult {
	if testErr == nil {
		return TestResult{IsConnected: true, Reason: nil, Error: ""}
	}

	if classifiedErr, isClassified := errors.AsType[classifiedConnectionFailure](testErr); isClassified {
		reason := classifiedErr.GetConnectionFailure()

		return TestResult{IsConnected: false, Reason: &reason, Error: testErr.Error()}
	}

	return TestResult{IsConnected: false, Reason: nil, Error: testErr.Error()}
}
