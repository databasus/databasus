package apptest

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

type HeldStorageUpload struct {
	Started <-chan string
	// Canceled closes when the uploading side gives up the held request before it is released.
	Canceled <-chan struct{}
	Finished <-chan struct{}
	Release  func()
	// Refuse ends the held request with a permanent denial instead of passing it on to the storage.
	Refuse func()
}

// HoldNextUpload holds the first upload whose file name starts with the prefix until Release or
// Refuse, and passes every other request on. It returns once every write that started before has
// settled or is the held one. A later endpoint change of the namespace refuses the held upload.
func (namespace StorageNamespace) HoldNextUpload(t *testing.T, owner Session, prefix string) HeldStorageUpload {
	t.Helper()
	storage, err := owner.Client.GetStorageWithResponse(t.Context(), namespace.StorageID)
	require.NoError(t, err)
	require.NotNil(t, storage.JSON200)
	settings, err := storage.JSON200.Settings.AsS3StorageSettings()
	require.NoError(t, err)
	upstream, err := url.Parse(*settings.S3Endpoint)
	require.NoError(t, err)

	proxy := httputil.NewSingleHostReverseProxy(upstream)
	started := make(chan string, 1)
	canceled := make(chan struct{})
	finished := make(chan struct{})
	released := make(chan struct{})
	refused := make(chan struct{})
	var releaseOnce sync.Once
	var refuseOnce sync.Once
	var isHeld atomic.Bool
	var heldFileName atomic.Pointer[string]
	release := func() { releaseOnce.Do(func() { close(released) }) }
	refuse := func() { refuseOnce.Do(func() { close(refused) }) }

	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		fileName := path.Base(request.URL.Path)
		if request.Method == http.MethodPut && strings.HasPrefix(fileName, prefix) &&
			isHeld.CompareAndSwap(false, true) {
			defer close(finished)
			body, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				http.Error(response, "read upload", http.StatusBadRequest)
				return
			}
			request.Body = io.NopCloser(bytes.NewReader(body))
			heldFileName.Store(&fileName)
			started <- fileName
			select {
			case <-released:
			case <-refused:
				writeAccessDenied(response)
				return
			case <-request.Context().Done():
				close(canceled)
				return
			case <-t.Context().Done():
				return
			}
		}

		proxy.ServeHTTP(response, request)
	}))
	t.Cleanup(server.Close)
	t.Cleanup(release)

	namespace.switchEndpoint(t, owner, server.URL, &endpointHold{
		IsHeld: func(fileName string) bool {
			held := heldFileName.Load()

			return held != nil && *held == fileName
		},
		RefuseHeldUploads: refuse,
	})
	return HeldStorageUpload{
		Started: started, Canceled: canceled, Finished: finished, Release: release, Refuse: refuse,
	}
}

// HeldStorageUploads holds every upload whose file name starts with the prefix until Release. Started
// receives the name of each held file. An upload whose uploading side gives up while held never
// reaches the storage. HoldUploads returns once every write that started before has settled or is
// held. A later endpoint change of the namespace refuses every upload it holds.
type HeldStorageUploads struct {
	Started <-chan string
	Release func()
}

func (namespace StorageNamespace) HoldUploads(t *testing.T, owner Session, prefix string) HeldStorageUploads {
	t.Helper()
	storage, err := owner.Client.GetStorageWithResponse(t.Context(), namespace.StorageID)
	require.NoError(t, err)
	require.NotNil(t, storage.JSON200)
	settings, err := storage.JSON200.Settings.AsS3StorageSettings()
	require.NoError(t, err)
	upstream, err := url.Parse(*settings.S3Endpoint)
	require.NoError(t, err)

	proxy := httputil.NewSingleHostReverseProxy(upstream)
	started := make(chan string, heldUploadsCapacity)
	released := make(chan struct{})
	refused := make(chan struct{})
	var heldFileNames sync.Map
	var releaseOnce sync.Once
	var refuseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(released) }) }
	refuse := func() { refuseOnce.Do(func() { close(refused) }) }

	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		fileName := path.Base(request.URL.Path)
		if request.Method == http.MethodPut && strings.HasPrefix(fileName, prefix) {
			body, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				http.Error(response, "read upload", http.StatusBadRequest)
				return
			}
			request.Body = io.NopCloser(bytes.NewReader(body))
			heldFileNames.Store(fileName, true)
			select {
			case started <- fileName:
			default:
			}
			select {
			case <-released:
			case <-refused:
				writeAccessDenied(response)
				return
			case <-request.Context().Done():
				return
			case <-t.Context().Done():
				return
			}
		}

		proxy.ServeHTTP(response, request)
	}))
	t.Cleanup(server.Close)
	t.Cleanup(release)

	namespace.switchEndpoint(t, owner, server.URL, &endpointHold{
		IsHeld: func(fileName string) bool {
			_, isHeldFile := heldFileNames.Load(fileName)

			return isHeldFile
		},
		RefuseHeldUploads: refuse,
	})
	return HeldStorageUploads{Started: started, Release: release}
}

const heldUploadsCapacity = 1024
