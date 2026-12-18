package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"net/url"
	"strings"

	"github.com/minio/minio-go/v7"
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
	neverVersioned
	versionHistory
)

func (b *bucket) inspectVersioning(ctx context.Context, client *minio.Client) versioningMode {
	var config bucketVersioning
	err := b.readInspection(ctx, client, s3Inspection{query: url.Values{"versioning": {""}}, output: &config})
	if err == nil {
		if config.Status.value == "Enabled" || config.Status.value == "Suspended" {
			return versionHistory
		}
		if !config.Status.isPresent && len(config.Unknown) == 0 && strings.TrimSpace(config.Text) == "" {
			return neverVersioned
		}
		return versioningUnknown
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

func (b *bucket) isVerifiedNeonEndpoint(client *minio.Client) bool {
	endpoint := client.EndpointURL()
	host := endpoint.Hostname()
	return endpoint.Scheme == "https" && !b.settings.IsSkipTLSVerify &&
		strings.Contains(host, ".storage.") && strings.HasSuffix(host, ".neon.tech")
}

func (d *inventoryScan) readPage(ctx context.Context, state *deletionInventory) error {
	cursor := state.Cursor
	query := url.Values{"prefix": {d.base}}
	root := "ListVersionsResult"
	switch {
	case state.IsMultipart:
		root = "ListMultipartUploadsResult"
		query.Set("uploads", "")
		if cursor.Key != "" {
			query.Set("key-marker", cursor.Key)
			query.Set("upload-id-marker", cursor.ID)
		}
	case state.IsUnversioned:
		root = "ListBucketResult"
		query.Set("list-type", "2")
		if cursor.ID != "" {
			query.Set("continuation-token", cursor.ID)
		}
	default:
		query.Set("versions", "")
		if cursor.Key != "" {
			query.Set("key-marker", cursor.Key)
			query.Set("version-id-marker", cursor.ID)
		}
	}

	var page inventoryPage
	if err := d.bucket.readInspection(ctx, d.client, s3Inspection{query: query, output: &page}); err != nil {
		return err
	}
	// Neon omits Prefix from multipart listings. Each upload key still has to match below.
	isOmittedNeonPrefix := state.IsMultipart && !page.Prefix.isPresent && d.bucket.isVerifiedNeonEndpoint(d.client)
	if page.XMLName.Local != root || (page.Prefix.value != d.base && !isOmittedNeonPrefix) {
		return errors.New("unconfirmed S3 inventory")
	}

	for parameter, marker := range map[string]xmlField{
		"key-marker":         page.KeyMarker,
		"version-id-marker":  page.VersionMarker,
		"upload-id-marker":   page.UploadMarker,
		"continuation-token": page.ContinuationToken,
	} {
		if marker.isPresent && marker.value != query.Get(parameter) {
			return errors.New("S3 listing returned a different cursor")
		}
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
	if isTruncated &&
		(next == cursor || next.ID == "" || (root != "ListBucketResult" && !strings.HasPrefix(next.Key, d.base))) {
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
			if group.kind != root || !strings.HasPrefix(entry.Key, d.base) ||
				(entry.VersionID != "") != (root == "ListVersionsResult") ||
				(entry.UploadID != "") != state.IsMultipart {
				return errors.New("invalid S3 inventory entry")
			}
			if entry.Key == d.base || entry.Key == manifestObjectKey(d.base) || isPartObjectKey(d.base, entry.Key) {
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
		state.IsComplete = state.IsMultipart
		state.IsMultipart = true
	}
	return nil
}
