package s3

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	test_utils "databasus-backend/internal/lib/httpclienttest"
)

func TestTransport(t *testing.T) {
	t.Parallel()

	t.Run("takes the proxy from the environment", func(t *testing.T) {
		t.Parallel()

		transport := buildTestS3Transport(t, false)

		require.NotNil(t, transport.Proxy)
		assert.Equal(t,
			reflect.ValueOf(http.ProxyFromEnvironment).Pointer(),
			reflect.ValueOf(transport.Proxy).Pointer(),
		)
	})

	t.Run("follows the setting that skips the TLS check", func(t *testing.T) {
		t.Parallel()

		assert.False(t, buildTestS3Transport(t, false).TLSClientConfig.InsecureSkipVerify)
		assert.True(t, buildTestS3Transport(t, true).TLSClientConfig.InsecureSkipVerify)
	})

	t.Run("tunnels through the proxy and rejects an untrusted certificate when the check is on", func(t *testing.T) {
		t.Parallel()

		exchange := test_utils.SendThroughTunnelProxy(t, buildTestS3Transport(t, false), "AWS4-HMAC-SHA256 signature")

		test_utils.AssertProxyReceivedOnlyTunnelRequest(t, exchange)
		test_utils.AssertCertificateRejected(t, exchange)
	})

	t.Run("sends the credentials only to the endpoint when the check is skipped", func(t *testing.T) {
		t.Parallel()

		exchange := test_utils.SendThroughTunnelProxy(t, buildTestS3Transport(t, true), "AWS4-HMAC-SHA256 signature")

		require.NoError(t, exchange.Err)
		test_utils.AssertProxyReceivedOnlyTunnelRequest(t, exchange)
		require.Len(t, exchange.EndpointRequests, 1)
		assert.Equal(t, "AWS4-HMAC-SHA256 signature", exchange.EndpointRequests[0].Header.Get("Authorization"))
	})
}

func buildTestS3Transport(t *testing.T, isSkipTLSVerify bool) *http.Transport {
	t.Helper()

	testedBucket := newTestBucket(t, Settings{
		Bucket:          testBucketName,
		Region:          "us-east-1",
		Endpoint:        "https://s3.example.com",
		IsSkipTLSVerify: isSkipTLSVerify,
	})

	params, err := (&bucket{provider: testedBucket.provider, settings: testedBucket.settings}).getClientParams()
	require.NoError(t, err)

	return params.transport
}
