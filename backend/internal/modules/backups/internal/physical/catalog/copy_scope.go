package catalog

import (
	"github.com/google/uuid"
)

// CopyScope names the copies through which an artifact counts as available: any stored copy, or a
// stored copy in one storage, which tells how far that storage alone can restore.
type CopyScope struct {
	StorageID *uuid.UUID
}

func AnyStoredCopy() CopyScope {
	return CopyScope{StorageID: nil}
}

func StoredCopyIn(storageID uuid.UUID) CopyScope {
	return CopyScope{StorageID: &storageID}
}

func (scope CopyScope) getStoredCondition(artifactTable, copyTable, artifactColumn string) (string, []any) {
	condition := "EXISTS (SELECT 1 FROM " + copyTable + " AS stored_copies WHERE stored_copies." + artifactColumn +
		" = " + artifactTable + ".id AND stored_copies.status = 'STORED'"
	if scope.StorageID == nil {
		return condition + ")", nil
	}

	return condition + " AND stored_copies.storage_id = ?)", []any{*scope.StorageID}
}
