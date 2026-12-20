package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// A hold can change without a new version ID. A later claim must check every
// version again, even if the previous claim stopped just before deletion.
func (d *inventoryScan) checkProtection(ctx context.Context) error {
	if d.state.IsUnversioned || len(d.state.Data) == 0 {
		return nil
	}

	var configuration struct {
		XMLName xml.Name `xml:"ObjectLockConfiguration"`
		Enabled xmlField `xml:"ObjectLockEnabled"`
	}
	configurationErr := d.bucket.readLockConfiguration(ctx, d.client, &configuration)
	if errors.Is(configurationErr, errNoObjectLock) {
		return nil
	}

	// An inconclusive bucket response requires direct evidence for both policies on every version.
	hasLock := configurationErr == nil && configuration.Enabled.value == "Enabled"
	canAcceptRestrictions := !d.hasRequestedLock && (hasLock || isRestrictedPolicyRead(configurationErr))

	for _, version := range d.state.Data {
		if err := d.checkVersion(ctx, version, canAcceptRestrictions); err != nil {
			return err
		}
	}

	return nil
}

func isRestrictedPolicyRead(err error) bool {
	return errors.Is(err, errRestrictedPolicy) || errors.Is(err, errUnsupportedInspection)
}

func (d *inventoryScan) checkVersion(ctx context.Context, entry inventoryEntry, canAcceptRestrictions bool) error {
	bucketName := &d.bucket.settings.Bucket

	// MinIO reports each unset policy separately, even when the other one is active.
	var hold struct {
		XMLName xml.Name `xml:"LegalHold"`
		Status  xmlField
	}

	holdRequest := inspectResponse(d.client.GetObjectLegalHold, &s3.GetObjectLegalHoldInput{
		Bucket: bucketName, Key: &entry.Key, VersionId: &entry.VersionID,
	})
	err := d.bucket.readInspection(ctx, holdRequest, &hold)
	if err != nil && !errors.Is(err, errUnsetPolicy) && (!canAcceptRestrictions || !isRestrictedPolicyRead(err)) {
		return err
	}

	if err == nil && hold.Status.value != "OFF" {
		return errors.New("S3 legal hold active or unknown")
	}

	until, err := d.bucket.getRetention(ctx, d.client, committedObject{key: entry.Key, version: entry.VersionID})
	if err != nil && (!canAcceptRestrictions || !isRestrictedPolicyRead(err)) {
		return err
	}

	if until.After(d.bucket.provider.clock.Now()) {
		return ErrActiveRetention
	}

	return nil
}

func (b *bucket) getRetention(ctx context.Context, client *s3.Client, object committedObject) (time.Time, error) {
	var retention struct {
		XMLName xml.Name   `xml:"Retention"`
		Unknown []struct{} `xml:",any"`
		Text    string     `xml:",chardata"`
		Mode    xmlField
		Until   xmlField `xml:"RetainUntilDate"`
	}

	request := inspectResponse(client.GetObjectRetention, &s3.GetObjectRetentionInput{
		Bucket: &b.settings.Bucket, Key: &object.key, VersionId: &object.version,
	})
	err := b.readInspection(ctx, request, &retention)
	if errors.Is(err, errUnsetPolicy) {
		return time.Time{}, nil
	}

	if err != nil {
		return time.Time{}, err
	}

	if object.minimum.IsZero() {
		if len(retention.Unknown) > 0 || strings.TrimSpace(retention.Text) != "" {
			return time.Time{}, errors.New("invalid S3 retention policy")
		}

		if !retention.Mode.isPresent && !retention.Until.isPresent {
			return time.Time{}, nil
		}
	}

	until, err := time.Parse(time.RFC3339, retention.Until.value)
	if err != nil ||
		(retention.Mode.value != "COMPLIANCE" && (!object.minimum.IsZero() || retention.Mode.value != "GOVERNANCE")) {
		return time.Time{}, errors.New("invalid S3 retention policy")
	}

	return until, nil
}
