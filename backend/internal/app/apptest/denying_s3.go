package apptest

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"testing"
)

// StartDenyingS3 serves an S3 endpoint that denies every request. A denial is permanent, so an
// upload to it fails at once; an endpoint that cannot be reached is retried for minutes first.
func StartDenyingS3(t *testing.T) string {
	t.Helper()

	return StartRefusingS3(t, "Storage unavailable")
}

// StartRefusingS3 serves an S3 endpoint that denies every request with the message, which becomes
// the text of the provider's error, so a test can put a secret into it.
func StartRefusingS3(t *testing.T, message string) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "application/xml")
		response.WriteHeader(http.StatusForbidden)
		_ = xml.NewEncoder(response).Encode(s3Refusal{Code: "AccessDenied", Message: message})
	}))
	t.Cleanup(server.Close)

	return server.URL
}

type s3Refusal struct {
	XMLName xml.Name `xml:"Error"`
	Code    string   `xml:"Code"`
	Message string   `xml:"Message"`
}
