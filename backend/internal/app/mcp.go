package app

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	contract "databasus-backend/api"
	"databasus-backend/internal/lib/httpserver"
)

func (a *App) registerMCP(router *gin.Engine) error {
	catalog, err := loadMCPCatalog()
	if err != nil {
		return err
	}

	// SDK diagnostics may include raw client messages. The application logs both HTTP passes.
	logger := slog.New(slog.DiscardHandler)
	server := mcp.NewServer(&mcp.Implementation{Name: "Databasus", Version: a.environment.Config.AppVersion},
		&mcp.ServerOptions{Instructions: string(contract.Skill), Logger: logger})

	dispatch := mcpDispatch{operations: catalog.operations, router: router, onMCPUse: a.onMCPUse}
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}
	mcp.AddTool(server, &mcp.Tool{
		Name: "search_api", Description: "Find operations by keywords or exact tag.", Annotations: readOnly,
	}, catalog.search)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "describe_operation",
		Description: "Get one OpenAPI operation with all referenced components.",
		Annotations: readOnly,
	}, catalog.describe)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "api_read",
		Description: "Run a GET operation or prepare its direct download link.",
		Annotations: readOnly,
	}, dispatch.read)
	mcp.AddTool(server, &mcp.Tool{
		Name: "api_write", Description: "Run POST, PUT or DELETE once, or get HTTP upload instructions.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: new(true)},
	}, dispatch.write)

	handler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{
			Stateless:                    true,
			JSONResponse:                 true,
			PropagateRequestCancellation: true,
			Logger:                       logger,
		},
	)

	router.Any("/mcp", checkMCPOrigin, httpserver.RefuseCrossOriginChanges(a.logger),
		a.usersModule.RequirePersonalToken, func(c *gin.Context) {
			handler.ServeHTTP(mcpWriter{c.Writer}, c.Request)
		})

	return nil
}

func toolReply(value any, isError bool) (*mcp.CallToolResult, any, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return nil, nil, err
	}

	return &mcp.CallToolResult{IsError: isError, Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}}, nil, nil
}

// The SDK replaces Cache-Control even for JSON responses containing credentials.
type mcpWriter struct{ gin.ResponseWriter }

func (w mcpWriter) WriteHeader(status int) {
	w.Header().Set("Cache-Control", "no-store, no-transform")
	w.ResponseWriter.WriteHeader(status)
}

func (w mcpWriter) Write(body []byte) (int, error) {
	w.Header().Set("Cache-Control", "no-store, no-transform")
	return w.ResponseWriter.Write(body)
}

func checkMCPOrigin(ginContext *gin.Context) {
	request := ginContext.Request
	scheme := "http://"
	if request.TLS != nil || strings.EqualFold(request.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https://"
	}

	origins := request.Header.Values("Origin")
	if len(origins) > 1 || len(origins) == 1 && !strings.EqualFold(origins[0], scheme+request.Host) {
		ginContext.AbortWithStatus(http.StatusForbidden)
	}
}
