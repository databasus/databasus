package s3

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/minio/minio-go/v7"

	"databasus-backend/internal/modules/storages/internal/providers"
)

type fileDeletion struct {
	*inventoryScan
}

func (b *bucket) deleteFile(ctx context.Context, access providers.FileAccess) error {
	ctx, cancel := context.WithTimeout(ctx, s3DeleteTimeout)
	defer cancel()

	scan, err := b.newInventoryScan(ctx, access)
	if err != nil {
		return err
	}

	deletion := fileDeletion{inventoryScan: scan}
	return deletion.run(ctx)
}

func (d *fileDeletion) run(ctx context.Context) error {
	hasDeletedData, hasDeletedMarkers, hasAbortedUploads := false, false, false
	for {
		if err := d.discover(ctx); err != nil {
			return err
		}
		if err := d.checkProtection(ctx); err != nil {
			if errors.Is(err, errMissingVersion) {
				return errors.Join(err, d.reset(ctx))
			}
			return err
		}

		state := d.state
		if len(state.Uploads)+len(state.Data)+len(state.Markers) == 0 {
			return d.confirmAbsence(ctx)
		}
		if (hasDeletedData && len(state.Data) > 0) || (hasDeletedMarkers && len(state.Markers) > 0) ||
			(hasAbortedUploads && len(state.Uploads) > 0) {
			return errors.Join(errors.New("S3 objects remain after deletion"), d.reset(ctx))
		}

		if len(state.Uploads) > 0 {
			if err := d.abortUploads(ctx, state.Uploads); err != nil {
				return err
			}
			hasAbortedUploads = true
		}

		// Removing a marker can expose older data. Only a fresh scan can authorize that step.
		entries := state.Data
		if len(entries) == 0 {
			entries = state.Markers
		}
		if err := d.removeEntries(ctx, state, entries); err != nil {
			return err
		}

		if len(state.Data) > 0 {
			// A mode change means the delete may have created markers instead of removing data.
			hasDeletedData = state.IsUnversioned == d.state.IsUnversioned
		} else if len(entries) > 0 {
			hasDeletedMarkers = true
		}
	}
}

func (d *fileDeletion) confirmAbsence(ctx context.Context) error {
	if !d.state.IsUnversioned {
		return nil
	}
	if !d.state.HasDeletedKeys {
		return d.confirmOrdinaryMode(ctx)
	}

	// A timeout during confirmation must leave a durable requirement to check hidden versions.
	if err := d.requireVersions(ctx); err != nil {
		return err
	}
	mode := d.bucket.inspectVersioning(ctx, d.client)
	if mode == inspectionRefused && ctx.Err() == nil {
		d.state.RequiresVersions = false
		return errors.Join(errInspectionUnavailable, d.save(ctx))
	}
	if mode != neverVersioned {
		return errors.New("S3 versioning unconfirmed after deletion")
	}
	d.state.RequiresVersions = false
	d.state.IsUnversioned = true
	return d.save(ctx)
}

func (d *fileDeletion) abortUploads(ctx context.Context, uploads []inventoryEntry) error {
	// An abort may succeed even when its response is lost.
	if err := d.reset(ctx); err != nil {
		return err
	}
	core := minio.Core{Client: d.client}
	for _, upload := range uploads {
		if err := core.AbortMultipartUpload(ctx, d.bucket.settings.Bucket, upload.Key, upload.UploadID); err != nil {
			return errors.New("failed to abort incomplete S3 upload")
		}
	}
	return nil
}

