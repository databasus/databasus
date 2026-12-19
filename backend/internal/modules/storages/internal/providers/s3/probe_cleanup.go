package s3

import (
	"context"
	"errors"
	"fmt"
)

func (d *inventoryScan) isProtected(ctx context.Context, probe probeObject) bool {
	if probe.target.VersionID == "" || !probe.object.minimum.IsZero() {
		return !probe.object.minimum.IsZero()
	}

	until, err := d.bucket.getRetention(ctx, d.client, probe.object)
	return err == nil && until.After(d.bucket.provider.clock.Now())
}

func probeCleanupFailure(operation string, err error) error {
	if errors.Is(err, errPermissionDenied) {
		return fmt.Errorf("permission to %s was denied. Check the storage permissions before testing again", operation)
	}

	return fmt.Errorf("could not %s. Check the storage before testing again", operation)
}

func (d *inventoryScan) cleanupProbes(ctx context.Context, probes [2]probeObject) error {
	isMixed := (probes[0].target.VersionID == "") != (probes[1].target.VersionID == "")
	d.state.IsUnversioned = !isMixed && probes[0].target.VersionID == ""
	isProtected := [2]bool{d.isProtected(ctx, probes[0]), d.isProtected(ctx, probes[1])}

	if d.state.IsUnversioned {
		if err := d.confirmOrdinaryMode(ctx); err != nil {
			return probeCleanupFailure("verify bucket versioning", err)
		}
	}

	var failure error
	for index, probe := range probes {
		if isProtected[index] || isMixed && probe.target.VersionID == "" {
			continue
		}

		if err := d.deleteObject(ctx, probe.target); err != nil {
			failure = probeCleanupFailure("delete test files", err)

			if d.state.IsUnversioned && errors.Is(err, errMissingVersion) {
				return failure
			}
		}
	}

	switch {
	case failure != nil:
		return failure
	case isMixed:
		return probeCleanupFailure("verify version IDs for both test files", nil)
	case isProtected[0] && isProtected[1]:
		return nil
	case isProtected[0] || isProtected[1]:
		return probeCleanupFailure("verify protection for both test files", nil)
	}

	if err := d.readPage(ctx, &d.state); err != nil {
		return probeCleanupFailure("list test files", err)
	}

	if !d.state.IsComplete || len(d.state.Data)+len(d.state.Markers) > 0 {
		return probeCleanupFailure("confirm removal of both test files", nil)
	}

	return nil
}
