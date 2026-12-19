package s3

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/modules/storages/internal/providers"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

const retentionRule = "<Rule><DefaultRetention><Mode>COMPLIANCE</Mode><Days>90</Days></DefaultRetention></Rule>"

func TestSaveFileCompliance(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"normal", "dial refusal", "dial timeout", "response timeout", "governance", "lost response", "missing version", "null version", "denied lookup", "ignored headers", "unset retention", "short deadline", "new default", "safe refusal", "short retry", "ordinary"} {
		t.Run("checks the committed version with "+scenario, func(t *testing.T) {
			t.Parallel()
			var puts, checks, reads atomic.Int32
			bucket := &providertest.S3Bucket{HasObjectLock: true}
			target := newStubBucket(t, bucket.Start(t))
			bucket.Respond = func(w http.ResponseWriter, r *http.Request) bool {
				if scenario != "unset retention" || !r.URL.Query().Has("retention") {
					return false
				}

				reads.Add(1)
				assert.Equal(t, "written", r.URL.Query().Get("versionId"))

				writeXMLResponse(w, 404, unsetPolicyError)
				return true
			}
			bucket.Before = func(r *http.Request) int {
				query := r.URL.Query()
				switch {
				case query.Has("object-lock"):
					if checks.Add(1) > 1 && scenario == "new default" {
						bucket.DefaultRule = retentionRule
					}
				case r.Method == "PUT":
					if puts.Add(1) == 1 && scenario == "response timeout" {
						_, _ = io.Copy(io.Discard, r.Body)
						<-r.Context().Done()
						return 408
					}

					if scenario == "ordinary" {
						assert.Empty(t, r.Header.Get("X-Amz-Object-Lock-Mode"))
						assert.Empty(t, r.Header.Get("X-Amz-Object-Lock-Retain-Until-Date"))
					} else {
						assert.Equal(t, "COMPLIANCE", r.Header.Get("X-Amz-Object-Lock-Mode"))
						assert.Equal(t, "2030-01-31T12:00:01Z", r.Header.Get("X-Amz-Object-Lock-Retain-Until-Date"))
					}
				case query.Has("retention"):
					reads.Add(1)
					assert.Equal(t, "written", query.Get("versionId"))
					if scenario == "denied lookup" {
						return 403
					}
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
				}
				return 0
			}
			bucket.Commit = func(w http.ResponseWriter, _ string) {
				if puts.Load() == 1 &&
					(scenario == "safe refusal" || scenario == "short retry" || scenario == "new default") {
					writeXMLResponse(w, 429, "<Error><Code>SlowDown</Code></Error>")
					return
				}
				switch scenario {
				case "lost response":
					panic(http.ErrAbortHandler)
				case "null version":
					w.Header().Set("X-Amz-Version-Id", "null")
					return
				case "missing version":
					return
				case "governance":
					bucket.PolicyOverride = map[string]string{
						"retention": "<Mode>GOVERNANCE</Mode><RetainUntilDate>2099-01-01T00:00:00Z</RetainUntilDate>",
					}
				case "short deadline", "short retry":
					bucket.Retention["written"] = time.Date(2030, 1, 31, 12, 0, 0, 0, time.UTC)
				case "ignored headers":
				default:
					bucket.Retention["written"] = time.Date(2030, 1, 31, 12, 0, 1, 0, time.UTC)
				}
				w.Header().Set("X-Amz-Version-Id", "written")
			}

			switch scenario {
			case "dial refusal":
				refuseSecondDial(target, syscall.ECONNREFUSED)
			case "dial timeout":
				refuseSecondDial(target, context.DeadlineExceeded)
			case "response timeout":
				target.provider.transports.verifying.ResponseHeaderTimeout = time.Second
			}

			target.provider.clock = clock.NewManual(time.Date(2030, 1, 1, 12, 0, 0, 500000000, time.UTC))
			if scenario != "ordinary" {
				target.settings.ObjectLockDays = new(30)
			}
			payload := "data"
			if scenario == "normal" || scenario == "ordinary" {
				payload = strings.Repeat("x", defaultInnerPartSize)
			}
			err := target.provider.SaveFile(t.Context(), target.access("wal"), strings.NewReader(payload))

			switch scenario {
			case "dial refusal", "normal", "safe refusal", "dial timeout", "ordinary":
				require.NoError(t, err)
			case "unset retention":
				require.ErrorIs(t, err, providers.ErrObjectLock)
			default:
				require.Error(t, err)
			}

			switch scenario {
			case "response timeout", "lost response", "null version", "missing version", "new default", "ordinary":
				require.Zero(t, reads.Load())
			default:
				require.EqualValues(t, 1, reads.Load())
			}
			if scenario == "safe refusal" || scenario == "short retry" {
				require.EqualValues(t, 2, puts.Load())
			} else {
				require.EqualValues(t, 1, puts.Load())
			}
			switch scenario {
			case "ordinary":
				require.Zero(t, checks.Load())
				require.Zero(t, reads.Load())
			case "new default", "dial refusal", "dial timeout":
				require.EqualValues(t, 2, checks.Load())
			default:
				require.Equal(t, puts.Load(), checks.Load())
			}
		})
	}
}

