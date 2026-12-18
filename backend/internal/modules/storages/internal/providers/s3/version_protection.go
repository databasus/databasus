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
	if d.state.IsUnversioned || len(d.state.Data) == 0 || d.hasNoObjectLock(ctx) {
		return nil
	}

	for _, version := range d.state.Data {
		if err := d.checkVersion(ctx, version); err != nil {
			return err
		}
	}

	return nil
}

func (d *inventoryScan) hasNoObjectLock(ctx context.Context) bool {
	err := d.bucket.readLockConfiguration(ctx, d.client, &struct{}{})
	return errors.Is(err, errNoObjectLock)
}

func (d *inventoryScan) checkVersion(ctx context.Context, entry inventoryEntry) error {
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
	if err != nil && !errors.Is(err, errUnsetPolicy) {
		return err
	}

	if err == nil && hold.Status.value != "OFF" {
		return errors.New("S3 legal hold active or unknown")
	}

	var retention struct {
		XMLName xml.Name   `xml:"Retention"`
		Unknown []struct{} `xml:",any"`
		Text    string     `xml:",chardata"`
		Mode    xmlField
		Until   xmlField `xml:"RetainUntilDate"`
	}

	retentionRequest := inspectResponse(d.client.GetObjectRetention, &s3.GetObjectRetentionInput{
		Bucket: bucketName, Key: &entry.Key, VersionId: &entry.VersionID,
	})
	err = d.bucket.readInspection(ctx, retentionRequest, &retention)
	if errors.Is(err, errUnsetPolicy) {
		return nil
	}

	if err != nil {
		return err
	}

	if len(retention.Unknown) > 0 || strings.TrimSpace(retention.Text) != "" {
		return errors.New("invalid S3 retention policy")
	}

	if !retention.Mode.isPresent && !retention.Until.isPresent {
		return nil
	}
	until, err := time.Parse(time.RFC3339, retention.Until.value)
	if err != nil || (retention.Mode.value != "COMPLIANCE" && retention.Mode.value != "GOVERNANCE") ||
		until.After(d.bucket.provider.clock.Now()) {
		return errors.New("S3 retention active or unknown")
	}

	return nil
}
