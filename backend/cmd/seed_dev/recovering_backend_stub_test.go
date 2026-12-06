package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const overdueSelfBackupReport = `{
	"status":503,"code":"instance_unhealthy","detail":"one or more instance monitoring checks failed",
	"checks":[
		{"name":"DISK","outcome":"PASSED"},
		{"name":"INTERNAL_DATABASE","outcome":"PASSED"},
		{"name":"CLIENT_TOOLS","outcome":"PASSED"},
		{"name":"VERIFICATION_AGENTS","outcome":"PASSED","staleAgentCount":0},
		{"name":"DATABASUS_BACKUPS","outcome":"FAILED","failureCode":"DESTINATIONS_FAILING"}
	],"jobs":[]
}`

// recoveringBackendStub stands in for a backend whose Databasus self-backup is overdue right after
// start: a real backend clears it only on the next minute-long incidents pass. Every request past
// the health check is refused, so the seed stops right after it.
type recoveringBackendStub struct {
	URL string

	mutex             sync.Mutex
	unhealthyLeft     int
	healthCheckCount  int
	isSignInRequested bool
}

func newRecoveringBackendStub(t *testing.T, unhealthyCount int) *recoveringBackendStub {
	t.Helper()

	stub := &recoveringBackendStub{unhealthyLeft: unhealthyCount}
	server := httptest.NewServer(http.HandlerFunc(stub.serve))
	t.Cleanup(server.Close)
	stub.URL = server.URL

	return stub
}

func (s *recoveringBackendStub) serve(writer http.ResponseWriter, request *http.Request) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if request.URL.Path != "/api/v1/system/health" {
		s.isSignInRequested = s.isSignInRequested || strings.HasPrefix(request.URL.Path, "/api/v1/")
		http.Error(writer, "refused by the stub", http.StatusTeapot)
		return
	}

	s.healthCheckCount++
	if s.unhealthyLeft > 0 {
		s.unhealthyLeft--
		writer.Header().Set("Content-Type", "application/problem+json")
		writer.WriteHeader(http.StatusServiceUnavailable)
		_, _ = writer.Write([]byte(overdueSelfBackupReport))
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	_, _ = writer.Write([]byte(`{"status":"HEALTHY","checks":[],"jobs":[]}`))
}

func (s *recoveringBackendStub) getHealthCheckCount() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.healthCheckCount
}

func (s *recoveringBackendStub) isSignInAttempted() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.isSignInRequested
}
