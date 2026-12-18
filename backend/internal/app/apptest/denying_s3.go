package apptest

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

// StartDenyingS3 serves an S3 endpoint that denies every request. A denial is permanent, so an
// upload to it fails at once; an endpoint that cannot be reached is retried for minutes first.
func StartDenyingS3(t *testing.T) string {
	t.Helper()

	url, _ := startRefusalServer(t, "Storage unavailable")
	return url
}

func startRefusalServer(t *testing.T, message string) (string, *atomic.Bool) {
	t.Helper()

	var hasRefused atomic.Bool

	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		hasRefused.Store(true)
		response.Header().Set("Content-Type", "application/xml")
		response.WriteHeader(http.StatusForbidden)
		_ = xml.NewEncoder(response).Encode(s3Refusal{Code: "AccessDenied", Message: message})
	}))
	t.Cleanup(server.Close)

	return server.URL, &hasRefused
}

type s3Refusal struct {
	XMLName xml.Name `xml:"Error"`
	Code    string   `xml:"Code"`
	Message string   `xml:"Message"`
}

const (
	copyAccessKey = "AKIACOPYACCESSKEY"
	copySignature = "copySignatureValue"
)

func StartSignedRefusal(t *testing.T) string {
	t.Helper()
	url, hasRefused := startRefusalServer(t, "denied https://bucket.example.com/backup?X-Amz-Credential="+copyAccessKey+
		"%2F20261128%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Signature="+copySignature)
	t.Cleanup(func() { require.True(t, hasRefused.Load()) })
	return url
}
