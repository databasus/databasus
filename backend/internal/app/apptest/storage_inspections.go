package apptest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/testwait"
)

type StorageInspections struct {
	Requests           atomic.Int64
	IsRefused          atomic.Bool
	IsPolicyRestricted atomic.Bool
	shouldPause        atomic.Bool
	started            chan struct{}
	release            func()
}

func (namespace StorageNamespace) ObserveInspections(t *testing.T, owner Session) *StorageInspections {
	t.Helper()
	released := make(chan struct{})
	checks := &StorageInspections{started: make(chan struct{}), release: sync.OnceFunc(func() { close(released) })}
	proxy := httputil.NewSingleHostReverseProxy(namespace.Client.EndpointURL())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checks.Requests.Add(1)
		if r.Method == http.MethodGet && r.URL.Query().Has("versioning") &&
			checks.shouldPause.CompareAndSwap(true, false) {
			close(checks.started)
			select {
			case <-released:
			case <-r.Context().Done():
				return
			}
		}

		query := r.URL.Query()
		isPolicy := query.Has("object-lock") || query.Has("retention") || query.Has("legal-hold")

		if r.Method == http.MethodGet && (checks.IsRefused.Load() || isPolicy && checks.IsPolicyRestricted.Load()) {
			writeAccessDenied(w)
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	t.Cleanup(checks.release)
	namespace.SetEndpoint(t, owner, server.URL)
	return checks
}

func (checks *StorageInspections) DuringCheck(t *testing.T, remove func() error, concurrent func()) error {
	t.Helper()
	checks.shouldPause.Store(true)
	group := background.New(background.Deps{Logger: slog.Default()})
	removalErr := errors.New("removal did not complete")
	group.Go(t.Context(), "remove backup", func(context.Context) error {
		removalErr = remove()
		return nil
	})
	defer checks.release()

	testwait.Until(t, "S3 receives the versioning request", func(context.Context) error {
		select {
		case <-checks.started:
			return nil
		default:
			return errors.New("waiting for inspection")
		}
	})
	concurrent()
	checks.release()
	if err := group.Wait(t.Context()); err != nil {
		return err
	}
	return removalErr
}

type SlowInspection struct {
	mutex    sync.Mutex
	files    []inspectedVersion
	canceled chan struct{}
	release  chan struct{}
}

type inspectedVersion struct {
	bucket  string
	key     string
	version string
}

func HoldFinalDeletionResponseUntilCancellation(
	t *testing.T,
	owner Session,
	namespaces ...StorageNamespace,
) *SlowInspection {
	t.Helper()
	check := &SlowInspection{canceled: make(chan struct{}), release: make(chan struct{})}
	for _, namespace := range namespaces {
		proxy := httputil.NewSingleHostReverseProxy(namespace.Client.EndpointURL())
		proxy.ModifyResponse = func(response *http.Response) error {
			request := response.Request
			if !request.URL.Query().Has("retention") {
				return nil
			}
			file := inspectedVersion{
				bucket:  namespace.Bucket,
				key:     request.URL.Path,
				version: request.URL.Query().Get("versionId"),
			}
			switch check.record(file) {
			case 1:
				owner.app.Clock.Advance(25 * time.Second)
			case 2:
				owner.app.Clock.Advance(5 * time.Second)
				select {
				case <-request.Context().Done():
					close(check.canceled)
				case <-t.Context().Done():
					return t.Context().Err()
				}
				select {
				case <-check.release:
				case <-t.Context().Done():
				}
			}
			return nil
		}
		server := httptest.NewServer(proxy)
		t.Cleanup(server.Close)
		namespace.SetEndpoint(t, owner, server.URL)
	}
	return check
}

func (check *SlowInspection) ReleaseAfterCancellation(t *testing.T) {
	t.Helper()
	check.mutex.Lock()
	files := append([]inspectedVersion(nil), check.files...)
	check.mutex.Unlock()
	require.Len(t, files, 2)
	require.NotEqual(t, files[0], files[1])
	for _, file := range files {
		require.NotEmpty(t, file.version)
	}
	testwait.Until(t, "S3 request canceled", func(context.Context) error {
		select {
		case <-check.canceled:
			return nil
		default:
			return errors.New("S3 request is still open")
		}
	})
	close(check.release)
}

func (check *SlowInspection) RequireNoInspection(t *testing.T) {
	t.Helper()
	check.mutex.Lock()
	defer check.mutex.Unlock()
	require.Empty(t, check.files)
}

func (check *SlowInspection) RequireRetry(t *testing.T) {
	t.Helper()
	check.mutex.Lock()
	defer check.mutex.Unlock()
	require.ElementsMatch(t, check.files[:2], check.files[2:])
}

func (check *SlowInspection) record(file inspectedVersion) int {
	check.mutex.Lock()
	defer check.mutex.Unlock()
	check.files = append(check.files, file)
	return len(check.files)
}
