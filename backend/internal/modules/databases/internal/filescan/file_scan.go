package filescan

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	filesengine "databasus-backend/internal/engines/files"
)

type Status string

const (
	StatusRunning   Status = "RUNNING"
	StatusCompleted Status = "COMPLETED"
	StatusFailed    Status = "FAILED"
	StatusCanceled  Status = "CANCELED"
)

// Snapshot is a file scan as one read sees it.
type Snapshot struct {
	ID                uuid.UUID
	Status            Status
	Progress          filesengine.ScanProgress
	ExclusionPatterns []string
	Elapsed           time.Duration
	// FailureReason is set only for StatusFailed.
	FailureReason string
}

// fileScan is one scan in the registry. Its fields after the mutex change when the scan ends.
type fileScan struct {
	id                uuid.UUID
	userID            uuid.UUID
	workspaceID       uuid.UUID
	exclusionPatterns []string
	engineScan        *filesengine.Scan
	cancel            context.CancelCauseFunc
	startedAt         time.Time
	ended             chan struct{}

	mutex         sync.Mutex
	status        Status
	endedAt       time.Time
	failureReason string
}

func (s *fileScan) end(status Status, failureReason string, endedAt time.Time) {
	s.mutex.Lock()
	s.status = status
	s.failureReason = failureReason
	s.endedAt = endedAt
	s.mutex.Unlock()

	close(s.ended)
}

func (s *fileScan) isEndedBefore(moment time.Time) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.status != StatusRunning && s.endedAt.Before(moment)
}

func (s *fileScan) isRunning() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.status == StatusRunning
}

func (s *fileScan) getSnapshot(now time.Time) Snapshot {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	elapsedUntil := now
	if s.status != StatusRunning {
		elapsedUntil = s.endedAt
	}

	progress := s.engineScan.GetProgress()
	if s.status != StatusRunning {
		progress.CurrentDirectory = ""
	}

	return Snapshot{
		ID:                s.id,
		Status:            s.status,
		Progress:          progress,
		ExclusionPatterns: s.exclusionPatterns,
		Elapsed:           max(elapsedUntil.Sub(s.startedAt), 0),
		FailureReason:     s.failureReason,
	}
}
