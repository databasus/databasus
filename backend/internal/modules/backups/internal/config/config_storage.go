package config

import "github.com/google/uuid"

// ID identifies the selection, not the storage: removing the storage deletes the row and adding it
// again creates a new one, so a copy made for an earlier selection never publishes under a later one.
type ConfigStorage struct {
	ID        uuid.UUID
	StorageID uuid.UUID
	Sync      StorageSync
}

type StorageSync struct {
	StoredBackupCount  int64
	PendingBackupCount int64
	FailingBackupCount int64
}
