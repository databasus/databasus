package apptest

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// TruncatingS3 is an S3 endpoint in front of a real one that can cut an object read in the middle
// of its body. After the cut it denies every request, so a reader that resumes with a range request
// or opens the file again finds the storage down instead of finishing the read.
type TruncatingS3 struct {
	URL string

	mutex         sync.Mutex
	isArmed       bool
	isDenying     bool
	hasCut        bool
	truncateAfter int64
}

func (s *TruncatingS3) HasCut() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.hasCut
}

// TruncateNextRead cuts the body of the next successful object read after the given number of
// bytes. Smaller bodies, such as error answers and manifests that fit under the limit, pass whole.
func (s *TruncatingS3) TruncateNextRead(afterBytes int64) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.isArmed = true
	s.truncateAfter = afterBytes
}

func (s *TruncatingS3) Recover() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.isArmed = false
	s.isDenying = false
}

func (s *TruncatingS3) DenyRequests() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.isDenying = true
}

func StartTruncatingS3(t *testing.T, upstreamURL string) *TruncatingS3 {
	t.Helper()

	upstream, err := url.Parse(upstreamURL)
	require.NoError(t, err)

	proxy := httputil.NewSingleHostReverseProxy(upstream)
	truncating := &TruncatingS3{}

	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		isDenying, truncateAfter := truncating.takeRequestMode(request)
		if isDenying {
			writeAccessDenied(response)
			return
		}

		if truncateAfter == 0 {
			proxy.ServeHTTP(response, request)
			return
		}

		proxy.ServeHTTP(&truncatingResponseWriter{
			ResponseWriter: response,
			limit:          truncateAfter,
			onCut:          truncating.denyAfterCut,
		}, request)
		truncating.rearmIfUncut()
	}))
	t.Cleanup(server.Close)
	truncating.URL = server.URL

	return truncating
}

// RouteThroughTruncatingS3 points the storage at a truncating endpoint in front of its bucket, and
// returns once every write that started before goes through it or has settled. Every request passes
// whole until the test asks for a cut.
func (namespace StorageNamespace) RouteThroughTruncatingS3(t *testing.T, owner Session) *TruncatingS3 {
	t.Helper()

	truncating := StartTruncatingS3(t, namespace.Client.EndpointURL().String())
	namespace.switchEndpoint(t, owner, truncating.URL, nil)

	return truncating
}

// takeRequestMode hands the armed cut to one object read at a time; a read that ends under the limit
// gives it back through rearmIfUncut.
func (s *TruncatingS3) takeRequestMode(request *http.Request) (isDenying bool, truncateAfter int64) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.isDenying {
		return true, 0
	}

	if !s.isArmed || !isObjectRead(request) {
		return false, 0
	}

	s.isArmed = false

	return false, s.truncateAfter
}

func (s *TruncatingS3) denyAfterCut() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.isDenying = true
	s.hasCut = true
}

func (s *TruncatingS3) rearmIfUncut() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.isDenying {
		s.isArmed = true
	}
}

func isObjectRead(request *http.Request) bool {
	if request.Method != http.MethodGet {
		return false
	}

	isBucketRequest := !strings.Contains(strings.Trim(request.URL.Path, "/"), "/")

	return !isBucketRequest && !request.URL.Query().Has("location")
}

func writeAccessDenied(response http.ResponseWriter) {
	response.Header().Set("Content-Type", "application/xml")
	response.WriteHeader(http.StatusForbidden)
	_, _ = response.Write([]byte(`<Error><Code>AccessDenied</Code><Message>Storage unavailable</Message></Error>`))
}

// truncatingResponseWriter passes a successful body up to its limit, then aborts the connection. The
// upstream Content-Length stays in the headers, so the client sees a body that ended early.
type truncatingResponseWriter struct {
	http.ResponseWriter

	limit       int64
	written     int64
	isCuttable  bool
	onCut       func()
	isHeaderSet bool
}

func (w *truncatingResponseWriter) WriteHeader(statusCode int) {
	w.isHeaderSet = true
	w.isCuttable = statusCode == http.StatusOK || statusCode == http.StatusPartialContent
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *truncatingResponseWriter) Write(body []byte) (int, error) {
	if !w.isHeaderSet {
		w.WriteHeader(http.StatusOK)
	}

	if !w.isCuttable || w.written+int64(len(body)) <= w.limit {
		written, err := w.ResponseWriter.Write(body)
		w.written += int64(written)

		return written, err
	}

	_, _ = w.ResponseWriter.Write(body[:w.limit-w.written])
	if flusher, isFlusher := w.ResponseWriter.(http.Flusher); isFlusher {
		flusher.Flush()
	}

	w.onCut()

	// The server closes the connection without completing the body, which is what a storage that
	// fails in the middle of a transfer looks like to its client.
	panic(http.ErrAbortHandler)
}

func (w *truncatingResponseWriter) Flush() {
	if flusher, isFlusher := w.ResponseWriter.(http.Flusher); isFlusher {
		flusher.Flush()
	}
}