func refuseSecondDial(target *testBucket, cause error) {
	transport := target.provider.transports.get(target.settings.IsSkipTLSVerify)
	transport.DisableKeepAlives = true
	var dials atomic.Int32
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if dials.Add(1) == 2 {
			return nil, &net.OpError{Op: "dial", Err: cause}
		}
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}
}

func TestTestConnectionCompliance(t *testing.T) {
	t.Parallel()
	t.Run("keeps a failed dial after configuration inspection as a connection error", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.True(t, r.URL.Query().Has("object-lock"))
			writeXMLResponse(
				w,
				200,
				"<ObjectLockConfiguration><ObjectLockEnabled>Enabled</ObjectLockEnabled></ObjectLockConfiguration>",
			)
		}))
		t.Cleanup(server.Close)
		target := newStubBucket(t, server)
		target.settings.ObjectLockDays = new(30)
		refuseSecondDial(target, syscall.ECONNREFUSED)
		err := target.provider.TestConnection(t.Context(), target.location())
		require.ErrorIs(t, err, syscall.ECONNREFUSED)
		require.NotErrorIs(t, err, providers.ErrObjectLock)
	})
	for _, rule := range []string{"COMPLIANCE:7", "COMPLIANCE:30", "COMPLIANCE:90", "GOVERNANCE:90", "years", "disabled", "denied", "ambiguous"} {
		t.Run("rejects protection before writing with "+rule, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.True(t, r.URL.Query().Has("object-lock"))
				assert.Equal(t, "GET", r.Method)
				mode, days, _ := strings.Cut(rule, ":")
				policy := "<Rule><DefaultRetention><Mode>" + mode + "</Mode><Days>" + days + "</Days></DefaultRetention></Rule>"
				switch rule {
				case "years":
					policy = "<Rule><DefaultRetention><Mode>COMPLIANCE</Mode><Years>1</Years></DefaultRetention></Rule>"
				case "disabled":
					w.WriteHeader(404)
					return
				case "denied":
					w.WriteHeader(403)
					return
				case "ambiguous":
					policy = "<ObjectLockEnabled>Enabled</ObjectLockEnabled>"
				}
				writeXMLResponse(
					w,
					200,
					"<ObjectLockConfiguration><ObjectLockEnabled>Enabled</ObjectLockEnabled>"+policy+"</ObjectLockConfiguration>",
				)
			}))
			t.Cleanup(server.Close)
			target := newStubBucket(t, server)
			target.settings.ObjectLockDays = new(30)
			require.ErrorIs(t, target.provider.TestConnection(t.Context(), target.location()), providers.ErrObjectLock)
			require.ErrorIs(
				t,
				target.provider.SaveFile(t.Context(), target.access("backup"), strings.NewReader("data")),
				providers.ErrObjectLock,
			)
		})
	}
}

