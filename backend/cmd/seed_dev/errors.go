package main

import "fmt"

type apiError struct {
	StatusCode int
	Reason     string
}

func (e *apiError) Error() string {
	return e.Reason
}

type unhealthyBackendError struct {
	BaseURL string
	Reason  string
}

func (e *unhealthyBackendError) Error() string {
	return fmt.Sprintf("backend at %s reports itself unhealthy: %s", e.BaseURL, e.Reason)
}
