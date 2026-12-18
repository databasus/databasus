package s3

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscoverRegion(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name    string
		hint    string
		canSign bool
	}{
		{"stops discovery when the region hint is missing", "", false},
		{"rejects a malformed region before another request", "<Region>../other</Region>", false},
		{"caches the confirmed region for one bucket after a signing mismatch", "<Region>garage</Region>", true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			var lookups, reads atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				isRegional := hasSigningRegion(r, "garage")
				if r.URL.Query().Has("location") {
					lookups.Add(1)
					if !isRegional {
						writeXMLResponse(
							w,
							400,
							"<Error><Code>AuthorizationHeaderMalformed</Code>"+scenario.hint+"</Error>",
						)
						return
					}

					writeXMLResponse(w, 200, "<LocationConstraint>garage</LocationConstraint>")
					return
				}

				assert.True(t, isRegional)
				reads.Add(1)
				writeXMLResponse(w, 403, "<Error><Code>AccessDenied</Code></Error>")
			}))
			t.Cleanup(server.Close)

			target := newStubBucket(t, server)
			target.settings.Region = ""

			for range 2 {
				_, err := target.provider.OpenFile(t.Context(), target.access("backup"))
				require.Error(t, err)
			}

			require.EqualValues(t, 2, lookups.Load())
			if !scenario.canSign {
				require.Zero(t, reads.Load())
				return
			}

			require.EqualValues(t, 2, reads.Load())

			target.settings.Bucket = "another-bucket"

			_, err := target.provider.OpenFile(t.Context(), target.access("backup"))
			require.Error(t, err)
			require.EqualValues(t, 4, lookups.Load())

			var otherLookups, otherReads atomic.Int32
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has("location") {
					otherLookups.Add(1)
					writeXMLResponse(w, 200, "<LocationConstraint>eu-west-1</LocationConstraint>")
					return
				}

				otherReads.Add(1)
				assert.True(t, hasSigningRegion(r, "eu-west-1"))
				writeXMLResponse(w, 403, "<Error><Code>AccessDenied</Code></Error>")
			}))
			t.Cleanup(other.Close)
			target.settings.Endpoint = other.URL

			_, err = target.provider.OpenFile(t.Context(), target.access("backup"))

			require.Error(t, err)
			require.EqualValues(t, 1, otherLookups.Load())
			require.EqualValues(t, 1, otherReads.Load())
		})
	}

	for _, scenario := range []struct {
		name, body, header, region string
	}{
		{"uses the region header when location access is denied", "<Error><Code>AccessDenied</Code></Error>", "garage", "garage"},
		{"uses the region header with an empty forbidden response", "", "garage", "garage"},
		{"uses the default region without a forbidden response body or hint", "", "", "us-east-1"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			var lookups, reads atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has("location") {
					lookups.Add(1)
					w.Header().Set("X-Amz-Bucket-Region", scenario.header)
					w.WriteHeader(403)
					_, _ = io.WriteString(w, scenario.body)
					return
				}

				reads.Add(1)
				assert.True(t, hasSigningRegion(r, scenario.region))
				_, _ = io.WriteString(w, `{"version":1,"totalSize":0,"parts":[]}`)
			}))
			t.Cleanup(server.Close)
			target := newStubBucket(t, server)
			target.settings.Region = ""

			for range 2 {
				reader, err := target.provider.OpenFile(t.Context(), target.access("backup"))

				require.NoError(t, err)
				require.NoError(t, reader.Close())
			}

			require.EqualValues(t, 2, lookups.Load())
			require.EqualValues(t, 2, reads.Load())
		})
	}

	t.Run("names the missing bucket when discovery fails", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.True(t, r.URL.Query().Has("location"))
			writeXMLResponse(w, 404, "<Error><Code>NoSuchBucket</Code></Error>")
		}))
		t.Cleanup(server.Close)
		target := newStubBucket(t, server)
		target.settings.Region = ""

		err := target.provider.TestConnection(t.Context(), target.location())

		require.ErrorContains(t, err, "bucket 'test-bucket' does not exist")
	})

	t.Run("closes the response before consuming an oversized location", func(t *testing.T) {
		t.Parallel()

		body := &locationBody{Reader: strings.NewReader("<LocationConstraint>" + strings.Repeat("x", 128<<10))}
		client := newStubbedClient(t, &stubS3Transport{
			bodyForAttempt: func(int, []byte, *http.Request) io.ReadCloser { return body },
		})

		_, err := getBucketLocation(t.Context(), client, testBucketName)

		require.Error(t, err)
		require.True(t, body.isClosed)
		require.Positive(t, body.Len())
	})

	t.Run("cancels a pending lookup when the caller stops", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			cancel()
			<-r.Context().Done()
		}))
		t.Cleanup(server.Close)
		target := newStubBucket(t, server)
		target.settings.Region = ""

		_, err := target.provider.OpenFile(ctx, target.access("backup"))

		require.ErrorIs(t, err, context.Canceled)
	})
}

type locationBody struct {
	*strings.Reader
	isClosed bool
}

func (b *locationBody) Close() error {
	b.isClosed = true
	return nil
}

func hasSigningRegion(r *http.Request, region string) bool {
	return strings.Contains(r.Header.Get("Authorization"), "/"+region+"/s3/")
}
