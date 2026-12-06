package upgrade

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

type agentGateway struct {
	url               string
	rejectedHeartbeat chan struct{}
	acceptedHeartbeat chan struct{}
	releaseDiscovery  func()
	// releaseClaims lets the agent claim work until it claims the given verification. The
	// previous release's data enables scheduled verification, so the scheduler may queue another
	// verification after the upgrade; holding later claims keeps the agent idle once the checked
	// verification is done, and stopping it then leaves no restore container behind.
	releaseClaims func(verificationID string)
}

func newAgentGateway(t *testing.T, api *apiClient) *agentGateway {
	t.Helper()

	target, err := url.Parse(strings.TrimSuffix(api.baseURL, "/api/v1"))
	require.NoError(t, err)

	proxy := httputil.NewSingleHostReverseProxy(target)
	discovery, claims := make(chan struct{}), make(chan struct{})
	var discoveryOnce, claimsOnce, rejectedOnce, acceptedOnce sync.Once
	var claimMutex sync.Mutex
	var checkedVerificationID string
	isCheckedVerificationClaimed := false
	gateway := &agentGateway{
		rejectedHeartbeat: make(chan struct{}),
		acceptedHeartbeat: make(chan struct{}),
		releaseDiscovery:  func() { discoveryOnce.Do(func() { close(discovery) }) },
		releaseClaims: func(verificationID string) {
			claimMutex.Lock()
			checkedVerificationID = verificationID
			claimMutex.Unlock()

			claimsOnce.Do(func() { close(claims) })
		},
	}
	isClaimHeld := func() bool {
		claimMutex.Lock()
		defer claimMutex.Unlock()

		return isCheckedVerificationClaimed
	}
	recordClaim := func(response *http.Response) error {
		body, err := io.ReadAll(response.Body)
		if err != nil {
			return err
		}

		_ = response.Body.Close()
		response.Body = io.NopCloser(bytes.NewReader(body))

		assignmentJSON := io.Reader(bytes.NewReader(body))
		if response.Header.Get("Content-Encoding") == "gzip" {
			assignmentJSON, err = gzip.NewReader(bytes.NewReader(body))
			if err != nil {
				return err
			}
		}

		var assignment struct {
			VerificationID string `json:"verificationId"`
		}
		if err := json.NewDecoder(assignmentJSON).Decode(&assignment); err != nil {
			t.Errorf("read the claimed verification: %v", err)

			return nil
		}

		claimMutex.Lock()
		defer claimMutex.Unlock()

		if assignment.VerificationID == checkedVerificationID {
			isCheckedVerificationClaimed = true
		}

		return nil
	}

	proxy.ModifyResponse = func(response *http.Response) error {
		if strings.HasSuffix(response.Request.URL.Path, "/claim") && response.StatusCode == http.StatusOK {
			return recordClaim(response)
		}

		if strings.HasSuffix(response.Request.URL.Path, "/heartbeat") {
			switch response.StatusCode {
			case http.StatusBadRequest:
				rejectedOnce.Do(func() { close(gateway.rejectedHeartbeat) })
			case http.StatusOK:
				acceptedOnce.Do(func() { close(gateway.acceptedHeartbeat) })
			}
		}

		return nil
	}

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var release <-chan struct{}
		if request.URL.Path == "/api/v1/system/version" {
			release = discovery
		}

		if strings.HasSuffix(request.URL.Path, "/claim") {
			release = claims
		}

		if release != nil {
			select {
			case <-release:
			case <-request.Context().Done():
				return
			case <-t.Context().Done():
				return
			}
		}

		if release == claims && isClaimHeld() {
			select {
			case <-request.Context().Done():
			case <-t.Context().Done():
			}

			return
		}

		proxy.ServeHTTP(writer, request)
	}))
	gateway.url = server.URL

	t.Cleanup(func() { gateway.releaseDiscovery(); gateway.releaseClaims(""); server.Close() })

	return gateway
}
