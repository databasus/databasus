package app

import (
	"context"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	contract "databasus-backend/api"
)

type mcpOperation struct {
	ID        string `json:"operationId"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Summary   string `json:"summary"`
	operation *openapi3.Operation
	inherited openapi3.Parameters
}

type componentIndex map[string]map[string]json.RawMessage

type mcpCatalog struct {
	document   *openapi3.T
	operations map[string]mcpOperation
	components componentIndex
}

//nolint:gochecknoglobals // Only immutable release metadata is shared between applications.
var loadMCPCatalog = sync.OnceValues(func() (*mcpCatalog, error) {
	document, err := openapi3.NewLoader().LoadFromData(contract.OpenAPI)
	if err != nil {
		return nil, err
	}

	catalog := &mcpCatalog{document: document, operations: map[string]mcpOperation{}}
	for path, item := range document.Paths.Map() {
		for method, operation := range item.Operations() {
			catalog.operations[operation.OperationID] = mcpOperation{
				ID: operation.OperationID, Method: method, Path: path, Summary: operation.Summary,
				operation: operation, inherited: item.Parameters,
			}
		}
	}

	components, err := json.Marshal(document.Components)
	if err != nil {
		return nil, err
	}

	return catalog, json.Unmarshal(components, &catalog.components)
})

type operationSearch struct {
	Query string `json:"query,omitempty"`
	Tag   string `json:"tag,omitempty"`
}

func (c *mcpCatalog) search(
	_ context.Context,
	_ *mcp.CallToolRequest,
	input operationSearch,
) (*mcp.CallToolResult, any, error) {
	words := strings.Fields(strings.ToLower(input.Query))
	if len(words) == 0 && input.Tag == "" {
		return nil, nil, errMissingSearch
	}

	matches := []mcpOperation{}
	for _, id := range slices.Sorted(maps.Keys(c.operations)) {
		entry := c.operations[id]
		if input.Tag != "" && !slices.Contains(entry.operation.Tags, input.Tag) {
			continue
		}

		text := strings.ToLower(
			strings.Join([]string{id, entry.Path, entry.Summary, strings.Join(entry.operation.Tags, " ")}, " "),
		)
		if !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(text, word) }) {
			matches = append(matches, entry)
		}
	}

	return toolReply(matches, false)
}

type operationLookup struct {
	ID string `json:"operationId"`
}

type componentReference struct {
	category string
	name     string
}

var componentPattern = regexp.MustCompile(`"#/components/([^/"]+)/([^"]+)"`)

func (c *mcpCatalog) describe(
	_ context.Context,
	_ *mcp.CallToolRequest,
	input operationLookup,
) (*mcp.CallToolResult, any, error) {
	entry, hasOperation := c.operations[input.ID]
	if !hasOperation {
		return nil, nil, errUnknownOperation
	}

	item := &openapi3.PathItem{Parameters: entry.inherited}
	item.SetOperation(entry.Method, entry.operation)
	encoded, err := json.Marshal(item)
	if err != nil {
		return nil, nil, err
	}

	components := componentIndex{}
	c.includeReferences(components, encoded)

	security := c.document.Security
	if entry.operation.Security != nil {
		security = *entry.operation.Security
	}

	for _, requirement := range security {
		for scheme := range requirement {
			components.include(componentReference{category: "securitySchemes", name: scheme}, c.components)
		}
	}

	return toolReply(map[string]any{
		"openapi": c.document.OpenAPI,
		"info":    openapi3.Info{Title: c.document.Info.Title, Version: c.document.Info.Version},
		"servers": c.document.Servers,
		"paths":   map[string]json.RawMessage{entry.Path: encoded}, "components": components, "security": security,
	}, false)
}

// Both $ref and discriminator mappings use local component pointers.
func (c *mcpCatalog) includeReferences(selected componentIndex, encoded []byte) {
	for _, match := range componentPattern.FindAllSubmatch(encoded, -1) {
		ref := componentReference{category: string(match[1]), name: string(match[2])}
		if selected[ref.category][ref.name] != nil {
			continue
		}

		definition := selected.include(ref, c.components)
		c.includeReferences(selected, definition)
	}
}

func (index componentIndex) include(ref componentReference, source componentIndex) json.RawMessage {
	if index[ref.category] == nil {
		index[ref.category] = map[string]json.RawMessage{}
	}

	definition := source[ref.category][ref.name]
	index[ref.category][ref.name] = definition

	return definition
}
