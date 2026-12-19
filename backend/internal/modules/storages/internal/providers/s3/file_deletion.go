package s3

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	smithyhttp "github.com/aws/smithy-go/transport/http"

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
	mode := d.inspectVersioning(ctx)
	if (mode == inspectionRefused || mode == versioningDenied) && ctx.Err() == nil {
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

	for _, upload := range uploads {
		if _, err := d.client.AbortMultipartUpload(
			ctx,
			&s3.AbortMultipartUploadInput{
				Bucket:   &d.bucket.settings.Bucket,
				Key:      &upload.Key,
				UploadId: &upload.UploadID,
			},
		); err != nil {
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
	inFlight := deletionInventory{
		Destination: d.state.Destination, HasDeletedKeys: d.state.HasDeletedKeys,
		IsUnversioned: true, IsComplete: true, IsMultipart: true, IsDeleting: true,
	}
	if err := d.saveInventory(ctx, inFlight); err != nil {
		return err
	}

	err := d.deleteObject(ctx, inventoryEntry{Key: key})
	switch {
	case errors.Is(err, errMissingVersion):
		return d.requireVersions(ctx)
	case errors.Is(err, errPermissionDenied):
		return errors.Join(fmt.Errorf("object %s: %w (%s)", key, errDeleteRefused, s3ErrCodeAccessDenied), d.reset(ctx))
	case errors.Is(err, errDeleteRefused):
		return errors.Join(err, d.reset(ctx))
	case err != nil:
		return err
	}

	d.state.HasDeletedKeys = true

	return d.reset(ctx)
}

func (d *inventoryScan) deleteObject(ctx context.Context, target inventoryEntry) error {
	request := inspectResponse(d.client.DeleteObject, &s3.DeleteObjectInput{
		Bucket: &d.bucket.settings.Bucket, Key: &target.Key, VersionId: optionalValue(target.VersionID),
	})

	var response *http.Response
	const lockCode = "ObjectLockedByBucketPolicy"
	isLocked := false
	err := request(ctx, func(reply *http.Response) {
		response = reply
		isLocked = reply.StatusCode == http.StatusConflict && d.isVerifiedR2() &&
			HasR2Error(reply, lockCode)
	})
	if err != nil {
		return errors.New("unconfirmed S3 deletion")
	}

	markers := response.Header.Values("X-Amz-Delete-Marker")
	versions := response.Header.Values("X-Amz-Version-Id")
	if len(markers) > 1 || (len(markers) == 1 && markers[0] != "false") ||
		(versions != nil && (len(versions) != 1 || target.VersionID == "" || versions[0] != target.VersionID)) {
		return errMissingVersion
	}

	if isLocked {
		return fmt.Errorf("object %s: %w (%s)", target.Key, errDeleteRefused, lockCode)
	}

	switch response.StatusCode {
	case http.StatusNoContent:
		return nil
	case http.StatusForbidden, http.StatusUnauthorized:
		return errPermissionDenied
	default:
		return fmt.Errorf("unconfirmed S3 deletion: HTTP %d", response.StatusCode)
	}
}

func (d *fileDeletion) removeVersions(ctx context.Context, entries []inventoryEntry) error {
	pending := make(map[inventoryEntry]bool, len(entries))
	objects := make([]types.ObjectIdentifier, 0, len(entries))
	for _, entry := range entries {
		pending[entry] = true
		objects = append(objects, types.ObjectIdentifier{Key: &entry.Key, VersionId: &entry.VersionID})
	}

	reply, err := d.client.DeleteObjects(
		ctx,
		&s3.DeleteObjectsInput{Bucket: &d.bucket.settings.Bucket, Delete: &types.Delete{Objects: objects}},
		func(options *s3.Options) {
			options.APIOptions = append(options.APIOptions, smithyhttp.AddContentChecksumMiddleware)
		},
	)
	if err != nil {
		if status := getStatusCode(err); status == 401 || status == 403 {
			return errDeleteRefused
		}

		return errors.New("unconfirmed S3 deletion")
	}

	confirm := func(entry inventoryEntry) bool {
		if !pending[entry] {
			return false
		}

		delete(pending, entry)
		return true
	}

	for _, deleted := range reply.Deleted {
		if !confirm(inventoryEntry{Key: aws.ToString(deleted.Key), VersionID: aws.ToString(deleted.VersionId)}) {
			return errors.New("unexpected S3 deletion result")
		}
	}

	var refusal error
	for _, failure := range reply.Errors {
		entry := inventoryEntry{Key: aws.ToString(failure.Key), VersionID: aws.ToString(failure.VersionId)}
		if !confirm(entry) {
			return errors.New("unexpected S3 deletion result")
		}

		switch aws.ToString(failure.Code) {
		case s3ErrCodeNoSuchKey:
			continue
		case s3ErrCodeAccessDenied:
			if refusal == nil {
				refusal = errors.Join(
					errDeleteRefused,
					fmt.Errorf("object %s: S3 deletion failed (%s)", entry.Key, s3ErrCodeAccessDenied),
				)
			}
		default:
			return errors.New("unconfirmed S3 deletion")
		}
	}

	if len(pending) > 0 || len(reply.Deleted)+len(reply.Errors) != len(entries) {
		return errors.New("incomplete S3 deletion response")
	}

	if refusal != nil {
		return refusal
	}

	return ctx.Err()
}