func (d *fileDeletion) removeEntries(ctx context.Context, state deletionInventory, entries []inventoryEntry) error {
	if state.IsUnversioned {
		return d.removeKeys(ctx, entries)
	}

	state.IsDeleting = true
	for batch := range slices.Chunk(entries, 1000) {
		if err := d.saveInventory(ctx, state); err != nil {
			return err
		}

		if err := d.removeVersions(ctx, batch); err != nil {
			if errors.Is(err, errDeleteRefused) {
				return errors.Join(err, d.reset(ctx))
			}

			return err
		}

		if err := d.reset(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (d *fileDeletion) removeKeys(ctx context.Context, entries []inventoryEntry) error {
	for _, entry := range entries {
		if err := d.confirmOrdinaryMode(ctx); err != nil {
			return err
		}

		// Leave time to record the acknowledgement before the claim expires.
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < time.Second {
			return context.DeadlineExceeded
		}

		if err := d.removeKey(ctx, entry.Key); err != nil || d.state.RequiresVersions {
			return err
		}
	}

	return nil
}

func (d *fileDeletion) removeKey(ctx context.Context, key string) error {
	address, err := d.client.Presign(ctx, http.MethodDelete, d.bucket.settings.Bucket, key, time.Minute, nil)
	if err != nil {
		return errors.New("cannot sign S3 deletion request")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodDelete, address.String(), nil)
	if err != nil {
		return errors.New("invalid S3 deletion request")
	}

	inFlight := deletionInventory{
		Destination: d.state.Destination, HasDeletedKeys: d.state.HasDeletedKeys,
		IsUnversioned: true, IsComplete: true, IsMultipart: true, IsDeleting: true,
	}
	if err := d.saveInventory(ctx, inFlight); err != nil {
		return err
	}

	response, err := d.bucket.provider.transports.get(d.bucket.settings.IsSkipTLSVerify).RoundTrip(request)
	if err != nil {
		return errors.New("unconfirmed S3 deletion")
	}
	defer func() { _ = response.Body.Close() }()

	markers := response.Header.Values("X-Amz-Delete-Marker")
	if len(markers) > 1 || (len(markers) == 1 && markers[0] != "false") ||
		response.Header.Values("X-Amz-Version-Id") != nil {
		return d.requireVersions(ctx)
	}

	switch response.StatusCode {
	case http.StatusNoContent:
		d.state.HasDeletedKeys = true
	case http.StatusForbidden, http.StatusUnauthorized:
		return errors.Join(fmt.Errorf("object %s: %w (%s)", key, errDeleteRefused, s3ErrCodeAccessDenied), d.reset(ctx))
	default:
		return fmt.Errorf("unconfirmed S3 deletion: HTTP %d", response.StatusCode)
	}

	return d.reset(ctx)
}

func (d *fileDeletion) removeVersions(ctx context.Context, entries []inventoryEntry) error {
	pending := make(map[inventoryEntry]bool, len(entries))
	objects := make(chan minio.ObjectInfo, len(entries))
	for _, entry := range entries {
		pending[entry] = true
		objects <- minio.ObjectInfo{Key: entry.Key, VersionID: entry.VersionID}
	}
	close(objects)

	var firstErr error
	hasUnknownOutcome := false
	count := 0
	for outcome := range d.client.RemoveObjectsWithResult(ctx, d.bucket.settings.Bucket, objects, minio.RemoveObjectsOptions{}) {
		count++
		entry := inventoryEntry{Key: outcome.ObjectName, VersionID: outcome.ObjectVersionID}
		if !pending[entry] {
			hasUnknownOutcome = true
			if firstErr == nil {
				firstErr = errors.New("unexpected S3 deletion result")
			}
		}
		delete(pending, entry)
		if outcome.Err == nil {
			continue
		}
		response := minio.ToErrorResponse(outcome.Err)
		code := response.Code
		if code == s3ErrCodeNoSuchKey {
			continue
		}
		if code != s3ErrCodeAccessDenied && response.StatusCode != 401 && response.StatusCode != 403 {
			hasUnknownOutcome = true
		}
		if firstErr == nil {
			firstErr = fmt.Errorf(
				"object %s: S3 deletion failed (%s)",
				outcome.ObjectName,
				code,
			)
		}
	}
	if count != len(entries) || len(pending) > 0 {
		return errors.Join(errors.New("incomplete S3 deletion response"), firstErr)
	}
	if firstErr != nil {
		if hasUnknownOutcome {
			return firstErr
		}
		return errors.Join(errDeleteRefused, firstErr)
	}
	return ctx.Err()
}
