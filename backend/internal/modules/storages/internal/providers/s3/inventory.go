package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type inventoryEntry struct {
	Key       string `json:"key"`
	VersionID string `json:"versionid"`
	UploadID  string `json:"uploadid"`
}

func (entry *inventoryEntry) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	var identity struct {
		Key       xmlField
		VersionID xmlField `xml:"VersionId"`
		UploadID  xmlField `xml:"UploadId"`
	}
	if err := decoder.DecodeElement(&identity, &start); err != nil {
		return err
	}
	*entry = inventoryEntry{
		Key:       identity.Key.value,
		VersionID: identity.VersionID.value,
		UploadID:  identity.UploadID.value,
	}
	return nil
}

type inventoryPage struct {
	XMLName           xml.Name
	Prefix            xmlField
	IsTruncated       xmlField
	KeyMarker         xmlField
	VersionMarker     xmlField `xml:"VersionIdMarker"`
	UploadMarker      xmlField `xml:"UploadIdMarker"`
	ContinuationToken xmlField
	NextMarker        xmlField
	NextKeyMarker     xmlField
	NextVersion       xmlField         `xml:"NextVersionIdMarker"`
	NextUpload        xmlField         `xml:"NextUploadIdMarker"`
	NextToken         xmlField         `xml:"NextContinuationToken"`
	Versions          []inventoryEntry `xml:"Version"`
	Markers           []inventoryEntry `xml:"DeleteMarker"`
	Objects           []inventoryEntry `xml:"Contents"`
	Uploads           []inventoryEntry `xml:"Upload"`
}

type inventoryCursor struct {
	Key string `json:"key"`
	ID  string `json:"id"`
}

type bucketVersioning struct {
	XMLName xml.Name `xml:"VersioningConfiguration"`
	Status  xmlField
	Unknown []struct{} `xml:",any"`
	Text    string     `xml:",chardata"`
}

type versioningMode int

const (
	versioningUnknown versioningMode = iota
	inspectionRefused
	versioningDenied
	neverVersioned
	versionHistory
)

func (d *inventoryScan) isVerifiedR2() bool {
	return !d.bucket.settings.IsSkipTLSVerify && IsR2Endpoint(*d.client.Options().BaseEndpoint)
}

func (d *inventoryScan) inspectVersioning(ctx context.Context) versioningMode {
	if !d.isVerifiedR2() {
		return d.bucket.inspectVersioning(ctx, d.client)
	}

	options := d.client.Options()
	credentials, err := options.Credentials.Retrieve(ctx)
	if err != nil {
		return versioningUnknown
	}

	// R2 denies header authentication and rejects x-id before evaluating versioning.
	endpoint := strings.TrimSuffix(*options.BaseEndpoint, "/") + "/" + d.bucket.settings.Bucket
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?versioning=&X-Amz-Expires=60", nil)
	if err != nil {
		return versioningUnknown
	}

	signed, _, err := v4.NewSigner().
		PresignHTTP(ctx, credentials, request, "UNSIGNED-PAYLOAD", "s3", options.Region, d.bucket.provider.clock.Now())
	if err != nil {
		return versioningUnknown
	}

	request.URL, err = url.Parse(signed)
	if err != nil {
		return versioningUnknown
	}

	// Checks on either side of a delete can have identical signed URLs within one second.
	request.Header.Set("Cache-Control", "no-cache")
	response, err := options.HTTPClient.Do(request)
	if err != nil {
		return versioningUnknown
	}
	defer func() { _ = response.Body.Close() }()

	switch {
	case response.StatusCode == 400 && HasS3Error(response, "InvalidArgument"):
		return neverVersioned
	case response.StatusCode == http.StatusForbidden:
		return versioningDenied
	case isInspectionRefused(response.StatusCode):
		return inspectionRefused
	case response.StatusCode == 200:
		return versionHistory
	default:
		return versioningUnknown
	}
}

func (b *bucket) inspectVersioning(ctx context.Context, client *s3.Client) versioningMode {
	var config bucketVersioning
	request := inspectResponse(client.GetBucketVersioning, &s3.GetBucketVersioningInput{Bucket: &b.settings.Bucket})
	err := b.readInspection(ctx, request, &config)
	if err == nil {
		if config.Status.value == "Enabled" || config.Status.value == "Suspended" {
			return versionHistory
		}
		if !config.Status.isPresent && len(config.Unknown) == 0 && strings.TrimSpace(config.Text) == "" {
			return neverVersioned
		}
		return versioningUnknown
	}

	if errors.Is(err, errPermissionDenied) {
		return versioningDenied
	}

	if errors.Is(err, errInspectionRefused) {
		return inspectionRefused
	}
	if errors.Is(err, errGarageVersioningUnsupported) ||
		(errors.Is(err, errUnsupportedInspection) && b.isVerifiedNeonEndpoint(client)) {
		return neverVersioned
	}
	return versioningUnknown
}

func (b *bucket) isVerifiedNeonEndpoint(client *s3.Client) bool {
	endpoint, _ := url.Parse(*client.Options().BaseEndpoint)
	host := endpoint.Hostname()
	return endpoint.Scheme == "https" && !b.settings.IsSkipTLSVerify &&
		(endpoint.Path == "" || endpoint.Path == "/") &&
		strings.Contains(host, ".storage.") && strings.HasSuffix(host, ".neon.tech")
}

