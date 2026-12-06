package apiclient

import (
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/routers"

	contract "databasus-backend/api"
	"databasus-backend/internal/lib/contracttest"
	"databasus-backend/internal/lib/httpclienttest"
	"databasus-backend/internal/lib/httpserver"
)

const apiBasePath = "/api/v1"

//nolint:gochecknoglobals // The immutable contract router is parsed once and shared by test clients; it holds no application state.
var loadContractRouter = sync.OnceValues(func() (routers.Router, error) {
	return httpserver.NewContractRouter(contract.OpenAPI)
})

// New returns a client of the API served at baseURL, the address of the server without /api/v1.
// Every response that differs from the contract fails the test through tb.Errorf, and still reaches
// the test, so the output shows both the difference and the test's own assertions. Options such as
// WithSessionCookie apply to every request.
func New(tb testing.TB, baseURL string, options ...ClientOption) *ClientWithResponses {
	tb.Helper()

	contractRouter, err := loadContractRouter()
	if err != nil {
		tb.Fatalf("load the API contract: %v", err)
	}

	checkingDoer := contracttest.New(
		contracttest.Deps{TB: tb, ContractRouter: contractRouter, HTTPClient: httpclienttest.New(tb)},
	)

	client, err := NewClientWithResponses(baseURL+apiBasePath, append([]ClientOption{WithHTTPClient(checkingDoer)},
		options...)...)
	if err != nil {
		tb.Fatalf("create the API client: %v", err)
	}

	return client
}
