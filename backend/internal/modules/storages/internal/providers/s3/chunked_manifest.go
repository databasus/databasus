package s3

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const (
	manifestSuffix  = ".parts"
	partSuffix      = ".part"
	partIndexDigits = 6
	manifestVersion = 1
)

// The encrypted stream has no end marker. Publishing the manifest last lets
// readers distinguish a missing chunk from EOF and verify checksums as they read.
type chunkedManifest struct {
	Version   int          `json:"version"`
	TotalSize int64        `json:"totalSize"`
	Parts     []objectSpan `json:"parts"`
}

// objectSpan is one stored object with the length and sha256 a read must verify it against. The
// manifest lists them for a chunked file; a file stored before chunking is described by a single
// span with no recorded checksum.
type objectSpan struct {
	Key    string `json:"key"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func partObjectKey(baseKey string, objectIndex int) string {
	return fmt.Sprintf("%s%s%0*d", baseKey, partSuffix, partIndexDigits, objectIndex)
}

func isPartObjectKey(baseKey, candidate string) bool {
	index, found := strings.CutPrefix(candidate, baseKey+partSuffix)
	if !found || len(index) != partIndexDigits {
		return false
	}

	for _, digit := range index {
		if digit < '0' || digit > '9' {
			return false
		}
	}

	return true
}

func manifestObjectKey(baseKey string) string {
	return baseKey + manifestSuffix
}

func (f *fileUpload) writeManifest(ctx context.Context, manifest chunkedManifest) error {
	body, err := json.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("failed to marshal chunk manifest: %w", err)
	}

	request := s3Request{name: "put_manifest", objectKey: manifestObjectKey(f.baseKey), contentType: "application/json"}
	if err = f.putObject(ctx, request, body); err != nil {
		return fmt.Errorf("failed to write chunk manifest: %w", err)
	}

	return nil
}

func (b *bucket) readManifest(
	ctx context.Context,
	client *s3.Client,
	baseKey string,
) (chunkedManifest, bool, error) {
	var manifest chunkedManifest

	manifestKey := manifestObjectKey(baseKey)

	object, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: &b.settings.Bucket, Key: &manifestKey})
	if err != nil {
		switch getStatusCode(err) {
		case http.StatusForbidden:
			return manifest, false, accessDeniedError{cause: err}
		case http.StatusNotFound:
			return manifest, false, nil
		}

		return manifest, false, fmt.Errorf("failed to read chunk manifest: %w", err)
	}
	defer func() { _ = object.Body.Close() }()

	body, err := io.ReadAll(object.Body)
	if err != nil {
		return manifest, false, fmt.Errorf("failed to read chunk manifest: %w", err)
	}

	if err := json.Unmarshal(body, &manifest); err != nil {
		return manifest, false, fmt.Errorf("failed to parse chunk manifest: %w", err)
	}

	return manifest, true, nil
}
