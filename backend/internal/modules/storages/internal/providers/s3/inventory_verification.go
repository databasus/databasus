package s3

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

type pageCheck struct {
	Start       inventoryCursor `json:"start_cursor"`
	IsMultipart bool            `json:"is_multipart"`
	Digest      string          `json:"digest"`
}

func (state *deletionInventory) beginRecheck() {
	state.IsRechecking = true
	state.restartListing()
}

func (state *deletionInventory) restartListing() {
	state.Cursor = inventoryCursor{}
	state.IsMultipart = false
	state.IsComplete = false
	state.VerifiedData = 0
	state.VerifiedMarkers = 0
	state.VerifiedUploads = 0
	state.IsFinalRecheck = false
	state.PendingPages = nil
}

// A continuation can remain valid when an earlier page changes between claims.
func (d *inventoryScan) recheckInventory(ctx context.Context) error {
	state := &d.state
	// A resumed comparison can stop again before the earlier pages are verified.
	// Keep every version page until all pending multipart checks have finished.
	hasPriorPages := len(state.PendingPages) > 0
	shouldRecheck := !state.IsFinalRecheck && (state.IsMultipart || state.Cursor != (inventoryCursor{}))
	for !state.IsComplete {
		next := deletionInventory{
			IsUnversioned: state.IsUnversioned,
			Cursor:        state.Cursor,
			IsMultipart:   state.IsMultipart,
		}

		if err := d.listPage(ctx, &next); err != nil {
			return err
		}

		if !state.acceptPage(next) {
			return errors.Join(errors.New("S3 inventory changed"), d.reset(ctx))
		}

		if state.IsFinalRecheck {
			digest, err := pageDigest(next)
			if err != nil {
				return err
			}

			state.PendingPages = append(
				state.PendingPages,
				pageCheck{Start: state.Cursor, IsMultipart: state.IsMultipart, Digest: digest},
			)
		}

		state.Cursor = next.Cursor
		state.IsMultipart = next.IsMultipart
		state.IsComplete = next.IsComplete
		if state.IsComplete && shouldRecheck {
			state.restartListing()
			state.IsFinalRecheck = true
			shouldRecheck = false
		} else if state.IsComplete && !hasPriorPages {
			state.PendingPages = nil
		}

		if err := d.save(ctx); err != nil {
			return err
		}
	}

	return d.verifyEarlierPages(ctx)
}

func (state *deletionInventory) acceptPage(next deletionInventory) bool {
	state.RequiresVersions = state.RequiresVersions || next.RequiresVersions
	if !hasPagePrefix(state.Data[state.VerifiedData:], next.Data) ||
		!hasPagePrefix(state.Markers[state.VerifiedMarkers:], next.Markers) ||
		!hasPagePrefix(state.Uploads[state.VerifiedUploads:], next.Uploads) {
		return false
	}

	state.VerifiedData += len(next.Data)
	state.VerifiedMarkers += len(next.Markers)
	state.VerifiedUploads += len(next.Uploads)
	hasFinishedVersions := !state.IsMultipart && next.IsMultipart
	hasFinishedUploads := next.IsComplete
	if (hasFinishedVersions && (state.VerifiedData != len(state.Data) || state.VerifiedMarkers != len(state.Markers))) ||
		(hasFinishedUploads && state.VerifiedUploads != len(state.Uploads)) {
		return false
	}

	return true
}

func pageDigest(page deletionInventory) (string, error) {
	encoded, err := json.Marshal(page)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", sha256.Sum256(encoded)), nil
}

// Pages arrive in version-then-upload order. Reading them back from the end
// ensures that a multipart interruption cannot leave the version list stale.
func (d *inventoryScan) verifyEarlierPages(ctx context.Context) error {
	state := &d.state
	for len(state.PendingPages) > 0 {
		index := len(state.PendingPages) - 1
		check := state.PendingPages[index]
		page := deletionInventory{
			IsUnversioned: state.IsUnversioned,
			Cursor:        check.Start,
			IsMultipart:   check.IsMultipart,
		}

		if err := d.listPage(ctx, &page); err != nil {
			return err
		}

		state.RequiresVersions = state.RequiresVersions || page.RequiresVersions
		digest, err := pageDigest(page)
		if err != nil {
			return err
		}

		if digest != check.Digest {
			return errors.Join(errors.New("S3 inventory changed"), d.reset(ctx))
		}

		state.PendingPages = state.PendingPages[:index]
		if err := d.save(ctx); err != nil {
			return err
		}
	}

	return nil
}

func hasPagePrefix(remaining, page []inventoryEntry) bool {
	return len(remaining) >= len(page) && slices.Equal(remaining[:len(page)], page)
}