func TestSaveFileMultipartProtection(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"prepared", "prepared short retention", "protected", "ordinary", "lost completion", "lost manifest", "missing completion ID", "null completion ID", "missing manifest ID", "null manifest ID", "default before chunk", "default before retry", "default before manifest", "retry manifest"} {
		t.Run("checks each creation across midnight with "+scenario, func(t *testing.T) {
			t.Parallel()
			source := clock.NewManual(time.Date(2030, 1, 1, 23, 59, 59, 0, time.UTC))
			var checks, starts, completionRequests, completions, manifests, verified atomic.Int32
			bucket := &providertest.S3Bucket{HasObjectLock: true}
			target := newStubBucket(t, bucket.Start(t))
			var bodies [][]byte
			var manifestChecks atomic.Int32
			bucket.Before = func(r *http.Request) int {
				query := r.URL.Query()
				key := r.URL.Path
				mode := r.Header.Get("X-Amz-Object-Lock-Mode")
				date := r.Header.Get("X-Amz-Object-Lock-Retain-Until-Date")
				if query.Has("object-lock") {
					check := checks.Add(1)
					if ((scenario == "default before chunk" || scenario == "default before retry") && check == 2) ||
						(scenario == "default before manifest" && check == 3) {
						bucket.DefaultRule = retentionRule
					}
					return 0
				}
				isStart := r.Method == "POST" && query.Has("uploads")
				isManifest := r.Method == "PUT" && strings.HasSuffix(key, ".parts")
				if (isStart || isManifest) && scenario != "ordinary" {
					assert.Equal(t, "COMPLIANCE", mode)
					assert.Equal(t, source.Now().AddDate(0, 0, 30).Format(time.RFC3339), date)
				} else {
					assert.Empty(t, mode)
					assert.Empty(t, date)
				}
				switch {
				case isStart:
					if starts.Add(1) == 1 && scenario == "default before retry" {
						return 429
					}
				case r.Method == "POST" && query.Has("uploadId"):
					completionRequests.Add(1)
				case r.Method == "PUT" && query.Has("partNumber"):
					assert.NotEmpty(t, r.Header.Get("Content-MD5"))
				case isManifest:
					var payload io.Reader = r.Body
					if r.Header.Get("X-Amz-Decoded-Content-Length") != "" {
						payload = httputil.NewChunkedReader(r.Body)
					}
					body, err := io.ReadAll(payload)
					if err != nil {
						t.Errorf("read manifest: %v", err)
						return http.StatusBadRequest
					}
					assert.True(t, json.Valid(body))
					bodies = append(bodies, body)
				case query.Has("retention"):
					verified.Add(1)
					if strings.HasSuffix(key, ".parts") {
						manifestChecks.Add(1)
						assert.Equal(t, "manifest", query.Get("versionId"))
					} else {
						assert.Equal(t, "chunk", query.Get("versionId"))
					}
					source.Advance(2 * time.Second)
				}
				return 0
			}
			bucket.Commit = func(w http.ResponseWriter, key string) {
				version := "chunk"
				operation := "completion"
				if strings.HasSuffix(key, ".parts") {
					version = "manifest"
					operation = "manifest"
					if manifests.Add(1) == 1 && scenario == "retry manifest" {
						writeXMLResponse(w, 429, "<Error><Code>SlowDown</Code></Error>")
						return
					}
				} else {
					completions.Add(1)
				}
				if scenario == "lost "+operation {
					panic(http.ErrAbortHandler)
				}
				if scenario == "null "+operation+" ID" {
					version = "null"
				}
				if scenario != "missing "+operation+" ID" {
					w.Header().Set("X-Amz-Version-Id", version)
				}
				bucket.Retention[version] = time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
				if scenario == "prepared short retention" {
					bucket.Retention[version] = source.Now().Add(time.Hour)
				}
			}
			target.provider.clock = source
			target.provider.partLayout = partLayout{innerPartSize: 4, maxPartsPerObject: 1}
			if scenario != "ordinary" {
				target.settings.ObjectLockDays = new(30)
			}

			access := target.access("backup")
			if strings.HasPrefix(scenario, "prepared") {
				access.PreparedSizeBytes = new(int64(6))
			}

			err := target.provider.SaveFile(t.Context(), access, strings.NewReader("123456"))
			bucket.WaitForRequests()

			switch scenario {
			case "prepared", "prepared short retention":
				if scenario == "prepared" {
					require.NoError(t, err)
				} else {
					require.ErrorIs(t, err, providers.ErrObjectLock)
				}

				require.EqualValues(t, 1, verified.Load())
				require.Zero(t, manifests.Load())
			case "ordinary":
				require.Zero(t, bucket.Requests["legal-hold"])
				require.NoError(t, err)
				require.Zero(t, checks.Load())
				require.Zero(t, verified.Load())
			case "protected", "retry manifest":
				require.NoError(t, err)
				require.EqualValues(t, 3, verified.Load())
				require.EqualValues(t, 1, manifestChecks.Load())
				if scenario == "retry manifest" {
					require.EqualValues(t, 2, manifests.Load())
					require.Len(t, bodies, 2)
					require.NotEmpty(t, bodies[0])
					require.Equal(t, bodies[0], bodies[1])
				}
				require.Equal(t, starts.Load()+manifests.Load(), checks.Load())
			case "default before retry":
				require.ErrorIs(t, err, providers.ErrObjectLock)
				require.EqualValues(t, 2, checks.Load())
				require.EqualValues(t, 1, starts.Load())
				require.Zero(t, completions.Load())
			case "default before chunk":
				require.Error(t, err)
				require.EqualValues(t, 1, starts.Load())
				require.Zero(t, manifests.Load())
			case "default before manifest":
				require.Error(t, err)
				require.EqualValues(t, 2, starts.Load())
				require.Zero(t, manifests.Load())
			default:
				require.Error(t, err)
				if strings.Contains(scenario, "manifest") {
					require.EqualValues(t, 1, manifests.Load())
				} else {
					require.EqualValues(t, 1, completionRequests.Load())
					require.EqualValues(t, 1, completions.Load())
					require.Zero(t, manifests.Load())
				}
			}
		})
	}
}

func TestGetDeadline(t *testing.T) {
	t.Parallel()
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	exact, err := getDeadline(now, 30)
	require.NoError(t, err)
	require.Equal(t, now.AddDate(0, 0, 30), exact)
	rounded, err := getDeadline(now.Add(500*time.Millisecond), 30)
	require.NoError(t, err)
	require.Equal(t, exact.Add(time.Second), rounded)
	_, err = getDeadline(time.Date(9999, 12, 30, 23, 59, 59, 1, time.UTC), 1)
	require.ErrorIs(t, err, providers.ErrObjectLock)
}
