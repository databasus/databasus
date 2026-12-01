package apptest

import (
	"context"
	"net/http"
)

// An explicit header stops Go's transport from decoding gzip itself, so the test sees the bytes on
// the wire.
func WithAcceptEncoding(encoding string) func(context.Context, *http.Request) error {
	return func(_ context.Context, request *http.Request) error {
		request.Header.Set("Accept-Encoding", encoding)
		return nil
	}
}
