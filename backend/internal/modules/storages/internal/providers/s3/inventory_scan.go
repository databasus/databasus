package s3

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"databasus-backend/internal/modules/storages/internal/providers"
)

type inventoryScan struct {
	hasRequestedLock bool
	isProbe          bool
	hasResumed       bool
	bucket           *bucket
	client           *s3.Client
	base             string
	checkpoint       providers.CleanupCheckpoint
	state            deletionInventory
}

func (p *Provider) CheckDeletion(ctx context.Context, access providers.FileAccess) error {
	ctx, cancel := context.WithTimeout(ctx, s3DeleteTimeout)
	defer cancel()

	target, err := p.newBucket(access.Settings)
	if err != nil {
		return err
	}

	scan, err := target.newInventoryScan(ctx, access)
	if err != nil {
		return err
	}

	if err = scan.discover(ctx); err != nil {
		return err
	}

	if scan.state.IsUnversioned {
		return scan.confirmOrdinaryMode(ctx)
	}

	return scan.checkProtection(ctx)
}

func (b *bucket) newInventoryScan(ctx context.Context, access providers.FileAccess) (*inventoryScan, error) {
	params, err := b.getClientParams()
	if err != nil {
		return nil, err
	}

	scan := inventoryScan{
		hasRequestedLock: access.HasRequestedLock,
		bucket:           b,
		base:             b.buildObjectKey(access.FileName),
		checkpoint:       access.Checkpoint,
	}

	if err = scan.loadCheckpoint(ctx, params.endpoint.String()); err != nil {
		return nil, err
	}

	// Only the worker can retry an ambiguous key-only deletion after checking for hidden versions.
	scan.client, err = b.resolveClient(ctx, params, 1)
	if err != nil {
		return nil, err
	}

	if access.HasRequestedLock && scan.isVerifiedR2() {
		scan.state.RequiresVersions = true
	}

	if err = scan.resume(ctx); err != nil {
		return nil, err
	}

	return &scan, nil
}

func (d *inventoryScan) confirmOrdinaryMode(ctx context.Context) error {
	switch d.inspectVersioning(ctx) {
	case neverVersioned:
		return nil
	case versionHistory:
		return errors.Join(errors.New("S3 versioning changed"), d.requireVersions(ctx))
	case versioningDenied:
		return errPermissionDenied
	case versioningUnknown, inspectionRefused:
		return errInspectionUnavailable
	}

	return errInspectionUnavailable
}

func (d *inventoryScan) discover(ctx context.Context) error {
	if d.state.IsRechecking {
		return d.recheckInventory(ctx)
	}

	for !d.state.IsComplete {
		if err := d.listPage(ctx, &d.state); err != nil {
			return err
		}

		if err := d.save(ctx); err != nil {
			return err
		}
	}

	if !d.hasResumed {
		return nil
	}

	d.state.beginRecheck()
	if err := d.save(ctx); err != nil {
		return err
	}

	return d.recheckInventory(ctx)
}

func (d *inventoryScan) listPage(ctx context.Context, state *deletionInventory) error {
	err := d.readPage(ctx, state)
	if err == nil {
		return nil
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	if errors.Is(err, errInspectionUnavailable) {
		return err
	}

	return errors.Join(err, d.reset(ctx))
}
