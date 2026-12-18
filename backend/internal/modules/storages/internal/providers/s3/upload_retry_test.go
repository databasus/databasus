package s3

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	io_utils "databasus-backend/internal/lib/iox"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func TestSaveFileRetries(t *testing.T) {
	t.Parallel()

	const fileName = "retry"
	chunkedKeys := []string{fileName + ".part000001", fileName + ".part000002", fileName + ".parts"}
	isInitiation := func(request *http.Request) bool {
		return request.Method == http.MethodPost && request.URL.Query().Has("uploads")
	}

	for _, operation := range []struct {
		name      string
		refusal   providertest.RefusingProxySpec
		size      int
		successes int
		keys      []string
	}{
		{
			// Issue #903 requires a busy period longer than the SDK retry budget.
			name: "saves the file when a part is refused beyond the client retry budget",
			refusal: providertest.RefusingProxySpec{
				IsRefusable: isPartUpload, RefusalCount: minio.MaxRetry + 5, Status: http.StatusServiceUnavailable,
				ContentType: "application/xml", Body: s3ErrorBody("ServiceUnavailable"),
			},
			size: 12 << 20, successes: 3, keys: chunkedKeys,
		},
		{
			name:    "retries when the single object write is refused",
			refusal: uncheckedRefusal(isObjectWrite(fileName), 3),
			size:    1024, successes: 1, keys: []string{fileName},
		},
		{
			name:    "retries when multipart initiation is refused",
			refusal: uncheckedRefusal(isInitiation, 5),
			size:    12 << 20, successes: 2, keys: chunkedKeys,
		},
		{
			name:    "retries when the manifest write is refused",
			refusal: uncheckedRefusal(isObjectWrite(fileName+".parts"), 5),
			size:    12 << 20, successes: 1, keys: chunkedKeys,
		},
	} {
		t.Run(operation.name, func(t *testing.T) {
			t.Parallel()

			client, target := startMinioBucket(t, 2)
			refusedBucket, proxy := newRefusedBucket(t, target, operation.refusal)
			content := generateBytes(operation.size)

			refusedBucket.saveFile(t, fileName, content)

			assert.Equal(t, operation.refusal.RefusalCount+operation.successes, proxy.GetRefusableCount())
			assert.ElementsMatch(t, operation.keys, client.listObjectKeys(t, fileName))
			assert.Equal(t, content, target.readWholeFile(t, fileName))
		})
	}

	t.Run("returns an error after one request when a piece upload is denied", func(t *testing.T) {
		t.Parallel()

		rawClient, minioBucket := startMinioBucket(t, 2)
		refusedBucket, proxy := newRefusedBucket(t, minioBucket, providertest.RefusingProxySpec{
			IsRefusable:  isPartUpload,
			RefusalCount: 100,
			Status:       http.StatusForbidden,
			ContentType:  "application/xml",
			Body:         s3ErrorBody(s3ErrCodeAccessDenied),
		})

		err := refusedBucket.provider.SaveFile(
			t.Context(),
			refusedBucket.access(fileName),
			bytes.NewReader(generateBytes(12*1024*1024)),
		)

		require.Error(t, err)
		accessError, isAccessError := errors.AsType[minio.ErrorResponse](err)
		require.True(t, isAccessError)
		assert.Equal(t, s3ErrCodeAccessDenied, accessError.Code)
		assert.Equal(t, 1, proxy.GetRefusableCount())
		assert.Empty(t, rawClient.listObjectKeys(t, fileName))
	})

	t.Run("returns an error naming the piece and the attempts when refusals outlast the budget", func(t *testing.T) {
		t.Parallel()

		rawClient, minioBucket := startMinioBucket(t, 2)
		refusedBucket, proxy := newRefusedBucket(t, minioBucket, uncheckedRefusal(isPartUpload, 1000))
		refusedBucket.provider.uploadRetry.MaxAttemptsWithoutProgress = 3

		err := refusedBucket.provider.SaveFile(
			t.Context(),
			refusedBucket.access(fileName),
			bytes.NewReader(generateBytes(12*1024*1024)),
		)

		require.ErrorIs(t, err, io_utils.ErrRetryBudgetExhausted)
		assert.Contains(t, err.Error(), fmt.Sprintf("part 1 of %s.part000001 failed after 4 attempts", fileName))
		assert.Equal(t, 4, proxy.GetRefusableCount())
		assert.Empty(t, rawClient.listObjectKeys(t, fileName))
		assert.False(t, rawClient.hasIncompleteUpload(t, fileName+".part000001"))
	})

	t.Run("saves the file when every piece is refused and the refusals together exceed the budget", func(t *testing.T) {
		t.Parallel()

		rawClient, minioBucket := startMinioBucket(t, 2)
		var mutex sync.Mutex
		attempts := map[string]int{}
		refuseFirstFour := func(request *http.Request) bool {
			if !isPartUpload(request) {
				return false
			}

			key := request.URL.Path + "#" + request.URL.Query().Get("partNumber")
			mutex.Lock()
			defer mutex.Unlock()

			attempts[key]++
			return attempts[key] <= 4
		}

		refusedBucket, proxy := newRefusedBucket(t, minioBucket, uncheckedRefusal(refuseFirstFour, 1000))

		persistedBytes := generateBytes(12 * 1024 * 1024)

		refusedBucket.saveFile(t, fileName, persistedBytes)

		// Twelve refusals in total, more than one request may spend, spread four per piece.
		assert.Equal(t, 12, proxy.GetRefusableCount())
		assert.ElementsMatch(t, chunkedKeys, rawClient.listObjectKeys(t, fileName))
		assert.Equal(t, persistedBytes, minioBucket.readWholeFile(t, fileName))
	})

	t.Run("logs every repeat of a refused piece without the storage credentials", func(t *testing.T) {
		t.Parallel()

		_, minioBucket := startMinioBucket(t, 2)
		refusedBucket, _ := newRefusedBucket(t, minioBucket, uncheckedRefusal(isPartUpload, 2))

		var logOutput bytes.Buffer
		fileAccess := refusedBucket.access(fileName)
		fileAccess.Logger = slog.New(slog.NewJSONHandler(&logOutput, nil))

		require.NoError(
			t,
			refusedBucket.provider.SaveFile(t.Context(), fileAccess, bytes.NewReader(generateBytes(12*1024*1024))),
		)

		var warnings []map[string]any
		for line := range strings.Lines(logOutput.String()) {
			var record map[string]any
			require.NoError(t, json.Unmarshal([]byte(line), &record))

			if record["level"] == "WARN" {
				warnings = append(warnings, record)
			}
		}

		require.Len(t, warnings, 2)

		for index, warning := range warnings {
			assert.Equal(t, "storage request refused, retrying", warning["msg"])
			assert.Equal(t, "put_object_part", warning["request"])
			assert.Equal(t, fileName+".part000001", warning["object_key"])
			assert.InDelta(t, 1, warning["part_number"], 0)
			assert.InDelta(t, index+1, warning["attempt"], 0)
			assert.InDelta(t, 10, warning["max_attempts"], 0)
		}

		assert.NotContains(t, logOutput.String(), containers.MinioRootUser)
		assert.NotContains(t, logOutput.String(), containers.MinioRootPassword)
		assert.NotContains(t, logOutput.String(), "AWS4-HMAC-SHA256")
		assert.NotContains(t, logOutput.String(), "Signature=")
	})

	t.Run("returns without waiting out the delay when cancelled before a repeat", func(t *testing.T) {
		t.Parallel()

		rawClient, minioBucket := startMinioBucket(t, 2)
		refusedBucket, _ := newRefusedBucket(t, minioBucket, uncheckedRefusal(isPartUpload, 1000))
		refusedBucket.provider.uploadRetry.BaseDelay = time.Hour

		uploadCtx, cancel := context.WithCancel(t.Context())
		defer cancel()

		fileAccess := refusedBucket.access(fileName)
		fileAccess.Logger = slog.New(&cancelOnWarningHandler{cancel: cancel})

		uploadStart := time.Now()
		err := refusedBucket.provider.SaveFile(uploadCtx, fileAccess, bytes.NewReader(generateBytes(12*1024*1024)))

		require.ErrorIs(t, err, context.Canceled)
		assert.Less(t, time.Since(uploadStart), time.Minute)
		assert.Empty(t, rawClient.listObjectKeys(t, fileName))
	})
}

