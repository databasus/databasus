package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"databasus-backend/internal/lib/httpserver"
)

type mcpDispatch struct {
	onMCPUse   func(context.Context)
	operations map[string]mcpOperation
	router     http.Handler
}

type operationArguments struct {
	ID    string            `json:"operationId"`
	Path  map[string]string `json:"path,omitzero"`
	Query map[string]any    `json:"query,omitzero" jsonschema:"Use an array for repeated parameters."`
}

type writeArguments struct {
	operationArguments
	Body any `json:"body,omitempty" jsonschema:"JSON request body as described by describe_operation. Omit for multipart uploads."`
}

func (d mcpDispatch) read(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input operationArguments,
) (*mcp.CallToolResult, any, error) {
	return d.execute(
		ctx,
		operationCall{operationArguments: input, authorization: request.Extra.Header.Get("Authorization")},
	)
}

func (d mcpDispatch) write(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input writeArguments,
) (*mcp.CallToolResult, any, error) {
	// Use the original JSON to preserve large integers, explicit nulls and omitted fields.
	var raw struct {
		Body json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(request.Params.Arguments, &raw); err != nil {
		return nil, nil, errUnexpectedBody
	}

	return d.execute(ctx, operationCall{
		operationArguments: input.operationArguments, isWrite: true,
		body: raw.Body, authorization: request.Extra.Header.Get("Authorization"),
	})
}

type operationCall struct {
	operationArguments
	isWrite       bool
	body          json.RawMessage
	authorization string
}

func (d mcpDispatch) execute(ctx context.Context, call operationCall) (*mcp.CallToolResult, any, error) {
	reply, output, err := d.runOperation(ctx, call)
	if err == nil && !reply.IsError && d.onMCPUse != nil {
		d.onMCPUse(ctx)
	}

	return reply, output, err
}

func (d mcpDispatch) runOperation(ctx context.Context, call operationCall) (*mcp.CallToolResult, any, error) {
	entry, hasOperation := d.operations[call.ID]
	if !hasOperation {
		return nil, nil, errUnknownOperation
	}

	if call.isWrite && !slices.Contains([]string{"POST", "PUT", "DELETE"}, entry.Method) ||
		!call.isWrite && entry.Method != "GET" {
		return nil, nil, errWrongTool
	}

	request, err := entry.newRequest(ctx, call)
	if err != nil {
		return nil, nil, err
	}

	body := entry.operation.RequestBody
	if len(call.body) > 0 && (body == nil || body.Value.Content["application/json"] == nil) {
		return nil, nil, errUnexpectedBody
	}

	if body != nil && body.Value.Content["multipart/form-data"] != nil {
		return toolReply(map[string]any{
			"method":         entry.Method,
			"path":           request.URL.RequestURI(),
			"authentication": "Authorization: Bearer <personal-token>",
			"contentType":    "multipart/form-data",
			"fields":         body.Value.Content["multipart/form-data"].Schema.Value,
			"instructions":   body.Value.Description,
		}, false)
	}

	if entry.isDownload() {
		return toolReply(map[string]string{"download": request.URL.RequestURI()}, false)
	}

	request.RemoteAddr = net.JoinHostPort(httpserver.GetClientIP(ctx), "0")
	request.Header.Set("User-Agent", httpserver.GetClientUserAgent(ctx))
	request.Header.Set("Authorization", call.authorization)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept-Encoding", "identity")
	response := &localResponse{header: make(http.Header), status: http.StatusOK}

	d.router.ServeHTTP(response, request)

	reply := map[string]any{"status": response.status}
	if response.Len() > 0 {
		reply["body"] = json.RawMessage(response.Bytes())
	}

	return toolReply(reply, response.status >= 400)
}

func (entry mcpOperation) isDownload() bool {
	for status, response := range entry.operation.Responses.Map() {
		if !strings.HasPrefix(status, "2") {
			continue
		}

		for mediaType, media := range response.Value.Content {
			if mediaType != "application/json" || media.Schema != nil && media.Schema.Value.Format == "binary" {
				return true
			}
		}
	}

	return false
}

func (entry mcpOperation) bindParameters(call operationArguments) (string, url.Values, error) {
	path := "/api/v1" + entry.Path
	query := url.Values{}
	pathCount := 0
	for _, ref := range slices.Concat(entry.inherited, entry.operation.Parameters) {
		param := ref.Value
		if param.In == "path" {
			value := call.Path[param.Name]
			if value == "" || value == "." || value == ".." || strings.ContainsAny(value, `/\`) {
				return "", nil, errInvalidParameters
			}

			path = strings.ReplaceAll(path, "{"+param.Name+"}", url.PathEscape(value))
			pathCount++
			continue
		}

		if param.In != "query" {
			continue
		}

		value, hasParameter := call.Query[param.Name]
		if !hasParameter && !param.Required {
			continue
		}

		values, isArray := value.([]any)
		if isArray && !param.Schema.Value.Type.Is("array") {
			return "", nil, errInvalidParameters
		}

		if !isArray {
			values = []any{value}
		}

		for _, scalar := range values {
			switch scalar.(type) {
			case string, float64, bool:
				query.Add(param.Name, fmt.Sprint(scalar))
			default:
				return "", nil, errInvalidParameters
			}
		}
	}

	if len(call.Path) != pathCount || len(call.Query) != len(query) {
		return "", nil, errInvalidParameters
	}

	return path, query, nil
}

func (entry mcpOperation) newRequest(ctx context.Context, call operationCall) (*http.Request, error) {
	path, query, err := entry.bindParameters(call.operationArguments)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, entry.Method, path, bytes.NewReader(call.body))
	if err != nil {
		return nil, errInvalidParameters
	}

	request.URL.RawQuery = query.Encode()
	request.RequestURI = request.URL.RequestURI()

	router, err := loadUserContractRouter()
	if err != nil {
		return nil, err
	}

	route, _, err := router.FindRoute(request)
	if err != nil || route.Operation.OperationID != entry.ID {
		return nil, errInvalidParameters
	}

	return request, nil
}

type localResponse struct {
	bytes.Buffer
	header http.Header
	status int
}

func (r *localResponse) Header() http.Header { return r.header }

func (r *localResponse) WriteHeader(status int) { r.status = status }
