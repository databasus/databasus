// Package api embeds the HTTP contracts used to generate servers, test clients and frontend types.
// The public /SKILL.MD route and MCP discovery share the same embedded agent instructions.
package api

import _ "embed"

//go:embed openapi.yaml
var OpenAPI []byte

//go:embed agent.yaml
var Agent []byte

//go:embed SKILL.MD
var Skill []byte