// newRefusedBucket reaches minioBucket through a proxy that answers the requests refusal matches,
// with retry delays shrunk so a test does not wait out the production backoff.
func newRefusedBucket(
	t *testing.T,
	minioBucket *testBucket,
	refusal providertest.RefusingProxySpec,
) (*testBucket, *providertest.RefusingProxy) {
	t.Helper()

	refusal.TargetURL = minioBucket.settings.Endpoint
	proxy := providertest.StartRefusingProxy(t, refusal)

	refusedBucket := newTestBucket(t, Settings{
		Bucket:   minioBucket.settings.Bucket,
		Region:   minioBucket.settings.Region,
		Endpoint: proxy.URL,
	})
	refusedBucket.provider.partLayout = minioBucket.provider.partLayout
	refusedBucket.provider.uploadRetry = io_utils.TransferRetryPolicySpec{
		MaxAttemptsWithoutProgress: 0,
		BaseDelay:                  time.Millisecond,
	}

	return refusedBucket, proxy
}

// uncheckedRefusal answers 507, a server error minio-go does not retry itself, so every refusal
// reaches the upload's own repeats at once and the test does not wait out the library's pauses.
func uncheckedRefusal(isRefusable func(r *http.Request) bool, refusalCount int) providertest.RefusingProxySpec {
	return providertest.RefusingProxySpec{
		TargetURL:    "",
		IsRefusable:  isRefusable,
		RefusalCount: refusalCount,
		Status:       http.StatusInsufficientStorage,
		ContentType:  "application/xml",
		Body:         s3ErrorBody("InsufficientStorage"),
	}
}

func s3ErrorBody(code string) string {
	return fmt.Sprintf(
		`<?xml version="1.0" encoding="UTF-8"?><Error><Code>%s</Code><Message>%s</Message></Error>`,
		code,
		code,
	)
}

func isPartUpload(r *http.Request) bool {
	return r.Method == http.MethodPut && r.URL.Query().Has("partNumber")
}

func isObjectWrite(fileName string) func(r *http.Request) bool {
	return func(r *http.Request) bool {
		return r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/"+fileName)
	}
}

// cancelOnWarningHandler cancels the upload as soon as it logs a refused request, which is the
// moment right before it waits to repeat it.
type cancelOnWarningHandler struct {
	cancel context.CancelFunc
}

func (h *cancelOnWarningHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h *cancelOnWarningHandler) Handle(_ context.Context, record slog.Record) error {
	if record.Level == slog.LevelWarn {
		h.cancel()
	}

	return nil
}

func (h *cancelOnWarningHandler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *cancelOnWarningHandler) WithGroup(string) slog.Handler { return h }
