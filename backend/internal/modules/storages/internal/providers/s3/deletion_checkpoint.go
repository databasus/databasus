package s3

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
)

type deletionInventory struct {
	Destination      [32]byte         `json:"destination"`
	IsUnversioned    bool             `json:"is_unversioned"`
	IsMultipart      bool             `json:"is_multipart"`
	IsComplete       bool             `json:"is_complete"`
	IsDeleting       bool             `json:"is_deleting"`
	Data             []inventoryEntry `json:"data"`
	Markers          []inventoryEntry `json:"markers"`
	Uploads          []inventoryEntry `json:"uploads"`
	Cursor           inventoryCursor  `json:"scan_cursor"`
	HasDeletedKeys   bool             `json:"has_deleted_keys"`
	RequiresVersions bool             `json:"requires_versions"`
	IsFinalRecheck   bool             `json:"is_final_recheck"`
	IsRechecking     bool             `json:"is_rechecking"`
	VerifiedData     int              `json:"verified_data"`
	VerifiedMarkers  int              `json:"verified_markers"`
	VerifiedUploads  int              `json:"verified_uploads"`
	PendingPages     []pageCheck      `json:"pending_pages"`
}

func (d *inventoryScan) loadCheckpoint(ctx context.Context, endpoint string) error {
	settings := d.bucket.settings
	address := fmt.Sprintf(
		"%s\x00%s\x00%s\x00%t",
		endpoint,
		settings.Bucket,
		d.base,
		settings.IsVirtualHostedStyle,
	)
	destination := sha256.Sum256([]byte(address))

	d.state.Destination = destination

	if d.checkpoint != nil {
		progress, found, err := d.checkpoint.Load(ctx)
		if err != nil {
			return err
		}

		if found {
			if err = json.Unmarshal(progress, &d.state); err != nil {
				return err
			}

			if d.state.Destination != destination {
				return errors.New("S3 cleanup destination changed")
			}

			d.hasResumed = true
		}
	}

	return nil
}

func (d *inventoryScan) resume(ctx context.Context) error {
	mode := d.bucket.inspectVersioning(ctx, d.client)
	if (d.state.IsDeleting && d.state.IsUnversioned) || (mode == versionHistory && !d.state.RequiresVersions) {
		return d.requireVersions(ctx)
	}

	isUnversioned := mode == neverVersioned && !d.state.RequiresVersions
	if d.state.IsDeleting || isUnversioned != d.state.IsUnversioned {
		d.state.IsUnversioned = isUnversioned
		return d.reset(ctx)
	}

	state := &d.state
	if !state.isValid() {
		return errors.Join(errors.New("invalid deletion checkpoint"), d.reset(ctx))
	}

	// A previous claim's completed scan cannot authorize deletion or prove absence.
	if state.IsRechecking && state.IsComplete && len(state.PendingPages) == 0 {
		return d.reset(ctx)
	}

	return nil
}

func (state *deletionInventory) isValid() bool {
	return state.VerifiedData >= 0 && state.VerifiedData <= len(state.Data) &&
		state.VerifiedMarkers >= 0 && state.VerifiedMarkers <= len(state.Markers) &&
		state.VerifiedUploads >= 0 && state.VerifiedUploads <= len(state.Uploads) &&
		(!state.IsComplete || state.IsMultipart)
}

func (d *inventoryScan) save(ctx context.Context) error { return d.saveInventory(ctx, d.state) }

func (d *inventoryScan) saveInventory(ctx context.Context, inventory deletionInventory) error {
	if d.checkpoint == nil {
		return nil
	}

	progress, err := json.Marshal(inventory)
	if err != nil {
		return err
	}

	return d.checkpoint.Save(ctx, progress)
}

func (d *inventoryScan) reset(ctx context.Context) error {
	d.hasResumed = false
	d.state = deletionInventory{
		Destination:      d.state.Destination,
		IsUnversioned:    d.state.IsUnversioned,
		RequiresVersions: d.state.RequiresVersions,
		HasDeletedKeys:   d.state.HasDeletedKeys,
	}

	return d.save(ctx)
}

func (d *inventoryScan) requireVersions(ctx context.Context) error {
	d.state.RequiresVersions = true
	d.state.IsUnversioned = false
	return d.reset(ctx)
}
