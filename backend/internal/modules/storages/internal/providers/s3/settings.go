// Package s3 stores files in a bucket of S3 or an S3-compatible server, splitting a large file into
// several objects described by a manifest.
package s3

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages/internal/providers"
)

type Settings struct {
	ObjectLockDays *int
	Bucket         string
	// Region is empty when the client looks the region of the bucket up.
	Region string
	// AccessKey is a secret.
	AccessKey string
	// SecretKey is a secret.
	SecretKey string
	// Endpoint is empty for AWS, and may carry an http:// or https:// scheme.
	Endpoint string
	// Prefix is fixed once the storage exists, because every stored object is named under it.
	Prefix               string
	IsVirtualHostedStyle bool
	IsSkipTLSVerify      bool
	StorageClass         string
}

func (Settings) GetType() providers.Type {
	return providers.TypeS3
}

func (s Settings) GetProbeRevision(id uuid.UUID) string {
	s.AccessKey, s.SecretKey = "", ""
	encoded, _ := json.Marshal(s)
	return fmt.Sprintf("%x", sha256.Sum256(append(id[:], encoded...)))
}
