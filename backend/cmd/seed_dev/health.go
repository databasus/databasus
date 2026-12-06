package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	apiclient "databasus-backend/internal/lib/apiclient"
)

const healthRecheckInterval = 2 * time.Second

// waitForHealthyBackend rechecks an unhealthy backend until the wait ends: right after a start,
// the backend can report a failure that its next background pass clears, such as an overdue
// Databasus self-backup that the incidents job closes a minute later.
func waitForHealthyBackend(ctx context.Context, client *apiClient, wait time.Duration, logger *slog.Logger) error {
	deadline := time.Now().Add(wait)
	isWaitLogged := false

	for {
		err := checkBackendHealth(ctx, client, logger)

		var unhealthy *unhealthyBackendError
		if !errors.As(err, &unhealthy) {
			return err
		}

		remaining := time.Until(deadline)
		if remaining <= 0 {
			return err
		}

		if !isWaitLogged {
			logger.InfoContext(ctx, "waiting for the backend to report itself healthy",
				slog.String("reason", unhealthy.Reason), slog.Duration("wait", wait))
			isWaitLogged = true
		}

		select {
		case <-ctx.Done():
			return err
		case <-time.After(min(healthRecheckInterval, remaining)):
		}
	}
}

func checkBackendHealth(ctx context.Context, client *apiClient, logger *slog.Logger) error {
	healthClient, err := apiclient.NewClientWithResponses(client.baseURL+"/api/v1",
		apiclient.WithHTTPClient(client.httpClient))
	if err != nil {
		return fmt.Errorf("create backend health client: %w", err)
	}

	response, err := healthClient.GetInstanceHealthWithResponse(ctx)
	if err != nil {
		return fmt.Errorf("backend at %s does not answer, start the app with `mise run run`: %w", client.baseURL, err)
	}
	if response.JSON200 != nil {
		return nil
	}

	if report := response.ApplicationproblemJSON503; report != nil {
		if hasOnlyStaleAgents(report) {
			for _, check := range report.Checks {
				if check.Name == apiclient.HealthCheckNameVERIFICATIONAGENTS {
					logger.WarnContext(ctx, "seeding with stale verification agents",
						slog.Int("stale_agent_count", *check.StaleAgentCount))
				}
			}
			return nil
		}
		return &unhealthyBackendError{BaseURL: client.baseURL, Reason: describeHealthFailure(report)}
	}

	return fmt.Errorf("backend at %s reports itself unhealthy: %s", client.baseURL,
		readRefusalReason(response.StatusCode(), response.Body))
}

func hasOnlyStaleAgents(report *apiclient.HealthProblem) bool {
	if report.Code != apiclient.ProblemCodeInstanceUnhealthy || report.Jobs == nil {
		return false
	}

	var agents *apiclient.HealthCheck
	for _, check := range report.Checks {
		if check.Name == apiclient.HealthCheckNameVERIFICATIONAGENTS {
			agents = &check
		} else if check.Outcome != apiclient.HealthCheckOutcomePASSED {
			return false
		}
	}

	if agents == nil {
		return false
	}
	if agents.Outcome != apiclient.HealthCheckOutcomeFAILED || agents.FailureCode == nil ||
		*agents.FailureCode != apiclient.HealthCheckFailureCodeAGENTSSTALE ||
		agents.StaleAgentCount == nil || *agents.StaleAgentCount <= 0 {
		return false
	}
	for _, job := range report.Jobs {
		if job.IsStale {
			return false
		}
	}
	return true
}

func describeHealthFailure(report *apiclient.HealthProblem) string {
	reasons := []string{report.Detail}
	for _, check := range report.Checks {
		if check.Outcome != apiclient.HealthCheckOutcomeFAILED {
			continue
		}
		reason := string(check.Name)
		if check.FailureCode != nil {
			reason += ": " + string(*check.FailureCode)
		}
		reasons = append(reasons, reason)
	}
	for _, job := range report.Jobs {
		if job.IsStale {
			reasons = append(reasons, "stale background job: "+job.Name)
		}
	}
	return strings.Join(reasons, "; ")
}
