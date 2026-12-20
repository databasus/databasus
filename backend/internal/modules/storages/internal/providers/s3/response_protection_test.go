package s3

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

const signedRefusal = "<Error><Code>EchoedAccessKey</Code><Message>EchoedSecret https://signed.example/backup?X-Amz-Signature=EchoedSignature</Message></Error>"

var sensitiveText = regexp.MustCompile(`Echoed|signed\.example|HeaderSecret|GatewaySecret123`)

func TestSaveFileResponseSafety(t *testing.T) {
	t.Parallel()

	destination := httptest.NewServer(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("S3 redirect followed") }),
	)
	t.Cleanup(destination.Close)

	for _, scenario := range []struct {
		name, content, location, body string
		status                        int
	}{
		{"denied by a gateway", "test", "", "<Error><Code>AccessDenied</Code><Message>Access denied for API key GatewaySecret123</Message></Error>", 403},
		{"denied", "test", "", signedRefusal, 403},
		{"redirected", "test", destination.URL, signedRefusal, 302},
		{"redirected to an invalid URL", "test", "https://signed.example/%zz?X-Amz-Signature=EchoedSignature", signedRefusal, 302},
		{"refused at completion", "multipart", "", signedRefusal, 200},
	} {
		t.Run("reports a safe failure when the upload is "+scenario.name, func(t *testing.T) {
			t.Parallel()

			var isRefused atomic.Bool
			remote := &providertest.S3Bucket{}
			remote.Respond = func(w http.ResponseWriter, r *http.Request) bool {
				if scenario.status == 200 && (r.Method != "POST" || !r.URL.Query().Has("uploadId")) {
					return false
				}

				isRefused.Store(true)
				w.Header().Set("X-Amz-Request-Id", "HeaderSecret")

				if scenario.location != "" {
					w.Header().Set("Location", scenario.location)
				}

				writeXMLResponse(w, scenario.status, scenario.body)
				return true
			}

			target := newStubBucket(t, remote.Start(t))
			target.provider.uploadRetry.MaxAttemptsWithoutProgress = 1
			target.provider.partLayout.innerPartSize = 4

			var logs bytes.Buffer
			access := target.access("backup")
			access.Logger = slog.New(slog.NewJSONHandler(&logs, nil))

			err := target.provider.SaveFile(t.Context(), access, strings.NewReader(scenario.content))

			require.True(t, isRefused.Load())
			require.Error(t, err)
			require.Positive(t, logs.Len())
			require.False(t, sensitiveText.MatchString(err.Error()))
			require.False(t, sensitiveText.MatchString(logs.String()))
		})
	}
}