func (d *inventoryScan) readPage(ctx context.Context, state *deletionInventory) error {
	cursor := state.Cursor
	bucketName := &d.bucket.settings.Bucket
	root := "ListVersionsResult"
	var request responseInspection
	var keyMarker, uploadMarker, versionMarker, continuationToken string

	switch {
	case state.IsMultipart:
		root = "ListMultipartUploadsResult"
		keyMarker, uploadMarker = cursor.Key, cursor.ID
		request = inspectResponse(d.client.ListMultipartUploads, &s3.ListMultipartUploadsInput{
			Bucket:         bucketName,
			Prefix:         &d.base,
			KeyMarker:      optionalValue(keyMarker),
			UploadIdMarker: optionalValue(uploadMarker),
		})
	case state.IsUnversioned:
		root = "ListBucketResult"
		continuationToken = cursor.ID
		request = inspectResponse(d.client.ListObjectsV2, &s3.ListObjectsV2Input{
			Bucket: bucketName, Prefix: &d.base, ContinuationToken: optionalValue(continuationToken),
		})
	default:
		keyMarker, versionMarker = cursor.Key, cursor.ID
		request = inspectResponse(d.client.ListObjectVersions, &s3.ListObjectVersionsInput{
			Bucket:          bucketName,
			Prefix:          &d.base,
			KeyMarker:       optionalValue(keyMarker),
			VersionIdMarker: optionalValue(versionMarker),
		})
	}

	var page inventoryPage
	if err := d.bucket.readInspection(ctx, request, &page); err != nil {
		return err
	}

	// Neon can return bucket-wide uploads and continuation keys when it omits Prefix.
	isOmittedNeonPrefix := state.IsMultipart && !page.Prefix.isPresent && d.bucket.isVerifiedNeonEndpoint(d.client)
	if page.XMLName.Local != root || (page.Prefix.value != d.base && !isOmittedNeonPrefix) {
		return errors.New("unconfirmed S3 inventory")
	}

	if (page.KeyMarker.isPresent && page.KeyMarker.value != keyMarker) ||
		(page.UploadMarker.isPresent && page.UploadMarker.value != uploadMarker) ||
		(page.VersionMarker.isPresent && page.VersionMarker.value != versionMarker) ||
		(page.ContinuationToken.isPresent && page.ContinuationToken.value != continuationToken) {
		return errors.New("S3 listing returned a different cursor")
	}

	truncation := strings.TrimSpace(page.IsTruncated.value)
	if truncation != "true" && truncation != "false" {
		return errors.New("invalid S3 truncation flag")
	}
	isTruncated := truncation == "true"
	if page.NextMarker.value != "" ||
		(!isTruncated && (page.NextKeyMarker.value != "" || page.NextVersion.value != "" || page.NextUpload.value != "" || page.NextToken.value != "")) ||
		(root != "ListVersionsResult" && page.NextVersion.value != "") ||
		(root != "ListMultipartUploadsResult" && page.NextUpload.value != "") ||
		(root != "ListBucketResult" && page.NextToken.value != "") ||
		(root == "ListBucketResult" && page.NextKeyMarker.value != "") {
		return errors.New("contradictory S3 pagination")
	}
	next := inventoryCursor{Key: page.NextKeyMarker.value, ID: page.NextVersion.value}
	switch {
	case state.IsMultipart:
		next.ID = page.NextUpload.value
	case state.IsUnversioned:
		next.ID = page.NextToken.value
		next.Key = ""
	}

	isValidKey := func(key string) bool {
		return key != "" && (isOmittedNeonPrefix || strings.HasPrefix(key, d.base))
	}

	if isTruncated &&
		(next == cursor || next.ID == "" || (root != "ListBucketResult" && !isValidKey(next.Key))) {
		return errors.New("invalid S3 continuation")
	}

	for _, group := range []struct {
		entries []inventoryEntry
		target  *[]inventoryEntry
		kind    string
	}{
		{page.Versions, &state.Data, "ListVersionsResult"},
		{page.Markers, &state.Markers, "ListVersionsResult"},
		{page.Objects, &state.Data, "ListBucketResult"},
		{page.Uploads, &state.Uploads, "ListMultipartUploadsResult"},
	} {
		for _, entry := range group.entries {
			if group.kind != root || !isValidKey(entry.Key) ||
				(entry.VersionID != "") != (root == "ListVersionsResult") ||
				(entry.UploadID != "") != state.IsMultipart {
				return errors.New("invalid S3 inventory entry")
			}

			if d.isProbe || entry.Key == d.base || entry.Key == manifestObjectKey(d.base) ||
				isPartObjectKey(d.base, entry.Key) {
				*group.target = append(*group.target, entry)
			}
		}
	}

	if root == "ListVersionsResult" && len(page.Versions)+len(page.Markers) > 0 {
		state.RequiresVersions = true
	}
	state.Cursor = next
	if !isTruncated {
		state.Cursor = inventoryCursor{}
		state.IsComplete = d.isProbe || state.IsMultipart
		state.IsMultipart = true
	}
	return nil
}
